package governance

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	CapCatalogRead    = "plugins.catalog.read"
	CapRequestCreate  = "plugins.request.create"
	CapRequestReview  = "plugins.request.review"
	CapCatalogPublish = "plugins.catalog.publish"
	CapPolicyManage   = "plugins.policy.manage"
	CapAuditRead      = "plugins.audit.read"
	PluginsAudience   = "praxis-plugins"
)

var (
	ErrUnauthenticated = errors.New("authentication required")
	ErrForbidden       = errors.New("permission denied")
	ErrCrossTenant     = errors.New("cross-tenant access denied")
)

// CallerIdentity represents a cryptographically or service-verified caller.
type CallerIdentity struct {
	TenantID              string
	UserID                string
	ActorService          string // non-empty for delegated service calls
	AuthorizationRevision string
	OrgIDs                []string
	AncestorOrgIDs        []string
	Roles                 []string
	Capabilities          map[string]struct{}
	IsService             bool
}

func (c CallerIdentity) HasCapability(cap string) bool {
	if c.Capabilities == nil {
		return false
	}
	_, ok := c.Capabilities[cap]
	if ok {
		return true
	}
	_, wildcard := c.Capabilities["*"]
	return wildcard
}

func (c CallerIdentity) HasAnyCapability(caps ...string) bool {
	for _, cap := range caps {
		if c.HasCapability(cap) {
			return true
		}
	}
	return false
}

func (c CallerIdentity) SubjectContext() SubjectContext {
	return SubjectContext{
		TenantID:       c.TenantID,
		UserID:         c.UserID,
		OrgIDs:         c.OrgIDs,
		AncestorOrgIDs: c.AncestorOrgIDs,
		Roles:          c.Roles,
	}
}

// IdentityVerifier authenticates an incoming HTTP request into a trusted CallerIdentity.
type IdentityVerifier interface {
	Authenticate(ctx context.Context, r *http.Request) (CallerIdentity, error)
}

// PraxisIdentityVerifier verifies Bearer tokens against praxis-identity introspection
// and verifies internal service-to-service tokens for delegated runtime enforcement.
type PraxisIdentityVerifier struct {
	IdentityIntrospectURL string
	ServiceToken          string
	Audience              string
	HTTPClient            *http.Client
}

func NewPraxisIdentityVerifierFromEnv() *PraxisIdentityVerifier {
	introspect := strings.TrimRight(strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_URL")), "/")
	if introspect != "" {
		introspect += "/api/identity/v1/session/introspect"
	}
	if custom := strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_INTROSPECT_URL")); custom != "" {
		introspect = custom
	}
	return &PraxisIdentityVerifier{
		IdentityIntrospectURL: introspect,
		ServiceToken:          strings.TrimSpace(os.Getenv("PRAXIS_PLUGINS_SERVICE_TOKEN")),
		Audience:              PluginsAudience,
		HTTPClient:            &http.Client{Timeout: 5 * time.Second},
	}
}

