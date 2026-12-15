package governance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	BuiltinWebToolsPluginKey = "builtin_web_tools"
	ToolWebSearch            = "web_search"
	ToolWebFetch             = "web_fetch"
)

// WebToolsConfig defines W01 enterprise managed web search & fetch tool settings.
// Credentials are referenced ONLY by secret_id/grant_id (never raw API keys).
type WebToolsConfig struct {
	TenantID         string   `json:"tenant_id"`
	Provider         string   `json:"provider"` // tavily | brave | bing | searxng | custom
	CredentialSecret string   `json:"credential_secret_id,omitempty"`
	CredentialGrant  string   `json:"credential_grant_id,omitempty"`
	AllowedDomains   []string `json:"allowed_domains,omitempty"`
	BlockedDomains   []string `json:"blocked_domains,omitempty"`
	TimeoutMillis    int64    `json:"timeout_ms"`
	MaxResults       int      `json:"max_results"`
	SearchEnabled    bool     `json:"search_enabled"`
	FetchEnabled     bool     `json:"fetch_enabled"`
	UpdatedBy        string   `json:"updated_by,omitempty"`
	UpdatedAt        int64    `json:"updated_at"`
	Revision         int64    `json:"revision"`
}

// TenantReadinessItem reports I05 tenant initialization readiness per subsystem.
type TenantReadinessItem struct {
	Component string `json:"component"` // identity_policy | plugins_catalog | web_tools | quota_workflow | knowledge_space
	Ready     bool   `json:"ready"`
	Detail    string `json:"detail"`
}

type TenantInitResult struct {
	TenantID      string                `json:"tenant_id"`
	AlreadyReady  bool                  `json:"already_ready"`
	Ready         bool                  `json:"ready"`
	Items         []TenantReadinessItem `json:"items"`
	InitializedAt int64                 `json:"initialized_at"`
}

