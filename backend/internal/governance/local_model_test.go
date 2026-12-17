package governance

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalModelPublication(t *testing.T) {
	dir := os.Getenv("PRAXIS_LOCAL_MODEL_TEST_DIR")
	if dir == "" {
		t.Skip("run scripts/test-model-postgres.sh")
	}
	store, err := NewStore(testDSN(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	root := t.TempDir()
	t.Setenv("PRAXIS_PLUGIN_RUNTIME_DIR", root)
	t.Setenv("PRAXIS_ANALYZER_RUNTIME_DIR", filepath.Join(dir, "plugin-review"))
	analyzer := NewGatewaySecurityAnalyzerFromEnv()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 40)
	git := &http.Client{Transport: importTransport(func(r *http.Request) (*http.Response, error) {
		var data string
		switch r.URL.String() {
		case "https://api.github.com/repos/acme/docs/commits/main":
			data = `{"sha":"` + sha + `"}`
		case "https://raw.githubusercontent.com/acme/docs/" + sha + "/SKILL.md":
			data = "---\nname: Docs\n---\nSummarize a memo without accessing external services."
		default:
			t.Fatal("unexpected Git source")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	for _, spec := range []ImportSpec{
		{Kind: KindSkill, PluginKey: "decision-notes", Market: "decision-notes", Version: "1.0.0"},
		{Kind: KindMCP, PluginKey: "docs", Version: "1.0.0", MCP: &MCPConfig{Command: filepath.Base(exe), Args: []string{"-test.run=^TestInstalledServerProcess$"}, Env: map[string]string{"PRAXIS_INSTALL_FIXTURE": "secret://fixture"}, Tools: []string{"lookup"}}},
		{Kind: KindSkill, PluginKey: "memo", Version: "1.0.0"},
	} {
		t.Run(spec.PluginKey, func(t *testing.T) {
			data, _ := json.Marshal(spec)
			if spec.PluginKey == "memo" {
				data = []byte(`{"kind":"skill","plugin_key":"memo","source_url":"https://github.com/acme/docs.git","ref":"main","version":"1.0.0"}`)
			}
			kind, blob, err := prepareImport(t.Context(), git, data)
			if err != nil {
				t.Fatal(err)
			}
			ver, err := store.UploadPackageVersion(t.Context(), "org", "maker", "", "upload", kind, blob, "notify")
			if err != nil {
				t.Fatal(err)
			}
			key := spec.PluginKey
			c := adminCaller("org", "reader")
			install := func() error { _, err := store.install(t.Context(), c, key, ver.PackageSHA256, "install"); return err }
			if install() == nil {
				t.Fatal("unreviewed installation")
			}
			reviewed, err := store.AnalyzePackageVersion(t.Context(), "org", "scanner", "scan", ver.ID, nil, analyzer)
			if err != nil {
				t.Fatal(err)
			}
			report := reviewed.AIReport
			if reviewed.Status != VersionAnalyzed || report == nil || !report.Complete || report.RequestID == "" || report.InputTokens < 1 || report.OutputTokens < 1 || len(report.EvidenceRefs) == 0 || report.Purpose == "" || report.RiskLevel == "" {
				t.Fatal("missing model evidence")
			}
			t.Logf("model risk=%s files=%v tokens=%d/%d", report.RiskLevel, report.EvidenceRefs, report.InputTokens, report.OutputTokens)
			if install() == nil {
				t.Fatal("analysis granted installation before approval")
			}
			published, err := store.applyPackageDecision("org", "reviewer", "", "review", ver.ID, "approved", "isolated test package", "flow-test", 1)
			if err != nil || published.Status != VersionPublished {
				t.Fatalf("publish: %v", err)
			}
			if install() == nil {
				t.Fatal("missing permission")
			}
			rule, err := store.UpsertAuthRule("org", "reviewer", "", "allow", AuthRule{PluginKey: key, Effect: EffectAllow, ScopeType: ScopeUser, ScopeID: c.UserID, Actions: []string{ActionUse}})
			if err != nil {
				t.Fatal(err)
			}
			if kind == KindMCP {
				path := filepath.Join(root, "org", key, ver.PackageSHA256+".json")
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				b, _ := json.Marshal(runtimeBinding{Executable: exe, Tools: []string{"lookup"}, Secrets: map[string]string{"secret://fixture": "fixture"}})
				if err := os.WriteFile(path, b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			call := invocation{Digest: ver.PackageSHA256, Input: "Meeting notes: Ana will test the patch on Friday. Summarize in one sentence."}
			if kind == KindMCP {
				call.Tool = "lookup"
				call.Args = map[string]any{"text": "manual"}
			} else {
				data, err := os.ReadFile(filepath.Join(dir, "skills", "org.json"))
				if err != nil {
					t.Fatal(err)
				}
				dest := filepath.Join(root, "skills")
				if err := os.MkdirAll(dest, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dest, "org.json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := install(); err != nil {
				t.Fatal(err)
			}
			output, err := store.invoke(t.Context(), c, key, call)
			if err != nil || strings.TrimSpace(output) == "" || (kind == KindMCP && !strings.Contains(output, "Document manual")) {
				t.Fatalf("invocation failed: %v", err)
			}
			if err := store.DeleteAuthRule("org", "reviewer", "", "revoke", rule.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := store.invoke(t.Context(), c, key, call); err == nil {
				t.Fatal("allowed after revoke")
			}
		})
	}
}