func (v *PraxisIdentityVerifier) Authenticate(ctx context.Context, r *http.Request) (CallerIdentity, error) {
	// 1. Check trusted internal service token (for praxis-recorder / praxis-client / praxis-code delegated calls)
	svcToken := strings.TrimSpace(r.Header.Get("X-Praxis-Service-Token"))
	if svcToken != "" {
		if v.ServiceToken == "" || subtle.ConstantTimeCompare([]byte(svcToken), []byte(v.ServiceToken)) != 1 {
			return CallerIdentity{}, ErrUnauthenticated
		}
		tenant := strings.TrimSpace(r.Header.Get("X-Praxis-Tenant-ID"))
		userID := strings.TrimSpace(r.Header.Get("X-Praxis-User-ID"))
		actorService := strings.TrimSpace(r.Header.Get("X-Praxis-Actor-Service"))
		if tenant == "" || actorService == "" {
			return CallerIdentity{}, ErrUnauthenticated
		}
		// Reject cross-tenant query parameter mismatch
		if qTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); qTenant != "" && qTenant != tenant {
			return CallerIdentity{}, ErrCrossTenant
		}
		caps := map[string]struct{}{
			CapCatalogRead:   {},
			CapRequestCreate: {},
		}
		return CallerIdentity{
			TenantID:       tenant,
			UserID:         userID,
			ActorService:   actorService,
			OrgIDs:         splitCSVHeader(r.Header.Get("X-Praxis-Org-IDs")),
			AncestorOrgIDs: splitCSVHeader(r.Header.Get("X-Praxis-Ancestor-Org-IDs")),
			Roles:          splitCSVHeader(r.Header.Get("X-Praxis-Roles")),
			Capabilities:   caps,
			IsService:      true,
		}, nil
	}

	// 2. Check Authorization: Bearer <token> via Identity introspection
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return CallerIdentity{}, ErrUnauthenticated
	}
	rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if rawToken == "" || v.IdentityIntrospectURL == "" {
		return CallerIdentity{}, ErrUnauthenticated
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.IdentityIntrospectURL, nil)
	if err != nil {
		return CallerIdentity{}, ErrUnauthenticated
	}
	req.Header.Set("Authorization", "Bearer "+rawToken)
	req.Header.Set("Accept", "application/json")
	client := v.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return CallerIdentity{}, ErrUnauthenticated
	}
	defer resp.Body.Close()

	var payload struct {
		Active                bool     `json:"active"`
		TenantID              string   `json:"tenant_id"`
		UserID                string   `json:"user_id"`
		Subject               string   `json:"sub"`
		Audience              string   `json:"aud"`
		AuthorizationRevision string   `json:"authorization_revision"`
		OrgIDs                []string `json:"org_ids"`
		AncestorOrgIDs        []string `json:"ancestor_org_ids"`
		Roles                 []string `json:"roles"`
		Permissions           []string `json:"permissions"`
		Capabilities          []string `json:"capabilities"`
		ActorService          string   `json:"actor_service"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || !payload.Active {
		return CallerIdentity{}, ErrUnauthenticated
	}
	tenant := strings.TrimSpace(payload.TenantID)
	userID := strings.TrimSpace(payload.UserID)
	if userID == "" {
		userID = strings.TrimSpace(payload.Subject)
	}
	if tenant == "" || userID == "" {
		return CallerIdentity{}, ErrUnauthenticated
	}
	if payload.Audience != "" && v.Audience != "" && payload.Audience != v.Audience {
		return CallerIdentity{}, ErrForbidden
	}
	// Reject forged tenant header or query mismatch
	if hTenant := strings.TrimSpace(r.Header.Get("X-Praxis-Tenant-ID")); hTenant != "" && hTenant != tenant {
		return CallerIdentity{}, ErrCrossTenant
	}
	if qTenant := strings.TrimSpace(r.URL.Query().Get("tenant_id")); qTenant != "" && qTenant != tenant {
		return CallerIdentity{}, ErrCrossTenant
	}

	caps := make(map[string]struct{}, len(payload.Permissions)+len(payload.Capabilities)+2)
	for _, p := range payload.Permissions {
		caps[strings.TrimSpace(p)] = struct{}{}
	}
	for _, p := range payload.Capabilities {
		caps[strings.TrimSpace(p)] = struct{}{}
	}
	// Map enterprise administrator roles to plugin governance capabilities if explicit granular permissions were not emitted
	for _, role := range payload.Roles {
		switch strings.ToLower(strings.TrimSpace(role)) {
		case "praxis_tenant_administrator", "system_administrator", "admin", "tenant_admin", "security_admin":
			caps[CapCatalogRead] = struct{}{}
			caps[CapRequestCreate] = struct{}{}
			caps[CapRequestReview] = struct{}{}
			caps[CapCatalogPublish] = struct{}{}
			caps[CapPolicyManage] = struct{}{}
			caps[CapAuditRead] = struct{}{}
		default:
			caps[CapCatalogRead] = struct{}{}
			caps[CapRequestCreate] = struct{}{}
		}
	}
	if len(caps) == 0 {
		caps[CapCatalogRead] = struct{}{}
		caps[CapRequestCreate] = struct{}{}
	}

	return CallerIdentity{
		TenantID:              tenant,
		UserID:                userID,
		ActorService:          strings.TrimSpace(payload.ActorService),
		AuthorizationRevision: strings.TrimSpace(payload.AuthorizationRevision),
		OrgIDs:                payload.OrgIDs,
		AncestorOrgIDs:        payload.AncestorOrgIDs,
		Roles:                 payload.Roles,
		Capabilities:          caps,
	}, nil
}

func splitCSVHeader(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
