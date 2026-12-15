package governance

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestA01BrowserAuthProxyRoutesAndExchange(t *testing.T) {
	// Emulate praxis-identity browser session exchange endpoint
	identitySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/code/exchange":
			http.SetCookie(w, &http.Cookie{Name: "praxis_plugins_refresh", Value: "ref-tok-1", HttpOnly: true})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"tok-abc","token_type":"Bearer","expires_in":3600,"tenant_id":"t1"}`))
		case "/api/auth/logout":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer identitySrv.Close()

	t.Setenv("PRAXIS_IDENTITY_URL", identitySrv.URL)
	store, err := NewStore(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h := NewHandler(store)

	// 1. Callback returns 204 for valid code+state
	cbRec := httptest.NewRecorder()
	h.ServeHTTP(cbRec, httptest.NewRequest(http.MethodGet, "/api/plugins/v1/auth/callback?code=abc&state=xyz", nil))
	if cbRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on callback, got %d", cbRec.Code)
	}

	// 2. Code exchange returns 200 + token + cookie (NOT 404!)
	exReq := httptest.NewRequest(http.MethodPost, "/api/plugins/v1/auth/code/exchange",
		bytes.NewBufferString(`{"tenant_id":"t1","code":"abc","return_url":"http://localhost/cb","code_verifier":"ver"}`))
	exRec := httptest.NewRecorder()
	h.ServeHTTP(exRec, exReq)
	if exRec.Code != http.StatusOK || !strings.Contains(exRec.Body.String(), `"access_token":"tok-abc"`) {
		t.Fatalf("expected 200 with access_token, got %d body=%s", exRec.Code, exRec.Body.String())
	}
	if len(exRec.Result().Cookies()) == 0 {
		t.Fatal("expected Set-Cookie forwarded from identity")
	}

	// 3. Logout returns 204
	loRec := httptest.NewRecorder()
	h.ServeHTTP(loRec, httptest.NewRequest(http.MethodPost, "/api/plugins/v1/auth/logout", nil))
	if loRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on logout, got %d", loRec.Code)
	}
}

func TestA02StrictDefaultDenyWhenNoAllowRule(t *testing.T) {
	entry := &CatalogEntry{
		PluginKey: "mcp_demo",
		Status:    StatusApproved,
	}
	emp := SubjectContext{TenantID: "t1", UserID: "emp-1"}
	dec := EvaluateAccess(TenantPolicy{StrictAllowlist: true}, entry, nil, emp, ActionUse, "", 1700000000000)
	if dec.Allowed {
		t.Fatalf("A02 violation: expected default deny when no allow rule exists, got %+v", dec)
	}
}