// BidirectionalAuthzView supports I02 (query by resource -> subjects/rules, or by subject -> resources/reasons).
type ResourceAuthzSummary struct {
	PluginKey string     `json:"plugin_key"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	Rules     []AuthRule `json:"rules"`
}

func (s *Store) initPhase3Schema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS web_tools_configs (
			tenant_id TEXT PRIMARY KEY,
			provider TEXT NOT NULL DEFAULT 'tavily',
			credential_secret_id TEXT NOT NULL DEFAULT '',
			credential_grant_id TEXT NOT NULL DEFAULT '',
			allowed_domains_json TEXT NOT NULL DEFAULT '[]',
			blocked_domains_json TEXT NOT NULL DEFAULT '[]',
			timeout_ms INTEGER NOT NULL DEFAULT 10000,
			max_results INTEGER NOT NULL DEFAULT 10,
			search_enabled INTEGER NOT NULL DEFAULT 1,
			fetch_enabled INTEGER NOT NULL DEFAULT 0,
			updated_by TEXT NOT NULL DEFAULT '',
			updated_at_ms INTEGER NOT NULL,
			revision INTEGER NOT NULL DEFAULT 1
		)`,
		`CREATE TABLE IF NOT EXISTS tenant_init_records (
			tenant_id TEXT PRIMARY KEY,
			initialized_by TEXT NOT NULL,
			initialized_at_ms INTEGER NOT NULL,
			revision INTEGER NOT NULL DEFAULT 1
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("init phase3 schema: %w", err)
		}
	}
	return nil
}

// --- W01: Enterprise Managed Web Search & Web Fetch ---

func (s *Store) UpsertWebToolsConfig(tenantID, actor, requestID string, cfg WebToolsConfig) (WebToolsConfig, error) {
	if err := RejectCredentials(cfg.Provider, cfg.CredentialSecret, cfg.CredentialGrant); err != nil {
		return WebToolsConfig{}, err
	}
	if strings.TrimSpace(cfg.Provider) == "" {
		cfg.Provider = "tavily"
	}
	if cfg.TimeoutMillis < 1000 || cfg.TimeoutMillis > 60000 {
		cfg.TimeoutMillis = 10000
	}
	if cfg.MaxResults < 1 || cfg.MaxResults > 50 {
		cfg.MaxResults = 10
	}
	tx, err := s.db.Begin()
	if err != nil {
		return WebToolsConfig{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return WebToolsConfig{}, err
	}
	now := time.Now().UTC().UnixMilli()
	var prevRev int64
	_ = tx.QueryRow(`SELECT revision FROM web_tools_configs WHERE tenant_id = ?`, tenantID).Scan(&prevRev)
	cfg.TenantID = tenantID
	cfg.UpdatedBy = actor
	cfg.UpdatedAt = now
	cfg.Revision = prevRev + 1
	sInt, fInt := 0, 0
	if cfg.SearchEnabled {
		sInt = 1
	}
	if cfg.FetchEnabled {
		fInt = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO web_tools_configs (
			tenant_id, provider, credential_secret_id, credential_grant_id, allowed_domains_json, blocked_domains_json,
			timeout_ms, max_results, search_enabled, fetch_enabled, updated_by, updated_at_ms, revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(tenant_id) DO UPDATE SET
			provider=excluded.provider, credential_secret_id=excluded.credential_secret_id,
			credential_grant_id=excluded.credential_grant_id, allowed_domains_json=excluded.allowed_domains_json,
			blocked_domains_json=excluded.blocked_domains_json, timeout_ms=excluded.timeout_ms,
			max_results=excluded.max_results, search_enabled=excluded.search_enabled,
			fetch_enabled=excluded.fetch_enabled, updated_by=excluded.updated_by,
			updated_at_ms=excluded.updated_at_ms, revision=excluded.revision
	`, tenantID, cfg.Provider, cfg.CredentialSecret, cfg.CredentialGrant,
		marshalJSON(cfg.AllowedDomains, "[]"), marshalJSON(cfg.BlockedDomains, "[]"),
		cfg.TimeoutMillis, cfg.MaxResults, sInt, fInt, actor, now, cfg.Revision); err != nil {
		return WebToolsConfig{}, err
	}

	// Register managed built-in plugin entry in catalog with exact enabled tools
	var tools []string
	if cfg.SearchEnabled {
		tools = append(tools, ToolWebSearch)
	}
	if cfg.FetchEnabled {
		tools = append(tools, ToolWebFetch)
	}
	status := StatusApproved
	if len(tools) == 0 {
		status = StatusBlocked
	}
	_, _ = tx.Exec(`
		INSERT INTO plugin_catalog_entries (
			tenant_id, plugin_key, kind, source_type, name, description, status, risk_tier,
			active_version, allowed_tools_json, denied_tools_json, tool_digests_json, allowed_roles_json,
			approved_by, approved_at_ms, updated_at_ms, revision
		) VALUES (?, ?, 'mcp', 'builtin', '企业联网工具 (Web Search & Fetch)', '受管联网搜索与网页正文抓取', ?, 'medium', '1.0.0', ?, '[]', '{}', '[]', ?, ?, ?, 1)
		ON CONFLICT(tenant_id, plugin_key) DO UPDATE SET
			status=excluded.status, allowed_tools_json=excluded.allowed_tools_json, updated_at_ms=excluded.updated_at_ms, revision=plugin_catalog_entries.revision+1
	`, tenantID, BuiltinWebToolsPluginKey, status, marshalJSON(tools, "[]"), actor, now, now)

	_ = appendAuditTx(tx, tenantID, requestID, actor, "", "web_tools.config_updated", BuiltinWebToolsPluginKey, "1.0.0", "succeeded", fmt.Sprintf("provider=%s search=%v fetch=%v", cfg.Provider, cfg.SearchEnabled, cfg.FetchEnabled), now)
	if err := tx.Commit(); err != nil {
		return WebToolsConfig{}, err
	}
	return cfg, nil
}

