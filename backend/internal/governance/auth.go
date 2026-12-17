package governance

import (
	"context"
	"crypto/subtle"
	"errors"
	sdk "github.com/domainry/domainry-identity-sdk"
	"net/http"

	"strings"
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
	Manager, ApplicantName string
	TenantID               string
	UserID                 string
	ActorService           string // non-empty for delegated service calls
	AuthorizationRevision  string
	OrgIDs                 []string
	AncestorOrgIDs         []string
	Roles                  []string
	Capabilities           map[string]struct{}
	IsService              bool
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

type PraxisIdentityVerifier struct {
	ServiceToken  string
	Authenticator sdk.PrincipalAuthenticator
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

	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" || v.Authenticator == nil {
		return CallerIdentity{}, ErrUnauthenticated
	}
	principal, err := v.Authenticator.Authenticate(ctx, raw)
	if err != nil || !principal.Known || principal.TenantID == "" || principal.UserID == "" || principal.MustChangePassword {
		return CallerIdentity{}, ErrUnauthenticated
	}
	return pluginPrincipal(principal, r)
}
func pluginPrincipal(p sdk.Principal, r *http.Request) (CallerIdentity, error) {
	for _, tenant := range []string{r.Header.Get("X-Praxis-Tenant-ID"), r.URL.Query().Get("tenant_id")} {
		if tenant != "" && tenant != p.TenantID {
			return CallerIdentity{}, ErrCrossTenant
		}
	}
	c := CallerIdentity{Manager: p.User.ManagerUserID, ApplicantName: p.User.Name, TenantID: p.TenantID, UserID: p.UserID, AuthorizationRevision: p.AuthorizationRevision, Capabilities: map[string]struct{}{CapCatalogRead: {}, CapRequestCreate: {}}}
	if p.OrgID != "" {
		c.OrgIDs = []string{p.OrgID}
	}
	admin := false
	for _, role := range p.Roles {
		c.Roles = append(c.Roles, role.Key)
		if role.Key == "praxis_tenant_administrator" {
			admin = true
		}
	}
	for _, cap := range []string{CapCatalogPublish, CapRequestReview, CapPolicyManage, CapAuditRead} {
		if admin || p.HasPermission(cap) {
			c.Capabilities[cap] = struct{}{}
		}
	}
	return c, nil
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
