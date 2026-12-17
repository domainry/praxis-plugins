package governance

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testRuntimeAnalyzer(t *testing.T, endpoint, tenant string) *GatewaySecurityAnalyzer {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	runtime := analyzerRuntime{TenantID: tenant, Workspace: "workspace-a", Revision: "route-1", Token: "example.payload.signature", PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))}
	b, err := json.Marshal(runtime)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tenant+".json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRAXIS_LLM_GATEWAY_URL", endpoint)
	t.Setenv("PRAXIS_LLM_GATEWAY_PUBLIC_ORIGIN", "https://gateway.example.test")
	t.Setenv("PRAXIS_ANALYZER_RUNTIME_DIR", dir)
	return NewGatewaySecurityAnalyzerFromEnv()
}

func TestAnalyzerRuntimeProofAndIsolation(t *testing.T) {
	a := testRuntimeAnalyzer(t, "http://model:31940", "t")
	t.Setenv("PRAXIS_LLM_GATEWAY_ROUTE", "analysis")
	rt, err := a.runtime("t")
	if err != nil {
		t.Fatal(err)
	}
	for _, tenant := range []string{"other", "../t"} {
		if _, err := a.runtime(tenant); err == nil {
			t.Fatal("invalid tenant allowed")
		}
	}
	enc := base64.RawURLEncoding
	ids := map[string]bool{}
	for range 2 {
		req, err := a.request(context.Background(), rt, nil)
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(req.Header.Get("DPoP"), ".")
		if len(parts) != 3 || req.Header.Get("Authorization") != "DPoP "+rt.Token {
			t.Fatal("missing runtime proof")
		}
		head, _ := enc.DecodeString(parts[0])
		payload, _ := enc.DecodeString(parts[1])
		sig, _ := enc.DecodeString(parts[2])
		var h struct{ JWK map[string]string }
		if err := json.Unmarshal(head, &h); err != nil {
			t.Fatal(err)
		}
		pk, err := enc.DecodeString(h.JWK["x"])
		if err != nil || len(pk) != ed25519.PublicKeySize || !ed25519.Verify(pk, []byte(parts[0]+"."+parts[1]), sig) {
			t.Fatal("invalid signature")
		}
		var claims struct {
			JTI, HTU, HTM, ATH string
			IAT                int64
		}
		if err := json.Unmarshal(payload, &claims); err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256([]byte(rt.Token))
		if claims.HTU != "https://gateway.example.test/api/llm/routes/analysis/v1/chat/completions" || claims.HTM != "POST" || claims.ATH != enc.EncodeToString(hash[:]) || claims.IAT < time.Now().Unix()-10 || claims.JTI == "" || ids[claims.JTI] {
			t.Fatal("unbound or reused proof")
		}
		ids[claims.JTI] = true
	}
}

func TestAnalyzerRejectsUnrelatedReceipt(t *testing.T) {
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Praxis-Request-ID", "different-request")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "approved", "choices": []any{map[string]any{"message": map[string]string{"content": `{"risk_level":"low","purpose":"docs","evidence_refs":["SKILL.md"]}`}}},
			"usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 20},
		})
	}))
	defer gateway.Close()
	analyzer := testRuntimeAnalyzer(t, gateway.URL, "org")
	report, err := analyzer.Analyze(t.Context(), "org", PackageManifest{}, StaticScanReport{}, nil, "")
	if err == nil || report.Complete || report.RequestID != "" || report.InputTokens != 10 {
		t.Fatalf("unexpected report for mismatched gateway receipt: %+v, err=%v", report, err)
	}
}

func TestAnalyzerBindsEvidenceToSubmittedFiles(t *testing.T) {
	for _, tc := range []struct {
		name  string
		refs  []string
		valid bool
	}{
		{"submitted", []string{"docs/SKILL.md"}, true},
		{"unknown", []string{"SKILL.md"}, false},
		{"mixed", []string{"docs/SKILL.md", "missing.json"}, false},
		{"empty", []string{""}, false},
		{"traversal", []string{"docs/../docs/SKILL.md"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				content, _ := json.Marshal(map[string]any{"risk_level": "low", "purpose": "summarize", "evidence_refs": tc.refs})
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id": "receipt", "model": "approved", "choices": []any{map[string]any{"message": map[string]string{"content": string(content)}}},
					"usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 20},
				})
			}))
			defer gateway.Close()
			analyzer := testRuntimeAnalyzer(t, gateway.URL, "org")
			report, err := analyzer.Analyze(t.Context(), "org", PackageManifest{}, StaticScanReport{}, map[string]string{"docs/SKILL.md": "Summarize meetings."}, "")
			if (err == nil) != tc.valid || report.Complete != tc.valid || report.RequestID != "receipt" || report.OutputTokens != 20 {
				t.Fatalf("unexpected result complete=%t, err=%v", report.Complete, err)
			}
		})
	}
}