func (s *Store) GetWebToolsConfig(tenantID string) (WebToolsConfig, error) {
	var cfg WebToolsConfig
	var allowedJSON, blockedJSON string
	var sInt, fInt int
	err := s.db.QueryRow(`
		SELECT tenant_id, provider, credential_secret_id, credential_grant_id, allowed_domains_json, blocked_domains_json,
		       timeout_ms, max_results, search_enabled, fetch_enabled, updated_by, updated_at_ms, revision
		FROM web_tools_configs WHERE tenant_id = ?
	`, tenantID).Scan(&cfg.TenantID, &cfg.Provider, &cfg.CredentialSecret, &cfg.CredentialGrant,
		&allowedJSON, &blockedJSON, &cfg.TimeoutMillis, &cfg.MaxResults, &sInt, &fInt, &cfg.UpdatedBy, &cfg.UpdatedAt, &cfg.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return WebToolsConfig{TenantID: tenantID, Provider: "tavily", TimeoutMillis: 10000, MaxResults: 10, SearchEnabled: true}, nil
	}
	if err != nil {
		return WebToolsConfig{}, err
	}
	cfg.AllowedDomains = unmarshalStringSlice(allowedJSON)
	cfg.BlockedDomains = unmarshalStringSlice(blockedJSON)
	cfg.SearchEnabled = sInt != 0
	cfg.FetchEnabled = fInt != 0
	return cfg, nil
}

// EvaluateWebToolCall enforces W01: separate web_search vs web_fetch permission + domain allow/block list + audit (both allow & deny).
func (s *Store) EvaluateWebToolCall(tenantID, requestID string, subject SubjectContext, toolName, targetURL string) AccessDecision {
	auditDecision := func(dec AccessDecision) AccessDecision {
		outcome := "succeeded"
		if !dec.Allowed {
			outcome = "denied"
		}
		if tx, err := s.db.Begin(); err == nil {
			_ = appendAuditTx(tx, tenantID, requestID, subject.UserID, "web_tools", "web_tool."+outcome, BuiltinWebToolsPluginKey, "1.0.0", outcome, "tool="+toolName+" reason="+dec.Reason, time.Now().UTC().UnixMilli())
			_ = tx.Commit()
		}
		return dec
	}
	cfg, _ := s.GetWebToolsConfig(tenantID)
	if toolName == ToolWebSearch && !cfg.SearchEnabled {
		return auditDecision(AccessDecision{Allowed: false, Reason: "web_search_disabled_by_tenant", PluginKey: BuiltinWebToolsPluginKey, Action: ActionUse, ToolName: toolName})
	}
	if toolName == ToolWebFetch && !cfg.FetchEnabled {
		return auditDecision(AccessDecision{Allowed: false, Reason: "web_fetch_disabled_by_tenant", PluginKey: BuiltinWebToolsPluginKey, Action: ActionUse, ToolName: toolName})
	}
	dec := s.EvaluateSubjectAccess(tenantID, BuiltinWebToolsPluginKey, ActionUse, toolName, subject)
	if !dec.Allowed {
		return auditDecision(dec)
	}
	if toolName == ToolWebFetch && strings.TrimSpace(targetURL) != "" {
		parsed, err := url.Parse(strings.TrimSpace(targetURL))
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" {
			return auditDecision(AccessDecision{Allowed: false, Reason: "invalid_target_url", PluginKey: BuiltinWebToolsPluginKey, Action: ActionUse, ToolName: toolName})
		}
		host := strings.ToLower(parsed.Hostname())
		for _, blocked := range cfg.BlockedDomains {
			if b := strings.ToLower(strings.TrimSpace(blocked)); b != "" && (host == b || strings.HasSuffix(host, "."+b)) {
				return auditDecision(AccessDecision{Allowed: false, Reason: "target_domain_blocked", PluginKey: BuiltinWebToolsPluginKey, Action: ActionUse, ToolName: toolName})
			}
		}
		if len(cfg.AllowedDomains) > 0 {
			matched := false
			for _, allowed := range cfg.AllowedDomains {
				if a := strings.ToLower(strings.TrimSpace(allowed)); a != "" && (host == a || strings.HasSuffix(host, "."+a)) {
					matched = true
					break
				}
			}
			if !matched {
				return auditDecision(AccessDecision{Allowed: false, Reason: "target_domain_not_in_allowlist", PluginKey: BuiltinWebToolsPluginKey, Action: ActionUse, ToolName: toolName})
			}
		}
	}
	return auditDecision(dec)
}

