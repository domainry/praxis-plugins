package governance

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type importTransport func(*http.Request) (*http.Response, error)

func (f importTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestImportReopen(t *testing.T) {
	file := t.TempDir()
	dsn := testDSN(t)
	store, err := NewStore(dsn, file)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(store, staticVerifier{caller: adminCaller("org", "admin")})
	upload := func(body string, code int) PluginVersion {
		req := httptest.NewRequest("POST", "/api/plugins-management/v1/packages/upload", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatal(w.Code, w.Body.String())
		}
		var v PluginVersion
		if code == 201 && json.Unmarshal(w.Body.Bytes(), &v) != nil {
			t.Fatal(w.Body.String())
		}
		return v
	}
	cmd := upload(`{"plugin_key":"docs","version":"2.1.0","kind":"mcp","mcp":{"command":"npx","args":["-y","@demo/server@2.1.0"],"env":{"API_KEY":"secret://docs"}}}`, 201)
	url := upload(`{"plugin_key":"remote","version":"2.2.0","kind":"mcp","mcp":{"url":"https://mcp.example.org/tools","headers":{"Authorization":"secret://docs"}}}`, 201)
	for _, cfg := range []string{`{"command":"npx","args":["--token","raw"]}`, `{"url":"https://a:b@example.org"}`, `{"url":"https://example.org?key=abc"}`, `{"command":"npx","env":{"TOKEN":"plain"}}`, `{"url":"https://example.org","headers":{"Authorization":"Bearer example"}}`, `{"command":"npx","url":"https://example.org"}`, `{"command":"npx","extra":true}`} {
		upload(`{"plugin_key":"bad","kind":"mcp","version":"2","mcp":`+cfg+`}`, 400)
	}
	sha := strings.Repeat("a", 40)
	client := &http.Client{Transport: importTransport(func(r *http.Request) (*http.Response, error) {
		var data string
		switch r.URL.String() {
		case "https://api.github.com/repos/acme/docs/commits/main":
			data = `{"sha":"` + sha + `"}`
		case "https://raw.githubusercontent.com/acme/docs/" + sha + "/SKILL.md":
			data = "---\nname: Docs\n---\nSummarize a memo"
		default:
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	kind, blob, err := prepareImport(context.Background(), client, []byte(`{"kind":"skill","plugin_key":"memo","source_url":"https://github.com/acme/docs.git","ref":"main","version":"v2"}`))
	if err != nil {
		t.Fatal(err)
	}
	git, err := store.UploadPackageVersion(t.Context(), "org", "admin", "", "r1", kind, blob, "notify")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		tenant, status    string
		page, total, size int
	}{{"org", git.Status, 1, 1, 1}, {"org", git.Status, 2, 1, 0}, {"org", "other", 1, 0, 0}, {"other", git.Status, 1, 0, 0}} {
		items, total, err := store.ListPackageVersions(tc.tenant, git.PluginKey, tc.status, tc.page, 1)
		if err != nil || total != tc.total || len(items) != tc.size {
			t.Fatalf("filtered versions %v %d %d %v", tc, total, len(items), err)
		}
	}
	store.Close()
	store, err = NewStore(dsn, file)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	read := func(v PluginVersion) *ImportSpec {
		saved, err := store.GetPackageVersion("org", v.ID)
		if err != nil || saved.Status != VersionPendingAnalysis || saved.Manifest.Import == nil || saved.Manifest.Import.Version != v.Version {
			t.Fatal(saved, err)
		}
		if _, err := store.GetPackageVersion("other", v.ID); err == nil {
			t.Fatal("cross tenant")
		}
		return saved.Manifest.Import
	}
	if m := read(cmd).MCP; m.Command != "npx" || m.Args[1] != "@demo/server@2.1.0" || m.Env["API_KEY"] != "secret://docs" {
		t.Fatal(m)
	}
	if m := read(url).MCP; m.URL != "https://mcp.example.org/tools" || m.Headers["Authorization"] != "secret://docs" {
		t.Fatal(m)
	}
	if s := read(git); s.SourceURL != "https://github.com/acme/docs.git" || s.Commit != sha || s.Ref != "main" {
		t.Fatal(s)
	}
}

func TestStaticEvidenceUsesOnlyLineNumbers(t *testing.T) {
	marker := "sk-" + strings.Repeat("x", 24)
	report := RunStaticScan("digest", map[string]string{"SKILL.md": "first\n" + marker}, nil)
	if report.Passed || report.BlockingCount != 1 || report.Findings[0].Evidence != "L2" {
		t.Fatal(report)
	}
	raw, _ := json.Marshal(report)
	if strings.Contains(string(raw), marker) {
		t.Fatal("sensitive evidence")
	}
}
