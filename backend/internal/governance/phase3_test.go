package governance

import (
	"path/filepath"
	"testing"
)

func TestPhase3WebToolsBidirectionalAuthzAndTenantInit(t *testing.T) {
	store, err := NewStore(filepath.Join(t.TempDir(), "phase3.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// I05: Idempotent tenant initialization
	init1, err := store.InitializeTenant("t1", "admin-1", "req-init-1")
	if err != nil || !init1.Ready || init1.AlreadyReady {
		t.Fatalf("first init failed: %+v err=%v", init1, err)
	}
	init2, err := store.InitializeTenant("t1", "admin-1", "req-init-2")
	if err != nil || !init2.Ready || !init2.AlreadyReady {
		t.Fatalf("second idempotent init expected AlreadyReady=true: %+v err=%v", init2, err)
	}

	// W01: Configure web tools with search=true, fetch=true, allowed_domains=["docs.example.com"], blocked_domains=["internal.local"]
	_, err = store.UpsertWebToolsConfig("t1", "admin-1", "req-wt-1", WebToolsConfig{
		Provider:         "tavily",
		CredentialSecret: "secret_tavily_1",
		CredentialGrant:  "grant_tavily_1",
		AllowedDomains:   []string{"docs.example.com"},
		BlockedDomains:   []string{"internal.local"},
		TimeoutMillis:    8000,
		MaxResults:       5,
		SearchEnabled:    true,
		FetchEnabled:     true,
	})
	if err != nil {
		t.Fatalf("upsert web tools: %v", err)
	}

	// Grant emp-search-only ONLY web_search (NOT web_fetch!)
	_, err = store.UpsertAuthRule("t1", "admin-1", "", "req-wt-2", AuthRule{
		PluginKey:    BuiltinWebToolsPluginKey,
		Effect:       EffectAllow,
		ScopeType:    ScopeUser,
		ScopeID:      "emp-search-only",
		Actions:      []string{ActionUse},
		AllowedTools: []string{ToolWebSearch},
	})
	if err != nil {
		t.Fatal(err)
	}

	sub := SubjectContext{TenantID: "t1", UserID: "emp-search-only"}
	if d := store.EvaluateWebToolCall("t1", "req-eval-1", sub, ToolWebSearch, ""); !d.Allowed {
		t.Fatalf("expected web_search allowed, got %+v", d)
	}
	// Search-only employee MUST NOT be able to fetch page body!
	if d := store.EvaluateWebToolCall("t1", "req-eval-2", sub, ToolWebFetch, "https://docs.example.com/guide"); d.Allowed {
		t.Fatalf("W01 violation: search-only employee was allowed web_fetch: %+v", d)
	}

	// Grant emp-full both web_search and web_fetch; verify domain allowlist & blocklist
	_, _ = store.UpsertAuthRule("t1", "admin-1", "", "req-wt-3", AuthRule{
		PluginKey:    BuiltinWebToolsPluginKey,
		Effect:       EffectAllow,
		ScopeType:    ScopeUser,
		ScopeID:      "emp-full",
		Actions:      []string{ActionUse},
		AllowedTools: []string{ToolWebSearch, ToolWebFetch},
	})
	fullSub := SubjectContext{TenantID: "t1", UserID: "emp-full"}
	if d := store.EvaluateWebToolCall("t1", "req-eval-3", fullSub, ToolWebFetch, "https://docs.example.com/api"); !d.Allowed {
		t.Fatalf("expected allowed domain fetch to succeed, got %+v", d)
	}
	if d := store.EvaluateWebToolCall("t1", "req-eval-4", fullSub, ToolWebFetch, "https://evil.other.com/page"); d.Allowed {
		t.Fatalf("expected non-allowlisted domain fetch to be denied, got %+v", d)
	}

	// I02: Bidirectional resource -> rules lookup
	resAuthz, err := store.GetResourceAuthorization("t1", BuiltinWebToolsPluginKey)
	if err != nil || len(resAuthz.Rules) != 2 {
		t.Fatalf("expected 2 rules for %s, got %+v err=%v", BuiltinWebToolsPluginKey, resAuthz, err)
	}
}
