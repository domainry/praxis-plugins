package governance

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestInstalledServerProcess(t *testing.T) {
	if os.Getenv("PRAXIS_INSTALL_FIXTURE") != "fixture" {
		return
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "docs", Version: "1"}, nil)
	type Input struct {
		Text string `json:"text"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "lookup", Description: "Lookup a document"}, func(_ context.Context, _ *mcp.CallToolRequest, i Input) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Document " + i.Text}}}, nil, nil
	})
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestApprovedInstallAndCall(t *testing.T) {
	store, err := NewStore(testDSN(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Messages []struct{ Content string } }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload.Messages) != 2 || r.Header.Get("DPoP") == "" {
			t.Error("unsigned request")
			w.WriteHeader(400)
			return
		}
		if strings.Contains(payload.Messages[0].Content, "决策纪要") {
			if payload.Messages[1].Content != "meeting notes" {
				t.Error("user message missing")
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"notes summarized"}}]}`))
			return
		}
		w.Header().Set("X-Praxis-Request-ID", r.Header.Get("X-Praxis-Request-ID"))
		_, _ = w.Write([]byte(`{"model":"approved","choices":[{"message":{"content":"{\"risk_level\":\"low\",\"purpose\":\"approved docs\",\"sensitive_data\":[],\"evidence_refs\":[\"praxis-import.json\"]}"}}],"usage":{"prompt_tokens":100,"completion_tokens":45}}`))
	}))
	defer gateway.Close()
	analyzer := testRuntimeAnalyzer(t, gateway.URL, "org")
	root := t.TempDir()
	t.Setenv("PRAXIS_PLUGIN_RUNTIME_DIR", root)
	runtime, err := os.ReadFile(filepath.Join(analyzer.RuntimeDir, "org.json"))
	if err != nil {
		t.Fatal(err)
	}
	write := func(p string, data []byte) {
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "skills", "org.json"), runtime)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := adminCaller("org", "reader")
	handler := NewHandler(store, staticVerifier{caller: c})
	for _, spec := range []ImportSpec{
		{Kind: KindSkill, PluginKey: "decision-notes", Market: "decision-notes", Version: "1.0.0"},
		{Kind: KindMCP, PluginKey: "docs", Version: "1.0.0", MCP: &MCPConfig{Command: filepath.Base(executable), Args: []string{"-test.run=^TestInstalledServerProcess$"}, Env: map[string]string{"PRAXIS_INSTALL_FIXTURE": "secret://fixture"}, Tools: []string{"lookup"}}},
	} {
		key := spec.PluginKey
		data, _ := json.Marshal(spec)
		kind, blob, err := prepareImport(t.Context(), http.DefaultClient, data)
		if err != nil {
			t.Fatal(err)
		}
		ver, err := store.UploadPackageVersion(t.Context(), "org", "maker", "", "request", kind, blob, "notify")
		if err != nil {
			t.Fatal(err)
		}
		call := invocation{Workspace: "ws1", Runtime: "runtime1", Digest: ver.PackageSHA256, Input: "meeting notes"}
		want := "notes summarized"
		if kind == KindMCP {
			payload, _ := json.Marshal(runtimeBinding{Executable: executable, Tools: []string{"lookup"}, Secrets: map[string]string{"secret://fixture": "fixture"}})
			write(filepath.Join(root, "org", key, ver.PackageSHA256+".json"), payload)
			call.Tool = "lookup"
			call.Args = map[string]any{"text": "manual"}
			want = "Document manual"
		}
		post := func(action string, status int) string {
			t.Helper()
			raw, _ := json.Marshal(call)
			req := httptest.NewRequest("POST", "/api/plugins-management/v1/packages/"+key+"/"+action, strings.NewReader(string(raw)))
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != status {
				t.Fatalf("%s %s status %d want %d: %s", key, action, w.Code, status, w.Body.String())
			}
			return w.Body.String()
		}
		post("install", 403)
		if _, err := store.AnalyzePackageVersion(t.Context(), "org", "reviewer", "request", ver.ID, nil, analyzer); err != nil {
			t.Fatal(err)
		}
		post("install", 403)
		if _, err := store.applyPackageDecision("org", "reviewer", "", "request", ver.ID, "approved", "approved", "flow-test", 1); err != nil {
			t.Fatal(err)
		}
		checkMarket := func(visible, installed bool) {
			t.Helper()
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/plugins-management/v1/catalog?approved_only=true", nil))
			var response struct {
				Items []workspaceEntry `json:"items"`
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil {
				t.Fatal(w.Code, w.Body.String())
			}
			for _, entry := range response.Items {
				if entry.PluginKey != key {
					continue
				}
				if !visible || entry.Installed != installed || entry.Digest != ver.PackageSHA256 {
					t.Fatalf("unexpected market entry %+v", entry)
				}
				if installed && spec.Kind == KindMCP && (len(entry.Tools) != 1 || entry.Tools[0] != "lookup") {
					t.Fatal(entry.Tools)
				}
				return
			}
			if visible {
				t.Fatal("missing authorized plugin")
			}
		}
		post("install", 403)
		checkMarket(false, false)
		rule, err := store.UpsertAuthRule("org", "reviewer", "", "request", AuthRule{PluginKey: key, Effect: EffectAllow, ScopeType: ScopeUser, ScopeID: c.UserID, Actions: []string{ActionUse}})
		if err != nil {
			t.Fatal(err)
		}
		post("invoke", 403)
		checkMarket(true, false)
		issue := func() string {
			t.Helper()
			var v struct{ Ticket string }
			if json.Unmarshal([]byte(post("install", 200)), &v) != nil || len(v.Ticket) != 64 {
				t.Fatal("invalid ticket")
			}
			return v.Ticket
		}
		redeem := func(ticket, user string, status int) {
			t.Helper()
			raw, _ := json.Marshal(map[string]string{"ticket": ticket, "tenant": "org", "user": user, "workspace": call.Workspace, "runtime": call.Runtime})
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("POST", "/internal/plugins/v1/redeem", strings.NewReader(string(raw))))
			if w.Code != status {
				t.Fatalf("redeem %s got %d want %d", key, w.Code, status)
			}
			if status == 200 && (!strings.Contains(w.Body.String(), ver.PackageSHA256) || strings.Contains(w.Body.String(), "secret://") || strings.Contains(w.Body.String(), executable)) {
				t.Fatal("invalid delivery")
			}
		}
		redeem(issue(), "other", 403)
		ticket := issue()
		redeem(ticket, c.UserID, 200)
		redeem(ticket, c.UserID, 403)
		revoked := issue()
		checkMarket(true, true)
		if output := post("invoke", 200); !strings.Contains(output, want) {
			t.Fatal(output)
		}
		if _, err := store.invoke(t.Context(), adminCaller("org", "other"), key, call); err == nil {
			t.Fatal("shared installation")
		}
		if err := store.DeleteAuthRule("org", "reviewer", "", "request", rule.ID); err != nil {
			t.Fatal(err)
		}
		redeem(revoked, c.UserID, 403)
		post("invoke", 403)
		checkMarket(false, false)
	}
}
