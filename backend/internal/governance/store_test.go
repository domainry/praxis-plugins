package governance

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type staticVerifier struct {
	caller CallerIdentity
	err    error
}

func (v staticVerifier) Authenticate(_ context.Context, r *http.Request) (CallerIdentity, error) {
	if v.err != nil {
		return CallerIdentity{}, v.err
	}
	if hTenant := strings.TrimSpace(r.Header.Get("X-Praxis-Tenant-ID")); hTenant != "" && hTenant != v.caller.TenantID {
		return CallerIdentity{}, ErrCrossTenant
	}
	return v.caller, nil
}

func adminCaller(tenant, user string) CallerIdentity {
	return CallerIdentity{
		TenantID: tenant,
		UserID:   user,
		Roles:    []string{"praxis_tenant_administrator"},
		Capabilities: map[string]struct{}{
			CapCatalogRead:    {},
			CapRequestCreate:  {},
			CapRequestReview:  {},
			CapCatalogPublish: {},
			CapPolicyManage:   {},
			CapAuditRead:      {},
		},
	}
}

func memberCaller(tenant, user string, orgs, ancestorOrgs, roles []string) CallerIdentity {
	return CallerIdentity{
		TenantID:       tenant,
		UserID:         user,
		OrgIDs:         orgs,
		AncestorOrgIDs: ancestorOrgs,
		Roles:          roles,
		Capabilities: map[string]struct{}{
			CapCatalogRead:   {},
			CapRequestCreate: {},
		},
	}
}

