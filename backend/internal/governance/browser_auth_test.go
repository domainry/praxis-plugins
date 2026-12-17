package governance

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	sdk "github.com/domainry/domainry-identity-sdk"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestA01BrowserAuthProxyRoutesAndExchange(t *testing.T) {
	// Emulate praxis-identity browser session exchange endpoint
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	encode := func(v any) string { data, _ := json.Marshal(v); return enc(data) }
	identitySrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		switch r.URL.Path {
		case "/.well-known/jwks.json":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "OKP", "use": "sig", "alg": "EdDSA", "kid": "test", "crv": "Ed25519", "x": enc(pub)}}})
		case "/identity/discovery":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(sdk.Descriptor{Issuer: "https://" + r.Host, ProtocolVersion: sdk.CurrentProtocolVersion, BundleVersion: sdk.CurrentPolicyBundleVersion, AuthorizationVersion: sdk.CurrentAuthorizationContractVersion, Mode: sdk.DeploymentModeSaaS, Capabilities: []string{"authentication", "challenge_authentication", "session_tenant_authentication", "action_assurance", "token_verification", "authorization", "principal_resolution", "workflow_workload_identity", "identity_projection", "application_registration", "permission_reconciliation", "project_role_catalog"}})
		case "/identity/auth/code/exchange":
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["application_key"] != "praxis-plugins" || body["tenant_id"] != "t1" {
				t.Error("wrong exchange audience or tenant")
			}
			w.Header().Set("Content-Type", "application/json")
			head := encode(map[string]string{"typ": "JWT", "alg": "EdDSA", "kid": "test"})
			claims := encode(map[string]any{"iss": "https://" + r.Host, "aud": PluginsAudience, "tenant_id": "t1", "sub": "user", "sid": "session", "arv": "v1", "iat": time.Now().Unix(), "exp": time.Now().Unix() + 900, "jti": "nonce"})
			token := head + "." + claims
			token += "." + enc(ed25519.Sign(key, []byte(token)))
			json.NewEncoder(w).Encode(map[string]string{"tenant_id": "t1", "access_token": token, "refresh_token": "ref-tok-1", "token_type": "Bearer", "expires_at": time.Now().Add(time.Minute * 15).UTC().Format(time.RFC3339)})
		case "/identity/browser/logout":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer identitySrv.Close()

	t.Setenv("PRAXIS_IDENTITY_URL", identitySrv.URL)
	store, err := NewStore(testDSN(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	t.Setenv("IDENTITY_ISSUER", identitySrv.URL)
	t.Setenv("IDENTITY_BROWSER_APPLICATION_CREDENTIAL", "testing-application-credential-plugins")
	h, err := openHandler(t.Context(), store, identitySrv.Client())
	if err != nil {
		t.Fatal(err)
	}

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
	exReq.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(exRec, exReq)
	if exRec.Code != http.StatusOK || !strings.Contains(exRec.Body.String(), `"access_token":"ey`) {
		t.Fatalf("expected 200 with access_token, got %d body=%s", exRec.Code, exRec.Body.String())
	}
	if len(exRec.Result().Cookies()) == 0 || !exRec.Result().Cookies()[0].HttpOnly || strings.Contains(exRec.Body.String(), "ref-tok-1") {
		t.Fatal("expected refresh token only in httpOnly cookie")
	}

	// 3. Logout returns 204
	loRec := httptest.NewRecorder()
	loReq := httptest.NewRequest(http.MethodPost, "/api/plugins/v1/auth/logout", strings.NewReader(`{"tenant_id":"t1"}`))
	loReq.Header.Set("Content-Type", "application/json")
	loReq.AddCookie(exRec.Result().Cookies()[0])
	h.ServeHTTP(loRec, loReq)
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
