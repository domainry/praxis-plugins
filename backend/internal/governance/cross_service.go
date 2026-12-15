package governance

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ResolveEmployeeSubjectFromIdentity queries praxis-identity for the authoritative org_ids, ancestor_org_ids, and roles of a user (I02).
func ResolveEmployeeSubjectFromIdentity(ctx context.Context, tenantID, userID, bearerAuth string) (SubjectContext, bool) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_URL")), "/")
	if base == "" || strings.TrimSpace(userID) == "" {
		return SubjectContext{TenantID: tenantID, UserID: userID}, false
	}
	u := base + "/api/identity/v1/members/" + url.PathEscape(strings.TrimSpace(userID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return SubjectContext{TenantID: tenantID, UserID: userID}, false
	}
	req.Header.Set("Accept", "application/json")
	if bearerAuth != "" {
		req.Header.Set("Authorization", bearerAuth)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return SubjectContext{TenantID: tenantID, UserID: userID}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return SubjectContext{TenantID: tenantID, UserID: userID}, false
	}
	var member struct {
		OrgID          string   `json:"org_id"`
		OrgIDs         []string `json:"org_ids"`
		OrgScopeIDs    []string `json:"org_scope_ids"`
		AncestorOrgIDs []string `json:"ancestor_org_ids"`
		RoleKey        string   `json:"role_key"`
		Roles          []any    `json:"roles"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&member); err != nil {
		return SubjectContext{TenantID: tenantID, UserID: userID}, false
	}
	orgIDs := append([]string{}, member.OrgIDs...)
	if strings.TrimSpace(member.OrgID) != "" {
		orgIDs = append(orgIDs, strings.TrimSpace(member.OrgID))
	}
	ancestors := append([]string{}, member.AncestorOrgIDs...)
	ancestors = append(ancestors, member.OrgScopeIDs...)
	var roles []string
	if strings.TrimSpace(member.RoleKey) != "" {
		roles = append(roles, strings.TrimSpace(member.RoleKey))
	}
	for _, rawRole := range member.Roles {
		switch rv := rawRole.(type) {
		case string:
			if strings.TrimSpace(rv) != "" {
				roles = append(roles, strings.TrimSpace(rv))
			}
		case map[string]any:
			if k, ok := rv["key"].(string); ok && strings.TrimSpace(k) != "" {
				roles = append(roles, strings.TrimSpace(k))
			}
		}
	}
	return SubjectContext{
		TenantID:       tenantID,
		UserID:         strings.TrimSpace(userID),
		OrgIDs:         orgIDs,
		AncestorOrgIDs: ancestors,
		Roles:          roles,
	}, true
}

type ModelAuthzPreview struct {
	RouteKey string `json:"route_key"`
	Model    string `json:"model"`
	Status   string `json:"status"`
}

// FetchGatewayRoutesForPreview queries praxis-llm-gateway for model routes to include in the I02 bidirectional preview.
func FetchGatewayRoutesForPreview(ctx context.Context, bearerAuth string) ([]ModelAuthzPreview, string) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PRAXIS_LLM_GATEWAY_URL")), "/")
	if base == "" {
		return nil, "gateway_unconfigured"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/model-management/v1/routes?limit=50", nil)
	if err != nil {
		return nil, "gateway_request_error"
	}
	req.Header.Set("Accept", "application/json")
	if bearerAuth != "" {
		req.Header.Set("Authorization", bearerAuth)
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "gateway_unreachable"
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Sprintf("gateway_http_%d", resp.StatusCode)
	}
	var payload struct {
		Items []struct {
			RouteKey string `json:"route_key"`
			Model    string `json:"upstream_model"`
			Status   string `json:"status"`
		} `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&payload); err != nil {
		return nil, "gateway_decode_error"
	}
	out := make([]ModelAuthzPreview, 0, len(payload.Items))
	for _, it := range payload.Items {
		out = append(out, ModelAuthzPreview{RouteKey: it.RouteKey, Model: it.Model, Status: it.Status})
	}
	return out, "ok"
}

type CrossServiceTraceSource struct {
	Service string `json:"service"`
	Status  string `json:"status"`
	Events  []any  `json:"events"`
}

// CorrelateCrossServiceAudit gathers correlated audit/invocation events by request_id across configured Praxis services (H02).
func CorrelateCrossServiceAudit(ctx context.Context, requestID, bearerAuth string) []CrossServiceTraceSource {
	targets := []struct {
		service string
		envKey  string
		path    string
	}{
		{"praxis-identity", "PRAXIS_IDENTITY_URL", "/api/identity/v1/audit?request_id=" + url.QueryEscape(requestID)},
		{"praxis-llm-gateway", "PRAXIS_LLM_GATEWAY_URL", "/api/model-management/v1/invocations?request_id=" + url.QueryEscape(requestID)},
		{"praxis-llm-usage", "PRAXIS_LLM_USAGE_URL", "/api/usage-management/v1/tenant/invocations?request_id=" + url.QueryEscape(requestID)},
	}
	client := &http.Client{Timeout: 3 * time.Second}
	results := make([]CrossServiceTraceSource, 0, len(targets))
	for _, t := range targets {
		base := strings.TrimRight(strings.TrimSpace(os.Getenv(t.envKey)), "/")
		if base == "" {
			results = append(results, CrossServiceTraceSource{Service: t.service, Status: "unconfigured", Events: []any{}})
			continue
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+t.path, nil)
		if err != nil {
			results = append(results, CrossServiceTraceSource{Service: t.service, Status: "error", Events: []any{}})
			continue
		}
		req.Header.Set("Accept", "application/json")
		if bearerAuth != "" {
			req.Header.Set("Authorization", bearerAuth)
		}
		resp, err := client.Do(req)
		if err != nil {
			results = append(results, CrossServiceTraceSource{Service: t.service, Status: "unreachable", Events: []any{}})
			continue
		}
		var body struct {
			Items []any `json:"items"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&body)
		_ = resp.Body.Close()
		status := "ok"
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			status = fmt.Sprintf("http_%d", resp.StatusCode)
		}
		if body.Items == nil {
			body.Items = []any{}
		}
		results = append(results, CrossServiceTraceSource{Service: t.service, Status: status, Events: body.Items})
	}
	return results
}
