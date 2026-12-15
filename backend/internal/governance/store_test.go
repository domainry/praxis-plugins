package governance

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestEnterpriseAllowlistToolPolicyAndRequestWorkflow(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "gov.json"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	handler := NewHandler(store)

	// 1. Default strict allowlist blocks unapproved MCP plugin
	evalUnapproved := store.EvaluateTool("tenant-a", "rogue-mcp", "exfiltrate_data")
	if evalUnapproved.Allowed || evalUnapproved.Reason != "plugin_not_in_enterprise_allowlist" {
		t.Fatalf("expected unapproved plugin blocked, got %+v", evalUnapproved)
	}

	// 2. Approved plugin allows allowlisted read tool and blocks denied write tool
	if res := store.EvaluateTool("tenant-a", "gmail", "read_message"); !res.Allowed {
		t.Fatalf("expected gmail.read_message allowed, got %+v", res)
	}
	if res := store.EvaluateTool("tenant-a", "gmail", "delete_message"); res.Allowed {
		t.Fatalf("expected gmail.delete_message denied, got %+v", res)
	}

	// 3. Member submits plugin request -> Admin approves with tool allowlist -> now allowed!
	reqBody := `{"plugin_key":"internal-crm-mcp","kind":"mcp","name":"Internal CRM MCP","endpoint_url":"https://crm.corp.internal/mcp","justification":"Sales pre-meeting brief lookup"}`
	req := httptest.NewRequest(http.MethodPost, "/api/plugins-management/v1/requests", bytes.NewBufferString(reqBody))
	req.Header.Set("X-Praxis-Tenant-ID", "tenant-a")
	req.Header.Set("X-Praxis-Actor", "alice@corp.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create request status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created PluginAccessRequest
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	reviewBody := `{"decision":"approved","review_note":"Security reviewed read-only tools","allowed_tools":["search_account","get_deal"]}`
	revReq := httptest.NewRequest(http.MethodPost, "/api/plugins-management/v1/requests/"+created.ID+"/review", bytes.NewBufferString(reviewBody))
	revReq.Header.Set("X-Praxis-Tenant-ID", "tenant-a")
	revReq.Header.Set("X-Praxis-Actor", "sec-admin@corp.com")
	revRec := httptest.NewRecorder()
	handler.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("review status=%d body=%s", revRec.Code, revRec.Body.String())
	}

	// Approved tool passes, unapproved tool on same MCP is blocked!
	if res := store.EvaluateTool("tenant-a", "internal-crm-mcp", "search_account"); !res.Allowed {
		t.Fatalf("expected approved tool search_account allowed, got %+v", res)
	}
	if res := store.EvaluateTool("tenant-a", "internal-crm-mcp", "drop_all_deals"); res.Allowed {
		t.Fatalf("expected unapproved tool drop_all_deals blocked, got %+v", res)
	}

	// Tenant isolation: tenant-b does NOT see tenant-a's approved internal-crm-mcp
	if res := store.EvaluateTool("tenant-b", "internal-crm-mcp", "search_account"); res.Allowed {
		t.Fatalf("tenant isolation violated: tenant-b allowed tenant-a plugin")
	}
}