type WebToolExecutionResult struct {
	Tool       string   `json:"tool"`
	Target     string   `json:"target"`
	StatusCode int      `json:"status_code,omitempty"`
	Title      string   `json:"title,omitempty"`
	Excerpt    string   `json:"excerpt,omitempty"`
	Sources    []string `json:"sources"`
}

var htmlTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var htmlTagRe = regexp.MustCompile(`(?is)<[^>]+>`)

// ExecuteManagedWebTool executes W01 web_search or web_fetch ONLY after authorization, domain policy, and audit checks pass.
func (s *Store) ExecuteManagedWebTool(ctx context.Context, tenantID, requestID string, subject SubjectContext, toolName, queryOrURL string, httpClient *http.Client) (WebToolExecutionResult, error) {
	dec := s.EvaluateWebToolCall(tenantID, requestID, subject, toolName, queryOrURL)
	if !dec.Allowed {
		return WebToolExecutionResult{}, fmt.Errorf("%w: %s", ErrForbidden, dec.Reason)
	}
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	switch toolName {
	case ToolWebFetch:
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(queryOrURL), nil)
		if err != nil {
			return WebToolExecutionResult{}, err
		}
		req.Header.Set("User-Agent", "Praxis-Managed-WebFetch/1.0")
		resp, err := client.Do(req)
		if err != nil {
			return WebToolExecutionResult{}, err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
		text := string(raw)
		title := ""
		if m := htmlTitleRe.FindStringSubmatch(text); len(m) > 1 {
			title = strings.TrimSpace(m[1])
		}
		plain := strings.TrimSpace(htmlTagRe.ReplaceAllString(text, " "))
		if len(plain) > 1000 {
			plain = plain[:1000]
		}
		return WebToolExecutionResult{
			Tool: ToolWebFetch, Target: queryOrURL, StatusCode: resp.StatusCode,
			Title: title, Excerpt: plain, Sources: []string{queryOrURL},
		}, nil
	case ToolWebSearch:
		searchEndpoint := strings.TrimSpace(os.Getenv("PRAXIS_WEB_SEARCH_URL"))
		if searchEndpoint == "" {
			return WebToolExecutionResult{}, errors.New("managed web_search provider (PRAXIS_WEB_SEARCH_URL) is not configured")
		}
		u := strings.TrimRight(searchEndpoint, "/") + "?q=" + url.QueryEscape(strings.TrimSpace(queryOrURL))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return WebToolExecutionResult{}, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return WebToolExecutionResult{}, err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return WebToolExecutionResult{}, fmt.Errorf("web_search provider returned HTTP %d", resp.StatusCode)
		}
		excerpt := strings.TrimSpace(string(raw))
		if len(excerpt) > 1000 {
			excerpt = excerpt[:1000]
		}
		return WebToolExecutionResult{
			Tool: ToolWebSearch, Target: queryOrURL, StatusCode: resp.StatusCode,
			Excerpt: excerpt, Sources: []string{u},
		}, nil
	default:
		return WebToolExecutionResult{}, fmt.Errorf("unsupported web tool: %s", toolName)
	}
}

// --- I02: Bidirectional Authorization Lookup ---

func (s *Store) GetResourceAuthorization(tenantID, pluginKey string) (ResourceAuthzSummary, error) {
	entry, err := s.GetCatalogEntry(tenantID, pluginKey)
	if err != nil || entry == nil {
		return ResourceAuthzSummary{}, ErrNotFound
	}
	rules, err := s.ListAuthRules(tenantID, pluginKey)
	if err != nil {
		return ResourceAuthzSummary{}, err
	}
	return ResourceAuthzSummary{
		PluginKey: entry.PluginKey,
		Name:      entry.Name,
		Status:    entry.Status,
		Rules:     rules,
	}, nil
}