func TestA03CredentialSeparationAndAuditSanitization(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "gov.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// 1. Credential-like text in justification MUST be rejected
	_, err = store.CreateRequest("t1", "emp-1", "praxis-recorder", "req-trace-1", PluginAccessRequest{
		PluginKey:     "mcp_custom",
		Name:          "Custom MCP",
		EndpointURL:   "https://mcp.example.com",
		Justification: "Bearer sk-1234567890abcdef",
	})
	if err == nil {
		t.Fatal("expected credential-like justification to be rejected")
	}

	// 2. Clean business justification succeeds, is NOT copied to audit detail or catalog description
	canary := "BUSINESS-USE-ONLY-CANARY-991"
	req, err := store.CreateRequest("t1", "emp-1", "praxis-recorder", "req-trace-2", PluginAccessRequest{
		PluginKey:             "mcp_docs",
		Name:                  "Docs MCP",
		EndpointURL:           "https://docs.example.com/mcp",
		Justification:         canary,
		RequestedCapabilities: []string{"search_docs"},
	})
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	_, err = store.ReviewRequest("t1", "admin-1", "", "req-trace-3", req.ID, "approved", "approved for search", []string{"search_docs"}, 0)
	if err != nil {
		t.Fatalf("review request: %v", err)
	}

	entry, err := store.GetCatalogEntry("t1", "mcp_docs")
	if err != nil || entry == nil {
		t.Fatalf("expected catalog entry: %v", err)
	}
	if strings.Contains(entry.Description, canary) {
		t.Fatalf("A03 violation: justification leaked into catalog description: %q", entry.Description)
	}

	audits, _, err := store.ListAuditPaged("t1", AuditFilter{}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range audits {
		if strings.Contains(a.Detail, canary) {
			t.Fatalf("A03 violation: justification leaked into audit detail: %q", a.Detail)
		}
	}
}

func TestA01TrustedIdentityRBACAndCrossTenantRejection(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "gov.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Unauthenticated -> 401
	unauthHandler := NewHandler(store, staticVerifier{err: ErrUnauthenticated})
	rec := httptest.NewRecorder()
	unauthHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/plugins-management/v1/catalog", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated request, got %d", rec.Code)
	}

	// Cross-tenant header forgery -> 403
	empHandler := NewHandler(store, staticVerifier{caller: memberCaller("tenant-a", "emp-1", []string{"org-rd"}, nil, []string{"developer"})})
	reqCross := httptest.NewRequest(http.MethodGet, "/api/plugins-management/v1/catalog", nil)
	reqCross.Header.Set("X-Praxis-Tenant-ID", "tenant-b")
	rec = httptest.NewRecorder()
	empHandler.ServeHTTP(rec, reqCross)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant forged header, got %d", rec.Code)
	}

	// Normal employee CANNOT update policy or review requests -> 403
	rec = httptest.NewRecorder()
	empHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/plugins-management/v1/policy", bytes.NewBufferString(`{"strict_allowlist":false}`)))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member updating policy, got %d", rec.Code)
	}

	// Normal employee CAN submit request and ONLY sees their own requests
	_, _ = store.CreateRequest("tenant-a", "emp-2", "praxis-recorder", "r-other", PluginAccessRequest{Name: "Other Tool", Justification: "needed by emp2"})
	rec = httptest.NewRecorder()
	empHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/plugins-management/v1/requests", bytes.NewBufferString(`{"name":"My Tool","justification":"needed by emp1"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for member creating request, got %d: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	empHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/plugins-management/v1/requests", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for member listing own requests, got %d", rec.Code)
	}
	var listResp struct {
		Items []PluginAccessRequest `json:"items"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&listResp)
	if len(listResp.Items) != 1 || listResp.Items[0].RequestedBy != "emp-1" {
		t.Fatalf("expected member to see only own 1 request, got %+v", listResp.Items)
	}
}

func TestA02SharedAuthorizationRulesDenyOverridesAllowAndActionIsolation(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "gov.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Seed approved plugin
	_, err = store.UpsertCatalogEntry("t1", "admin-1", "", "r1", CatalogEntry{
		PluginKey:    "kb_mcp",
		Kind:         KindMCP,
		Name:         "KB MCP",
		Status:       StatusApproved,
		AllowedTools: []string{"kb_read", "kb_write"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Rule 1: Org "org-eng" (include sub-orgs) ALLOWS read + write + use
	_, err = store.UpsertAuthRule("t1", "admin-1", "", "r2", AuthRule{
		PluginKey:      "kb_mcp",
		Effect:         EffectAllow,
		ScopeType:      ScopeOrganization,
		ScopeID:        "org-eng",
		IncludeSubOrgs: true,
		Actions:        []string{ActionUse, ActionRead, ActionWrite},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Rule 2: User "emp-restricted" DENIES read
	_, err = store.UpsertAuthRule("t1", "admin-1", "", "r3", AuthRule{
		PluginKey: "kb_mcp",
		Effect:    EffectDeny,
		ScopeType: ScopeUser,
		ScopeID:   "emp-restricted",
		Actions:   []string{ActionRead},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Rule 3: User "emp-readonly" DENIES write only
	_, err = store.UpsertAuthRule("t1", "admin-1", "", "r4", AuthRule{
		PluginKey: "kb_mcp",
		Effect:    EffectDeny,
		ScopeType: ScopeUser,
		ScopeID:   "emp-readonly",
		Actions:   []string{ActionWrite},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Sub-org normal member: allowed read & write
	normal := SubjectContext{TenantID: "t1", UserID: "emp-normal", OrgIDs: []string{"org-eng-sub"}, AncestorOrgIDs: []string{"org-eng"}}
	if d := store.EvaluateSubjectAccess("t1", "kb_mcp", ActionRead, "kb_read", normal); !d.Allowed {
		t.Fatalf("expected sub-org member read allowed, got %+v", d)
	}
	// Auto-invoke was NOT granted -> denied!
	if d := store.EvaluateSubjectAccess("t1", "kb_mcp", ActionAutoInvoke, "kb_read", normal); d.Allowed {
		t.Fatalf("expected auto_invoke denied when only use/read/write granted, got %+v", d)
	}

	// emp-restricted: explicit user deny overrides org allow on read
	restricted := SubjectContext{TenantID: "t1", UserID: "emp-restricted", OrgIDs: []string{"org-eng"}}
	if d := store.EvaluateSubjectAccess("t1", "kb_mcp", ActionRead, "kb_read", restricted); d.Allowed || d.Reason != "explicit_deny_rule_matched" {
		t.Fatalf("expected explicit deny for emp-restricted read, got %+v", d)
	}

	// emp-readonly: denying write does NOT revoke allowed read!
	readonly := SubjectContext{TenantID: "t1", UserID: "emp-readonly", OrgIDs: []string{"org-eng"}}
	if d := store.EvaluateSubjectAccess("t1", "kb_mcp", ActionWrite, "kb_write", readonly); d.Allowed {
		t.Fatalf("expected write denied for emp-readonly, got %+v", d)
	}
	if d := store.EvaluateSubjectAccess("t1", "kb_mcp", ActionRead, "kb_read", readonly); !d.Allowed {
		t.Fatalf("expected read STILL allowed for emp-readonly, got %+v", d)
	}

	// Preview HTTP endpoint uses exact same evaluator
	adminH := NewHandler(store, staticVerifier{caller: adminCaller("t1", "admin-1")})
	rec := httptest.NewRecorder()
	body := `{"user_id":"emp-restricted","org_ids":["org-eng"],"plugin_key":"kb_mcp","action":"read","tool_name":"kb_read"}`
	adminH.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/plugins-management/v1/authorization/preview", bytes.NewBufferString(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("preview status %d: %s", rec.Code, rec.Body.String())
	}
	var preview AccessDecision
	_ = json.NewDecoder(rec.Body).Decode(&preview)
	if preview.Allowed || preview.Reason != "explicit_deny_rule_matched" || len(preview.MatchedDenies) != 1 {
		t.Fatalf("unexpected preview decision: %+v", preview)
	}
}

func TestP01ApprovalConcurrencyAndScopedGrantAndP07Persistence(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "persist.sqlite")
	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	// Seed existing catalog entry with denied_tools
	_, err = store.UpsertCatalogEntry("t1", "admin-1", "", "r0", CatalogEntry{
		PluginKey:    "github",
		Kind:         KindSaaS,
		Name:         "GitHub Enterprise",
		Description:  "Official description",
		Status:       StatusApproved,
		AllowedTools: []string{"list_issues", "read_pr"},
		DeniedTools:  []string{"delete_repo"},
	})
	if err != nil {
		t.Fatal(err)
	}

	req, err := store.CreateRequest("t1", "emp-1", "praxis-recorder", "r1", PluginAccessRequest{
		PluginKey:     "github",
		Name:          "GitHub",
		Justification: "need issue read",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Empty allowed_tools rejected
	if _, err := store.ReviewRequest("t1", "admin-1", "", "r2", req.ID, "approved", "ok", nil, 0); err == nil {
		t.Fatal("expected empty allowed_tools to be rejected")
	}
	// Self-approval rejected
	if _, err := store.ReviewRequest("t1", "emp-1", "", "r2", req.ID, "approved", "ok", []string{"list_issues"}, 0); err == nil {
		t.Fatal("expected self-approval to be rejected")
	}
	// Approving a denied tool rejected
	if _, err := store.ReviewRequest("t1", "admin-1", "", "r2", req.ID, "approved", "ok", []string{"delete_repo"}, 0); err == nil {
		t.Fatal("expected approving catalog-denied tool to be rejected")
	}

	// P01: Passing expectedCatalogRevision=0 when catalog entry already exists MUST fail with ErrConflict!
	if _, err := store.ReviewRequest("t1", "admin-1", "", "r2-zero", req.ID, "approved", "ok", []string{"list_issues"}, 0); err != ErrConflict {
		t.Fatalf("P01 expected ErrConflict when expectedCatalogRevision=0 for existing catalog entry, got %v", err)
	}
	catBefore, _ := store.GetCatalogEntry("t1", "github")
	// First valid approval with exact catalog revision succeeds
	if _, err := store.ReviewRequest("t1", "admin-1", "", "r2", req.ID, "approved", "ok", []string{"list_issues"}, catBefore.Revision); err != nil {
		t.Fatalf("first approval failed: %v", err)
	}
	// Second concurrent/duplicate approval fails with ErrConflict
	if _, err := store.ReviewRequest("t1", "admin-2", "", "r3", req.ID, "approved", "dup", []string{"list_issues"}, catBefore.Revision); err != ErrConflict {
		t.Fatalf("expected ErrConflict on second approval, got %v", err)
	}

	// Existing catalog description & denied_tools preserved!
	cat, _ := store.GetCatalogEntry("t1", "github")
	if cat.Description != "Official description" || len(cat.DeniedTools) != 1 || cat.DeniedTools[0] != "delete_repo" {
		t.Fatalf("approval mutated existing catalog entry: %+v", cat)
	}

	// P01 EXACT REPRO: Delete a non-builtin catalog entry after request was opened -> approving with old revision MUST conflict (NOT resurrect)!
	delCat, err := store.UpsertCatalogEntry("t1", "admin-1", "", "r-del-1", CatalogEntry{
		PluginKey: "custom_temp_tool", Kind: KindMCP, Name: "Temp Tool", Status: StatusApproved,
	})
	if err != nil {
		t.Fatal(err)
	}
	delReq, err := store.CreateRequest("t1", "emp-2", "", "r-del-2", PluginAccessRequest{
		PluginKey: "custom_temp_tool", Kind: KindMCP, Name: "Temp Tool", Justification: "need temp tool",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteCatalogEntry("t1", "admin-1", "", "r-del-3", "custom_temp_tool"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ReviewRequest("t1", "admin-1", "", "r-del-4", delReq.ID, "approved", "ok", []string{"read_only"}, delCat.Revision); err != ErrConflict {
		t.Fatalf("P01 VIOLATION: approving request after catalog deletion resurrected entry! err=%v", err)
	}
	if gone, _ := store.GetCatalogEntry("t1", "custom_temp_tool"); gone != nil {
		t.Fatalf("P01 VIOLATION: deleted catalog entry was recreated: %+v", gone)
	}

	// emp-1 has access; emp-2 does NOT (approval did NOT expand to all employees!)
	if d := store.EvaluateSubjectAccess("t1", "github", ActionUse, "list_issues", SubjectContext{TenantID: "t1", UserID: "emp-1"}); !d.Allowed {
		t.Fatalf("expected emp-1 allowed, got %+v", d)
	}
	if d := store.EvaluateSubjectAccess("t1", "github", ActionUse, "list_issues", SubjectContext{TenantID: "t1", UserID: "emp-2"}); d.Allowed {
		t.Fatalf("expected emp-2 denied (not expanded to all employees), got %+v", d)
	}

	// P07: Persistence across restart + unlimited audit retention (>500 rows)
	for i := 0; i < 510; i++ {
		_, _ = store.UpsertAuthRule("t1", "admin-1", "", "bulk", AuthRule{
			ID:        "rule_bulk_test",
			PluginKey: "github",
			Effect:    EffectAllow,
			ScopeType: ScopeUser,
			ScopeID:   "emp-bulk",
			Actions:   []string{ActionUse},
			ValidUntilMs: time.Now().UTC().Add(time.Hour).UnixMilli(),
		})
	}
	_ = store.Close()

	reopened, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("reopen sqlite: %v", err)
	}
	defer reopened.Close()

	items, total, err := reopened.ListAuditPaged("t1", AuditFilter{}, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total < 510 || len(items) != 20 {
		t.Fatalf("expected >510 persisted audit records with SQL pagination (20/page), got total=%d len=%d", total, len(items))
	}
}