// --- I05: Idempotent Tenant Initialization & Readiness Check ---

func (s *Store) InitializeTenant(tenantID, actor, requestID string) (TenantInitResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return TenantInitResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var prevAt int64
	already := false
	err = tx.QueryRow(`SELECT initialized_at_ms FROM tenant_init_records WHERE tenant_id = ?`, tenantID).Scan(&prevAt)
	if err == nil {
		already = true
	}

	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return TenantInitResult{}, err
	}
	if _, err := s.ensureDefaultWorkflowTx(tx, tenantID, WorkflowBusinessPluginPublish); err != nil {
		return TenantInitResult{}, err
	}
	if _, err := s.ensureDefaultWorkflowTx(tx, tenantID, WorkflowBusinessQuotaRequest); err != nil {
		return TenantInitResult{}, err
	}
	now := time.Now().UTC().UnixMilli()
	if !already {
		_, err = tx.Exec(`INSERT OR IGNORE INTO tenant_init_records (tenant_id, initialized_by, initialized_at_ms, revision) VALUES (?, ?, ?, 1)`,
			tenantID, actor, now)
		if err != nil {
			return TenantInitResult{}, err
		}
		_ = appendAuditTx(tx, tenantID, requestID, actor, "", "tenant.initialized", tenantID, "", "succeeded", "idempotent bootstrap complete", now)
		prevAt = now
	}
	if err := tx.Commit(); err != nil {
		return TenantInitResult{}, err
	}

	readiness := s.CheckTenantReadiness(tenantID)
	readiness.AlreadyReady = already
	readiness.InitializedAt = prevAt
	return readiness, nil
}

func (s *Store) CheckTenantReadiness(tenantID string) TenantInitResult {
	var catCount, wfCount, webCount int
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM plugin_catalog_entries WHERE tenant_id = ?`, tenantID).Scan(&catCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM workflow_definitions WHERE tenant_id = ? AND status = 'published'`, tenantID).Scan(&wfCount)
	_ = s.db.QueryRow(`SELECT COUNT(1) FROM web_tools_configs WHERE tenant_id = ?`, tenantID).Scan(&webCount)

	items := []TenantReadinessItem{
		{Component: "plugins_catalog", Ready: catCount > 0, Detail: fmt.Sprintf("%d catalog entries", catCount)},
		{Component: "approval_workflows", Ready: wfCount >= 2, Detail: fmt.Sprintf("%d published workflow definitions", wfCount)},
		{Component: "web_tools", Ready: webCount > 0, Detail: map[bool]string{true: "configured", false: "not configured"}[webCount > 0]},
	}
	allReady := catCount > 0 && wfCount >= 2

	probeDeps := []struct {
		component string
		envKey    string
	}{
		{"identity_service", "PRAXIS_IDENTITY_URL"},
		{"model_gateway", "PRAXIS_LLM_GATEWAY_URL"},
		{"usage_ledger", "PRAXIS_LLM_USAGE_URL"},
		{"knowledge_service", "PRAXIS_KNOWLEDGE_URL"},
	}
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	for _, dep := range probeDeps {
		endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv(dep.envKey)), "/")
		if endpoint == "" {
			continue
		}
		resp, err := client.Get(endpoint + "/ready")
		ok := err == nil && resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 300
		if resp != nil {
			_ = resp.Body.Close()
		}
		detail := "reachable"
		if !ok {
			allReady = false
			if err != nil {
				detail = "unreachable: " + err.Error()
			} else {
				detail = fmt.Sprintf("unhealthy HTTP %d", resp.StatusCode)
			}
		}
		items = append(items, TenantReadinessItem{Component: dep.component, Ready: ok, Detail: detail})
	}

	return TenantInitResult{
		TenantID: tenantID,
		Ready:    allReady,
		Items:    items,
	}
}

// Keep json import used even if refactored
var _ = json.Marshal
