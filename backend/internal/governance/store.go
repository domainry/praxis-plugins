package governance

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	KindSaaS         = "saas"
	KindMCP          = "mcp"
	KindSkill        = "skill"
	KindPluginBundle = "plugin_bundle"

	SourceBuiltin          = "builtin"
	SourceEnterpriseUpload = "enterprise_upload"
	SourceRequestApproved  = "request_approved"

	StatusApproved      = "approved"
	StatusPendingReview = "pending_review"
	StatusBlocked       = "blocked"

	RiskLow    = "low"
	RiskMedium = "medium"
	RiskHigh   = "high"
)

var (
	ErrConflict = errors.New("resource conflict or already processed")
	ErrNotFound = errors.New("resource not found")
	ErrInvalid  = errors.New("invalid governance input")
)

type CatalogEntry struct {
	TenantID      string            `json:"tenant_id"`
	PluginKey     string            `json:"plugin_key"`
	Kind          string            `json:"kind"`                  // saas | mcp | skill | plugin_bundle
	SourceType    string            `json:"source_type,omitempty"` // builtin | enterprise_upload | request_approved
	Name          string            `json:"name"`
	Description   string            `json:"description,omitempty"`
	IconURL       string            `json:"icon_url,omitempty"`
	EndpointURL   string            `json:"endpoint_url,omitempty"`
	OAuthAppKey   string            `json:"oauth_app_key,omitempty"`
	Status        string            `json:"status"`    // approved | pending_review | blocked
	RiskTier      string            `json:"risk_tier"` // low | medium | high
	ActiveVersion string            `json:"active_version,omitempty"`
	PackageSHA256 string            `json:"package_sha256,omitempty"`
	AllowedTools  []string          `json:"allowed_tools,omitempty"`
	DeniedTools   []string          `json:"denied_tools,omitempty"`
	ToolDigests   map[string]string `json:"tool_digests,omitempty"`
	AllowedRoles  []string          `json:"allowed_roles,omitempty"`
	ApprovedBy    string            `json:"approved_by,omitempty"`
	ApprovedAt    int64             `json:"approved_at,omitempty"`
	UpdatedAt     int64             `json:"updated_at"`
	Revision      int64             `json:"revision"`
}

type TenantPolicy struct {
	TenantID             string `json:"tenant_id"`
	StrictAllowlist      bool   `json:"strict_allowlist"`
	AllowMemberCustomMCP bool   `json:"allow_member_custom_mcp"`
	RequireOAuthForSaaS  bool   `json:"require_oauth_for_saas"`
	DefaultToolMode      string `json:"default_tool_mode"` // approved_list | read_only | allow_all
	UpdatedBy            string `json:"updated_by,omitempty"`
	UpdatedAt            int64  `json:"updated_at"`
	Revision             int64  `json:"revision"`
}

type PluginAccessRequest struct {
	Manager, ApplicantName string   `json:"-"`
	ID                     string   `json:"id"`
	TenantID               string   `json:"tenant_id"`
	RequestedBy            string   `json:"requested_by"`
	ActorService           string   `json:"actor_service,omitempty"`
	PluginKey              string   `json:"plugin_key"`
	Kind                   string   `json:"kind"`
	Name                   string   `json:"name"`
	EndpointURL            string   `json:"endpoint_url,omitempty"`
	Justification          string   `json:"justification"`
	RequestedCapabilities  []string `json:"requested_capabilities,omitempty"`
	Status                 string   `json:"status"` // pending | approved | rejected
	ReviewedBy             string   `json:"reviewed_by,omitempty"`
	ReviewNote             string   `json:"review_note,omitempty"`
	ApprovedTools          []string `json:"approved_tools,omitempty"`
	TargetRevision         int64    `json:"target_revision,omitempty"`
	CreatedAt              int64    `json:"created_at"`
	ReviewedAt             int64    `json:"reviewed_at,omitempty"`
	Revision               int64    `json:"revision"`
}

type AuditEvent struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	RequestID     string `json:"request_id,omitempty"`
	Actor         string `json:"actor"`
	ActorService  string `json:"actor_service,omitempty"`
	Action        string `json:"action"`
	TargetKey     string `json:"target_key"`
	TargetVersion string `json:"target_version,omitempty"`
	Outcome       string `json:"outcome,omitempty"`
	Detail        string `json:"detail"`
	CreatedAt     int64  `json:"created_at"`
}

type AuditFilter struct {
	Actor     string
	TargetKey string
	RequestID string
	Action    string
	SinceMs   int64
	UntilMs   int64
}

type ToolEvalResult struct {
	Allowed       bool   `json:"allowed"`
	Reason        string `json:"reason"`
	PluginKey     string `json:"plugin_key"`
	ToolName      string `json:"tool_name"`
	ActiveVersion string `json:"active_version,omitempty"`
	EndpointURL   string `json:"endpoint_url,omitempty"`
}

type Store struct {
	deliveries deliveries
	db         *sql.DB

	packageDir string
}

func NewStore(dsn, packageDir string) (*Store, error) {
	if strings.TrimSpace(dsn) == "" || strings.TrimSpace(packageDir) == "" {
		return nil, errors.New("PostgreSQL DSN and package directory required")
	}
	if err := os.MkdirAll(packageDir, 0750); err != nil {
		return nil, fmt.Errorf("create packages dir: %w", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL configuration")
	}
	s := &Store{db: db, packageDir: packageDir}
	if err := s.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) initSchema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS plugin_installations(
 tenant_id TEXT NOT NULL,user_id TEXT NOT NULL,plugin_key TEXT NOT NULL,
 package_sha256 TEXT NOT NULL, tools_json TEXT NOT NULL,
 PRIMARY KEY(tenant_id,user_id,plugin_key))`,
		`CREATE TABLE IF NOT EXISTS plugin_tenant_policies (
			tenant_id TEXT PRIMARY KEY,
			strict_allowlist BIGINT NOT NULL DEFAULT 1,
			allow_member_custom_mcp BIGINT NOT NULL DEFAULT 0,
			require_oauth_for_saas BIGINT NOT NULL DEFAULT 1,
			default_tool_mode TEXT NOT NULL DEFAULT 'approved_list',
			updated_by TEXT NOT NULL DEFAULT '',
			updated_at_ms BIGINT NOT NULL,
			revision BIGINT NOT NULL DEFAULT 1
		)`,
		`CREATE TABLE IF NOT EXISTS plugin_catalog_entries (
			tenant_id TEXT NOT NULL,
			plugin_key TEXT NOT NULL,
			kind TEXT NOT NULL,
			source_type TEXT NOT NULL DEFAULT 'builtin',
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			icon_url TEXT NOT NULL DEFAULT '',
			endpoint_url TEXT NOT NULL DEFAULT '',
			oauth_app_key TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending_review',
			risk_tier TEXT NOT NULL DEFAULT 'medium',
			active_version TEXT NOT NULL DEFAULT '',
			package_sha256 TEXT NOT NULL DEFAULT '',
			allowed_tools_json TEXT NOT NULL DEFAULT '[]',
			denied_tools_json TEXT NOT NULL DEFAULT '[]',
			tool_digests_json TEXT NOT NULL DEFAULT '{}',
			allowed_roles_json TEXT NOT NULL DEFAULT '[]',
			approved_by TEXT NOT NULL DEFAULT '',
			approved_at_ms BIGINT NOT NULL DEFAULT 0,
			updated_at_ms BIGINT NOT NULL,
			revision BIGINT NOT NULL DEFAULT 1,
			PRIMARY KEY (tenant_id, plugin_key)
		)`,
		`CREATE TABLE IF NOT EXISTS plugin_workflow_applicants(tenant_id TEXT NOT NULL,resource_id TEXT NOT NULL,manager TEXT NOT NULL,display_name TEXT NOT NULL,PRIMARY KEY(tenant_id,resource_id))`,
		`CREATE TABLE IF NOT EXISTS plugin_access_requests (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			requested_by TEXT NOT NULL,
			actor_service TEXT NOT NULL DEFAULT '',
			plugin_key TEXT NOT NULL,
			kind TEXT NOT NULL,
			name TEXT NOT NULL,
			endpoint_url TEXT NOT NULL DEFAULT '',
			justification TEXT NOT NULL,
			requested_capabilities_json TEXT NOT NULL DEFAULT '[]',
			status TEXT NOT NULL DEFAULT 'pending',
			reviewed_by TEXT NOT NULL DEFAULT '',
			review_note TEXT NOT NULL DEFAULT '',
			approved_tools_json TEXT NOT NULL DEFAULT '[]',
			target_revision BIGINT NOT NULL DEFAULT 0,
			created_at_ms BIGINT NOT NULL,
			reviewed_at_ms BIGINT NOT NULL DEFAULT 0,
			revision BIGINT NOT NULL DEFAULT 1
		)`,
		`CREATE INDEX IF NOT EXISTS idx_plugin_requests_tenant_status ON plugin_access_requests(tenant_id, status, created_at_ms DESC)`,
		`CREATE TABLE IF NOT EXISTS plugin_auth_rules (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			plugin_key TEXT NOT NULL,
			effect TEXT NOT NULL,
			scope_type TEXT NOT NULL,
			scope_id TEXT NOT NULL DEFAULT '',
			include_sub_orgs BIGINT NOT NULL DEFAULT 0,
			actions_json TEXT NOT NULL DEFAULT '["use"]',
			allowed_tools_json TEXT NOT NULL DEFAULT '[]',
			denied_tools_json TEXT NOT NULL DEFAULT '[]',
			valid_from_ms BIGINT NOT NULL DEFAULT 0,
			valid_until_ms BIGINT NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			created_by TEXT NOT NULL DEFAULT '',
			updated_at_ms BIGINT NOT NULL,
			revision BIGINT NOT NULL DEFAULT 1
		)`,
		`CREATE INDEX IF NOT EXISTS idx_plugin_auth_rules_lookup ON plugin_auth_rules(tenant_id, plugin_key, status)`,
		`CREATE TABLE IF NOT EXISTS plugin_audit_events (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			request_id TEXT NOT NULL DEFAULT '',
			actor_id TEXT NOT NULL,
			actor_service TEXT NOT NULL DEFAULT '',
			action TEXT NOT NULL,
			target_key TEXT NOT NULL,
			target_version TEXT NOT NULL DEFAULT '',
			outcome TEXT NOT NULL DEFAULT 'succeeded',
			detail TEXT NOT NULL DEFAULT '',
			created_at_ms BIGINT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_plugin_audit_tenant_time ON plugin_audit_events(tenant_id, created_at_ms DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_plugin_audit_request_id ON plugin_audit_events(tenant_id, request_id)`,
		`CREATE TABLE IF NOT EXISTS plugin_publish_events (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			plugin_key TEXT NOT NULL,
			version TEXT NOT NULL DEFAULT '',
			event_type TEXT NOT NULL,
			actor_id TEXT NOT NULL,
			created_at_ms BIGINT NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("init schema: %w", err)
		}
	}
	if err := s.initPhase2Schema(); err != nil {
		return err
	}
	return s.initPhase3Schema()
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func marshalJSON(v any, fallback string) string {
	if v == nil {
		return fallback
	}
	raw, err := json.Marshal(v)
	if err != nil || string(raw) == "null" {
		return fallback
	}
	return string(raw)
}

func unmarshalStringSlice(raw string) []string {
	var out []string
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func unmarshalStringMap(raw string) map[string]string {
	var out map[string]string
	if strings.TrimSpace(raw) == "" || raw == "{}" {
		return nil
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func (s *Store) ensureTenantSeededTx(tx *sql.Tx, tenantID string) error {
	now := time.Now().UTC().UnixMilli()
	result, err := tx.Exec(`
 INSERT INTO plugin_tenant_policies (tenant_id, strict_allowlist, allow_member_custom_mcp, require_oauth_for_saas, default_tool_mode, updated_by, updated_at_ms, revision)
 VALUES ($1, 1, 0, 1, 'approved_list', 'system', $2, 1)
 ON CONFLICT (tenant_id) DO NOTHING
 `, tenantID, now)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil || inserted == 0 {
		return err
	}
	seeds := []CatalogEntry{
		{TenantID: tenantID, PluginKey: "feishu", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "飞书 / Lark", Description: "企业文档、日历、会议与消息协同", OAuthAppKey: "feishu", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"search_docs", "read_doc", "list_calendar_events", "send_message"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "dingtalk", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "钉钉 / DingTalk", Description: "企业组织协同、待办与会议纪要同步", OAuthAppKey: "dingtalk", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"search_docs", "create_todo", "list_meetings"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "wecom", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "企业微信 / WeCom", Description: "企业微信日程、微盘与群消息联动", OAuthAppKey: "wecom", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"list_calendar", "search_drive"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "github", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "GitHub", Description: "代码仓库、Issue 与 Pull Request 协作", OAuthAppKey: "github", Status: StatusApproved, RiskTier: RiskMedium, ActiveVersion: "1.0.0", AllowedTools: []string{"list_issues", "read_pr", "search_code"}, DeniedTools: []string{"delete_repo", "force_push"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "jira", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Jira", Description: "企业级项目管理与研发需求跟踪", OAuthAppKey: "jira", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"search_issues", "get_issue", "create_issue"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "notion", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Notion", Description: "团队知识库与项目笔记检索", OAuthAppKey: "notion", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"search_pages", "read_page"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "slack", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Slack", Description: "团队频道消息与工作流通知", OAuthAppKey: "slack", Status: StatusApproved, RiskTier: RiskMedium, ActiveVersion: "1.0.0", AllowedTools: []string{"list_channels", "read_thread"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "gmail", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Gmail", Description: "企业邮件搜索与只读上下文同步", OAuthAppKey: "google", Status: StatusApproved, RiskTier: RiskMedium, ActiveVersion: "1.0.0", AllowedTools: []string{"search_messages", "read_message"}, DeniedTools: []string{"delete_message"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "google_drive", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Google Drive", Description: "云端文档与共享知识库检索", OAuthAppKey: "google", Status: StatusApproved, RiskTier: RiskMedium, ActiveVersion: "1.0.0", AllowedTools: []string{"search_files", "read_file"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "linear", Kind: KindSaaS, SourceType: SourceBuiltin, Name: "Linear", Description: "敏捷研发任务与缺陷流转", OAuthAppKey: "linear", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"list_issues", "create_issue"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "skill_meeting_summary", Kind: KindSkill, SourceType: SourceBuiltin, Name: "企业会议纪要 Skill", Description: "自动提炼参会人、决策结论、风险项与 Action Items", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"summarize_meeting", "extract_todos"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "skill_weekly_report", Kind: KindSkill, SourceType: SourceBuiltin, Name: "研发周报生成 Skill", Description: "汇总本周会议、PR 与待办生成结构化周报", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"generate_weekly_report"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		{TenantID: tenantID, PluginKey: "mcp_enterprise_kb", Kind: KindMCP, SourceType: SourceBuiltin, Name: "企业内部知识库 MCP", Description: "连接企业内网只读 RAG 检索服务", EndpointURL: "https://mcp.internal.example/kb", Status: StatusApproved, RiskTier: RiskLow, ActiveVersion: "1.0.0", AllowedTools: []string{"kb_search", "kb_get_doc"}, ApprovedBy: "system", ApprovedAt: now, UpdatedAt: now, Revision: 1},
	}
	for _, entry := range seeds {
		if _, err := tx.Exec(`
			INSERT INTO plugin_catalog_entries (
				tenant_id, plugin_key, kind, source_type, name, description, icon_url, endpoint_url, oauth_app_key,
				status, risk_tier, active_version, package_sha256, allowed_tools_json, denied_tools_json,
				tool_digests_json, allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21) ON CONFLICT DO NOTHING`, entry.TenantID, entry.PluginKey, entry.Kind, entry.SourceType, entry.Name, entry.Description, entry.IconURL,
			entry.EndpointURL, entry.OAuthAppKey, entry.Status, entry.RiskTier, entry.ActiveVersion, entry.PackageSHA256,
			marshalJSON(entry.AllowedTools, "[]"), marshalJSON(entry.DeniedTools, "[]"),
			marshalJSON(entry.ToolDigests, "{}"), marshalJSON(entry.AllowedRoles, "[]"),
			entry.ApprovedBy, entry.ApprovedAt, entry.UpdatedAt, entry.Revision); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ensureSeeded(tenantID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return err
	}
	return tx.Commit()
}

func appendAuditTx(tx *sql.Tx, tenantID, requestID, actor, actorService, action, targetKey, targetVersion, outcome, detail string, now int64) error {
	if outcome == "" {
		outcome = "succeeded"
	}
	_, err := tx.Exec(`
		INSERT INTO plugin_audit_events (id, tenant_id, request_id, actor_id, actor_service, action, target_key, target_version, outcome, detail, created_at_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, newID("aud"), tenantID, requestID, actor, actorService, action, targetKey, targetVersion, outcome, detail, now)
	return err
}

func (s *Store) GetPolicy(tenantID string) TenantPolicy {
	_ = s.ensureSeeded(tenantID)
	var p TenantPolicy
	var strict, customMCP, oauthSaaS int
	err := s.db.QueryRow(`
		SELECT tenant_id, strict_allowlist, allow_member_custom_mcp, require_oauth_for_saas, default_tool_mode, updated_by, updated_at_ms, revision
		FROM plugin_tenant_policies WHERE tenant_id = $1
	`, tenantID).Scan(&p.TenantID, &strict, &customMCP, &oauthSaaS, &p.DefaultToolMode, &p.UpdatedBy, &p.UpdatedAt, &p.Revision)
	if err != nil {
		return TenantPolicy{TenantID: tenantID, StrictAllowlist: true, RequireOAuthForSaaS: true, DefaultToolMode: "approved_list", Revision: 1}
	}
	p.StrictAllowlist = strict != 0
	p.AllowMemberCustomMCP = customMCP != 0
	p.RequireOAuthForSaaS = oauthSaaS != 0
	return p
}

func (s *Store) UpdatePolicy(tenantID, actor, actorService, requestID string, next TenantPolicy) (TenantPolicy, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return TenantPolicy{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return TenantPolicy{}, err
	}
	now := time.Now().UTC().UnixMilli()
	if next.DefaultToolMode == "" {
		next.DefaultToolMode = "approved_list"
	}
	strictInt, customInt, oauthInt := 0, 0, 0
	if next.StrictAllowlist {
		strictInt = 1
	}
	if next.AllowMemberCustomMCP {
		customInt = 1
	}
	if next.RequireOAuthForSaaS {
		oauthInt = 1
	}
	next.TenantID = tenantID
	next.UpdatedBy = actor
	next.UpdatedAt = now
	if err := tx.QueryRow(`
		UPDATE plugin_tenant_policies
		SET strict_allowlist = $1, allow_member_custom_mcp = $2, require_oauth_for_saas = $3, default_tool_mode = $4, updated_by = $5, updated_at_ms = $6, revision = revision + 1
		WHERE tenant_id = $7 RETURNING revision
	`, strictInt, customInt, oauthInt, next.DefaultToolMode, actor, now, tenantID).Scan(&next.Revision); err != nil {
		return TenantPolicy{}, err
	}
	detail := fmt.Sprintf("strict=%v custom_mcp=%v oauth_saas=%v mode=%s", next.StrictAllowlist, next.AllowMemberCustomMCP, next.RequireOAuthForSaaS, next.DefaultToolMode)
	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "policy.updated", "tenant_policy", "", "succeeded", detail, now); err != nil {
		return TenantPolicy{}, err
	}
	if err := tx.Commit(); err != nil {
		return TenantPolicy{}, err
	}
	return next, nil
}

func scanCatalogEntry(scanner interface{ Scan(...any) error }) (CatalogEntry, error) {
	var e CatalogEntry
	var allowedJSON, deniedJSON, digestsJSON, rolesJSON string
	if err := scanner.Scan(
		&e.TenantID, &e.PluginKey, &e.Kind, &e.SourceType, &e.Name, &e.Description, &e.IconURL,
		&e.EndpointURL, &e.OAuthAppKey, &e.Status, &e.RiskTier, &e.ActiveVersion, &e.PackageSHA256,
		&allowedJSON, &deniedJSON, &digestsJSON, &rolesJSON, &e.ApprovedBy, &e.ApprovedAt, &e.UpdatedAt, &e.Revision,
	); err != nil {
		return CatalogEntry{}, err
	}
	e.AllowedTools = unmarshalStringSlice(allowedJSON)
	e.DeniedTools = unmarshalStringSlice(deniedJSON)
	e.ToolDigests = unmarshalStringMap(digestsJSON)
	e.AllowedRoles = unmarshalStringSlice(rolesJSON)
	return e, nil
}

func (s *Store) GetCatalogEntry(tenantID, pluginKey string) (*CatalogEntry, error) {
	_ = s.ensureSeeded(tenantID)
	row := s.db.QueryRow(`
		SELECT tenant_id, plugin_key, kind, source_type, name, description, icon_url, endpoint_url, oauth_app_key,
		       status, risk_tier, active_version, package_sha256, allowed_tools_json, denied_tools_json,
		       tool_digests_json, allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
		FROM plugin_catalog_entries WHERE tenant_id = $1 AND plugin_key = $2
	`, tenantID, strings.TrimSpace(pluginKey))
	e, err := scanCatalogEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *Store) ListCatalogPaged(tenantID string, onlyApproved bool, kind, search string, page, pageSize int) ([]CatalogEntry, int, error) {
	if err := s.ensureSeeded(tenantID); err != nil {
		return nil, 0, err
	}
	where := []string{"tenant_id = $1"}
	args := []any{tenantID}
	if onlyApproved {
		where = append(where, fmt.Sprintf("status = $%d", len(args)+1))
		args = append(args, StatusApproved)
	}
	if kind = strings.TrimSpace(kind); kind != "" && kind != "all" {
		where = append(where, fmt.Sprintf("kind = $%d", len(args)+1))
		args = append(args, kind)
	}
	if search = strings.TrimSpace(search); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		where = append(where, fmt.Sprintf("(LOWER(plugin_key) LIKE $%[1]d OR LOWER(name) LIKE $%[1]d OR LOWER(description) LIKE $%[1]d)", len(args)+1))
		args = append(args, like)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM plugin_catalog_entries WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	querySQL := `
		SELECT tenant_id, plugin_key, kind, source_type, name, description, icon_url, endpoint_url, oauth_app_key,
		       status, risk_tier, active_version, package_sha256, allowed_tools_json, denied_tools_json,
		       tool_digests_json, allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
		FROM plugin_catalog_entries WHERE ` + whereSQL + ` ORDER BY kind ASC, plugin_key ASC`
	queryArgs := append([]any(nil), args...)
	if pageSize > 0 {
		if page < 1 {
			page = 1
		}
		querySQL += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(queryArgs)+1, len(queryArgs)+2)
		queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	}
	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]CatalogEntry, 0)
	for rows.Next() {
		e, err := scanCatalogEntry(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

func (s *Store) ListCatalog(tenantID string, onlyApproved bool) []CatalogEntry {
	items, _, _ := s.ListCatalogPaged(tenantID, onlyApproved, "", "", 1, 0)
	return items
}

func (s *Store) UpsertCatalogEntry(tenantID, actor, actorService, requestID string, entry CatalogEntry) (CatalogEntry, error) {
	entry.PluginKey = strings.TrimSpace(entry.PluginKey)
	if entry.PluginKey == "" {
		return CatalogEntry{}, errors.New("plugin_key is required")
	}
	if err := RejectCredentials(entry.Name, entry.Description, entry.EndpointURL); err != nil {
		return CatalogEntry{}, err
	}
	if entry.Name == "" {
		entry.Name = entry.PluginKey
	}
	if entry.Kind == "" {
		entry.Kind = KindMCP
	}
	if entry.SourceType == "" {
		entry.SourceType = SourceBuiltin
	}
	if entry.Status == "" {
		entry.Status = StatusPendingReview
	}
	if entry.RiskTier == "" {
		entry.RiskTier = RiskMedium
	}

	tx, err := s.db.Begin()
	if err != nil {
		return CatalogEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return CatalogEntry{}, err
	}
	now := time.Now().UTC().UnixMilli()
	var prevRev int64
	var prevApprovedBy string
	var prevApprovedAt int64
	err = tx.QueryRow(`SELECT revision, approved_by, approved_at_ms FROM plugin_catalog_entries WHERE tenant_id = $1 AND plugin_key = $2`, tenantID, entry.PluginKey).
		Scan(&prevRev, &prevApprovedBy, &prevApprovedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return CatalogEntry{}, err
	}
	entry.TenantID = tenantID
	entry.UpdatedAt = now
	entry.Revision = prevRev + 1
	if entry.Status == StatusApproved {
		entry.ApprovedBy = actor
		entry.ApprovedAt = now
	} else {
		entry.ApprovedBy = prevApprovedBy
		entry.ApprovedAt = prevApprovedAt
	}
	if _, err := tx.Exec(`
		INSERT INTO plugin_catalog_entries (
			tenant_id, plugin_key, kind, source_type, name, description, icon_url, endpoint_url, oauth_app_key,
			status, risk_tier, active_version, package_sha256, allowed_tools_json, denied_tools_json,
			tool_digests_json, allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		ON CONFLICT(tenant_id, plugin_key) DO UPDATE SET
			kind=excluded.kind, source_type=excluded.source_type, name=excluded.name, description=excluded.description,
			icon_url=excluded.icon_url, endpoint_url=excluded.endpoint_url, oauth_app_key=excluded.oauth_app_key,
			status=excluded.status, risk_tier=excluded.risk_tier, active_version=excluded.active_version,
			package_sha256=excluded.package_sha256, allowed_tools_json=excluded.allowed_tools_json,
			denied_tools_json=excluded.denied_tools_json, tool_digests_json=excluded.tool_digests_json,
			allowed_roles_json=excluded.allowed_roles_json, approved_by=excluded.approved_by,
			approved_at_ms=excluded.approved_at_ms, updated_at_ms=excluded.updated_at_ms, revision=excluded.revision
	`, entry.TenantID, entry.PluginKey, entry.Kind, entry.SourceType, entry.Name, entry.Description, entry.IconURL,
		entry.EndpointURL, entry.OAuthAppKey, entry.Status, entry.RiskTier, entry.ActiveVersion, entry.PackageSHA256,
		marshalJSON(entry.AllowedTools, "[]"), marshalJSON(entry.DeniedTools, "[]"),
		marshalJSON(entry.ToolDigests, "{}"), marshalJSON(entry.AllowedRoles, "[]"),
		entry.ApprovedBy, entry.ApprovedAt, entry.UpdatedAt, entry.Revision); err != nil {
		return CatalogEntry{}, err
	}
	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "catalog.upsert", entry.PluginKey, entry.ActiveVersion, "succeeded", fmt.Sprintf("status=%s risk=%s rev=%d", entry.Status, entry.RiskTier, entry.Revision), now); err != nil {
		return CatalogEntry{}, err
	}
	if entry.Status == StatusApproved {
		_, _ = tx.Exec(`INSERT INTO plugin_publish_events (id, tenant_id, plugin_key, version, event_type, actor_id, created_at_ms) VALUES ($1, $2, $3, $4, 'catalog.published', $5, $6)`,
			newID("pub"), tenantID, entry.PluginKey, entry.ActiveVersion, actor, now)
	}
	if err := tx.Commit(); err != nil {
		return CatalogEntry{}, err
	}
	return entry, nil
}

func (s *Store) DeleteCatalogEntry(tenantID, actor, actorService, requestID, pluginKey string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	res, err := tx.Exec(`DELETE FROM plugin_catalog_entries WHERE tenant_id = $1 AND plugin_key = $2`, tenantID, pluginKey)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	// End this catalog entry's lifetime. A new entry under the same key must
	// never inherit pending decisions, open workflows or old access grants.
	if _, err = tx.Exec(`UPDATE plugin_access_requests SET status='cancelled', review_note='catalog deleted', reviewed_at_ms=$1,revision=revision+1 WHERE tenant_id=$2 AND plugin_key=$3 AND status='pending'`, now, tenantID, pluginKey); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM plugin_auth_rules WHERE tenant_id=$1 AND plugin_key=$2`, tenantID, pluginKey); err != nil {
		return err
	}
	if err = invalidatePackageVersions(tx, tenantID, pluginKey, now); err != nil {
		return err
	}
	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "catalog.deleted", pluginKey, "", "succeeded", "removed from enterprise catalog", now); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateRequest submits an employee access request without accepting credentials (A03).
func (s *Store) CreateRequest(tenantID, requestedBy, actorService, requestID string, req PluginAccessRequest) (PluginAccessRequest, error) {
	if strings.TrimSpace(req.Name) == "" && strings.TrimSpace(req.PluginKey) == "" {
		return PluginAccessRequest{}, errors.New("name or plugin_key is required")
	}
	if err := RejectCredentials(req.Name, req.Justification, req.EndpointURL); err != nil {
		return PluginAccessRequest{}, err
	}
	for _, capItem := range req.RequestedCapabilities {
		if err := RejectCredentials(capItem); err != nil {
			return PluginAccessRequest{}, err
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return PluginAccessRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return PluginAccessRequest{}, err
	}
	now := time.Now().UTC().UnixMilli()
	req.ID = newID("req")
	req.TenantID = tenantID
	req.RequestedBy = requestedBy
	req.ActorService = actorService
	if strings.TrimSpace(req.PluginKey) == "" {
		req.PluginKey = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Name), " ", "_"))
	}
	if req.Kind == "" {
		req.Kind = KindMCP
	}
	req.PluginKey = strings.TrimSpace(req.PluginKey)
	req.TargetRevision = 0
	err = tx.QueryRow(`SELECT revision FROM plugin_catalog_entries WHERE tenant_id=$1 AND plugin_key=$2`, tenantID, req.PluginKey).Scan(&req.TargetRevision)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return PluginAccessRequest{}, err
	}
	req.Status = "pending"
	req.CreatedAt = now
	req.Revision = 1
	if _, err := tx.Exec("INSERT INTO plugin_workflow_applicants VALUES($1,$2,$3,$4)", tenantID, req.ID, req.Manager, req.ApplicantName); err != nil {
		return PluginAccessRequest{}, err
	}
	if _, err := tx.Exec(`
		INSERT INTO plugin_access_requests (
			id, tenant_id, requested_by, actor_service, plugin_key, kind, name, endpoint_url,
			justification, requested_capabilities_json, status, created_at_ms, revision, target_revision
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pending', $11, 1, $12)
	`, req.ID, req.TenantID, req.RequestedBy, req.ActorService, req.PluginKey, req.Kind, req.Name,
		req.EndpointURL, req.Justification, marshalJSON(req.RequestedCapabilities, "[]"), now, req.TargetRevision); err != nil {
		return PluginAccessRequest{}, err
	}
	// A03: NEVER write raw justification text into audit logs!
	auditSummary := fmt.Sprintf("request_id=%s kind=%s capabilities=%d", req.ID, req.Kind, len(req.RequestedCapabilities))
	if err := appendAuditTx(tx, tenantID, requestID, requestedBy, actorService, "request.submitted", req.PluginKey, "", "succeeded", auditSummary, now); err != nil {
		return PluginAccessRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return PluginAccessRequest{}, err
	}
	return req, nil
}

func (s *Store) ListRequestsPaged(tenantID, onlyForUser, statusFilter string, page, pageSize int) ([]PluginAccessRequest, int, error) {
	if err := s.ensureSeeded(tenantID); err != nil {
		return nil, 0, err
	}
	where := []string{"tenant_id = $1"}
	args := []any{tenantID}
	if onlyForUser != "" {
		where = append(where, fmt.Sprintf("requested_by = $%d", len(args)+1))
		args = append(args, onlyForUser)
	}
	if statusFilter != "" && statusFilter != "all" {
		where = append(where, fmt.Sprintf("status = $%d", len(args)+1))
		args = append(args, statusFilter)
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM plugin_access_requests WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	querySQL := `
		SELECT id, tenant_id, requested_by, actor_service, plugin_key, kind, name, endpoint_url,
		       justification, requested_capabilities_json, status, reviewed_by, review_note,
		       approved_tools_json, target_revision, created_at_ms, reviewed_at_ms, revision
		FROM plugin_access_requests WHERE ` + whereSQL + ` ORDER BY created_at_ms DESC`
	queryArgs := append([]any(nil), args...)
	if pageSize > 0 {
		if page < 1 {
			page = 1
		}
		querySQL += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(queryArgs)+1, len(queryArgs)+2)
		queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	}
	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]PluginAccessRequest, 0)
	for rows.Next() {
		var r PluginAccessRequest
		var reqCapsJSON, appToolsJSON string
		if err := rows.Scan(
			&r.ID, &r.TenantID, &r.RequestedBy, &r.ActorService, &r.PluginKey, &r.Kind, &r.Name, &r.EndpointURL,
			&r.Justification, &reqCapsJSON, &r.Status, &r.ReviewedBy, &r.ReviewNote, &appToolsJSON,
			&r.TargetRevision, &r.CreatedAt, &r.ReviewedAt, &r.Revision,
		); err != nil {
			return nil, 0, err
		}
		r.RequestedCapabilities = unmarshalStringSlice(reqCapsJSON)
		r.ApprovedTools = unmarshalStringSlice(appToolsJSON)
		out = append(out, r)
	}
	return out, total, rows.Err()
}

// ReviewRequest processes a pending request inside a single atomic transaction (P01 + P07 + A03):
//   - Optimistic concurrency: only transitions rows WHERE status = 'pending' (concurrent approvals fail with ErrConflict).
//   - Approval requires explicit non-empty allowed_tools (empty list or wildcard "*" rejected).
//   - Never copies req.Justification into catalog description (A03).
//   - Never overwrites an existing catalog entry or clears denied_tools; grants a user-scoped AuthRule for req.RequestedBy.
func (s *Store) ReviewRequest(
	tenantID, actor, actorService, requestID, reqID, decision, note string,
	allowedTools []string,
	expectedCatalogRevision int64,
) (PluginAccessRequest, error) {
	if decision != "approved" && decision != "rejected" {
		return PluginAccessRequest{}, errors.New("decision must be approved or rejected")
	}
	if err := RejectCredentials(note); err != nil {
		return PluginAccessRequest{}, err
	}
	cleanTools := make([]string, 0, len(allowedTools))
	for _, t := range allowedTools {
		trimmed := strings.TrimSpace(t)
		if trimmed == "" || trimmed == "*" {
			return PluginAccessRequest{}, errors.New("explicit non-wildcard allowed_tools are required")
		}
		cleanTools = append(cleanTools, trimmed)
	}
	if decision == "approved" && len(cleanTools) == 0 {
		return PluginAccessRequest{}, errors.New("approving a request requires at least one explicit allowed tool")
	}
	if decision == "rejected" && strings.TrimSpace(note) == "" {
		return PluginAccessRequest{}, errors.New("rejection requires a review_note reason")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return PluginAccessRequest{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return PluginAccessRequest{}, err
	}

	var req PluginAccessRequest
	var reqCapsJSON, appToolsJSON string
	err = tx.QueryRow(`
		SELECT id, tenant_id, requested_by, actor_service, plugin_key, kind, name, endpoint_url,
		       justification, requested_capabilities_json, status, reviewed_by, review_note,
		       approved_tools_json, target_revision, created_at_ms, reviewed_at_ms, revision
		FROM plugin_access_requests WHERE id = $1 AND tenant_id = $2
	`, reqID, tenantID).Scan(
		&req.ID, &req.TenantID, &req.RequestedBy, &req.ActorService, &req.PluginKey, &req.Kind, &req.Name, &req.EndpointURL,
		&req.Justification, &reqCapsJSON, &req.Status, &req.ReviewedBy, &req.ReviewNote, &appToolsJSON,
		&req.TargetRevision, &req.CreatedAt, &req.ReviewedAt, &req.Revision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PluginAccessRequest{}, ErrNotFound
	}
	if err != nil {
		return PluginAccessRequest{}, err
	}
	if req.Status == decision && req.ReviewedBy == actor {
		return req, nil
	}
	if req.Status != "pending" || (decision == "approved" && expectedCatalogRevision != req.TargetRevision) {
		return PluginAccessRequest{}, ErrConflict
	}
	if req.RequestedBy == actor && actor != "" {
		return PluginAccessRequest{}, errors.New("self-approval is not permitted")
	}

	now := time.Now().UTC().UnixMilli()
	res, err := tx.Exec(`
		UPDATE plugin_access_requests
		SET status = $1, reviewed_by = $2, review_note = $3, approved_tools_json = $4, reviewed_at_ms = $5, revision = revision + 1
		WHERE id = $6 AND tenant_id = $7 AND status = 'pending'
	`, decision, actor, note, marshalJSON(cleanTools, "[]"), now, reqID, tenantID)
	if err != nil {
		return PluginAccessRequest{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return PluginAccessRequest{}, ErrConflict
	}

	if decision == "approved" {
		// Check whether catalog entry already exists
		var existingRev int64
		var existingDeniedJSON string
		catErr := tx.QueryRow(`SELECT revision, denied_tools_json FROM plugin_catalog_entries WHERE tenant_id = $1 AND plugin_key = $2`, tenantID, req.PluginKey).
			Scan(&existingRev, &existingDeniedJSON)
		if errors.Is(catErr, sql.ErrNoRows) {
			// P01: If caller expected an existing catalog revision (>0) but the entry was deleted, MUST return ErrConflict (do NOT resurrect deleted entry!)
			if expectedCatalogRevision > 0 {
				return PluginAccessRequest{}, ErrConflict
			}
			// Create new catalog entry WITHOUT copying req.Justification into description (A03)
			if _, err := tx.Exec(`
				INSERT INTO plugin_catalog_entries (
					tenant_id, plugin_key, kind, source_type, name, description, icon_url, endpoint_url, oauth_app_key,
					status, risk_tier, active_version, package_sha256, allowed_tools_json, denied_tools_json,
					tool_digests_json, allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
				) VALUES ($1, $2, $3, $4, $5, '', '', $6, '', $7, $8, '1.0.0', '', $9, '[]', '{}', '[]', $10, $11, $12, 1)
			`, tenantID, req.PluginKey, req.Kind, SourceRequestApproved, req.Name, req.EndpointURL,
				StatusApproved, RiskMedium, marshalJSON(cleanTools, "[]"), actor, now, now); err != nil {
				return PluginAccessRequest{}, err
			}
		} else if catErr != nil {
			return PluginAccessRequest{}, catErr
		} else {
			// P01: Existing catalog entry MUST match exact expected_catalog_revision (0 is NOT allowed to bypass conflict check!)
			if expectedCatalogRevision != existingRev {
				return PluginAccessRequest{}, ErrConflict
			}
			// Reject if any requested approved tool is explicitly denied in the existing catalog
			deniedTools := unmarshalStringSlice(existingDeniedJSON)
			for _, tool := range cleanTools {
				if len(deniedTools) > 0 && ruleMatchesTool(deniedTools, tool) {
					return PluginAccessRequest{}, fmt.Errorf("tool %q is explicitly denied by enterprise catalog policy", tool)
				}
			}
		}

		// Grant scoped personal allow rule ONLY for req.RequestedBy (never expands to all employees!)
		ruleID := newID("rule")
		if _, err := tx.Exec(`
			INSERT INTO plugin_auth_rules (
				id, tenant_id, plugin_key, effect, scope_type, scope_id, include_sub_orgs,
				actions_json, allowed_tools_json, denied_tools_json, valid_from_ms, valid_until_ms,
				status, created_by, updated_at_ms, revision
			) VALUES ($1, $2, $3, 'allow', 'user', $4, 0, '["use","read"]', $5, '[]', 0, 0, 'active', $6, $7, 1)
		`, ruleID, tenantID, req.PluginKey, req.RequestedBy, marshalJSON(cleanTools, "[]"), actor, now); err != nil {
			return PluginAccessRequest{}, err
		}
		if _, err := tx.Exec(`
			INSERT INTO plugin_publish_events (id, tenant_id, plugin_key, version, event_type, actor_id, created_at_ms)
			VALUES ($1, $2, $3, '1.0.0', 'request.approved', $4, $5)
		`, newID("pub"), tenantID, req.PluginKey, actor, now); err != nil {
			return PluginAccessRequest{}, err
		}

	}

	req.Status = decision
	req.ReviewedBy = actor
	req.ReviewNote = note
	req.ApprovedTools = cleanTools
	req.ReviewedAt = now
	req.Revision++

	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "request."+decision, req.PluginKey, "", "succeeded", fmt.Sprintf("request_id=%s tools=%d", req.ID, len(cleanTools)), now); err != nil {
		return PluginAccessRequest{}, err
	}
	if err := tx.Commit(); err != nil {
		return PluginAccessRequest{}, err
	}
	return req, nil
}

// UpsertAuthRule creates or updates an A02 authorization rule inside a transaction.
func (s *Store) UpsertAuthRule(tenantID, actor, actorService, requestID string, rule AuthRule) (AuthRule, error) {
	rule.PluginKey = strings.TrimSpace(rule.PluginKey)
	if rule.PluginKey == "" {
		return AuthRule{}, errors.New("plugin_key is required")
	}
	if rule.Effect != EffectAllow && rule.Effect != EffectDeny {
		return AuthRule{}, errors.New("effect must be allow or deny")
	}
	switch rule.ScopeType {
	case ScopeAll, ScopeOrganization, ScopeRole, ScopeUser:
	default:
		return AuthRule{}, errors.New("invalid scope_type")
	}
	if rule.ScopeType != ScopeAll && strings.TrimSpace(rule.ScopeID) == "" {
		return AuthRule{}, errors.New("scope_id is required for non-all scope")
	}
	if len(rule.Actions) == 0 {
		rule.Actions = []string{ActionUse}
	}
	if rule.Status == "" {
		rule.Status = "active"
	}

	tx, err := s.db.Begin()
	if err != nil {
		return AuthRule{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	if strings.TrimSpace(rule.ID) == "" {
		rule.ID = newID("rule")
		rule.Revision = 1
	} else {
		var prevRev int64
		_ = tx.QueryRow(`SELECT revision FROM plugin_auth_rules WHERE id = $1 AND tenant_id = $2`, rule.ID, tenantID).Scan(&prevRev)
		rule.Revision = prevRev + 1
	}
	rule.TenantID = tenantID
	rule.CreatedBy = actor
	rule.UpdatedAt = now
	subOrgInt := 0
	if rule.IncludeSubOrgs {
		subOrgInt = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO plugin_auth_rules (
			id, tenant_id, plugin_key, effect, scope_type, scope_id, include_sub_orgs,
			actions_json, allowed_tools_json, denied_tools_json, valid_from_ms, valid_until_ms,
			status, created_by, updated_at_ms, revision
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT(id) DO UPDATE SET
			effect=excluded.effect, scope_type=excluded.scope_type, scope_id=excluded.scope_id,
			include_sub_orgs=excluded.include_sub_orgs, actions_json=excluded.actions_json,
			allowed_tools_json=excluded.allowed_tools_json, denied_tools_json=excluded.denied_tools_json,
			valid_from_ms=excluded.valid_from_ms, valid_until_ms=excluded.valid_until_ms,
			status=excluded.status, updated_at_ms=excluded.updated_at_ms, revision=excluded.revision
	`, rule.ID, rule.TenantID, rule.PluginKey, rule.Effect, rule.ScopeType, rule.ScopeID, subOrgInt,
		marshalJSON(rule.Actions, `["use"]`), marshalJSON(rule.AllowedTools, "[]"), marshalJSON(rule.DeniedTools, "[]"),
		rule.ValidFromMs, rule.ValidUntilMs, rule.Status, rule.CreatedBy, now, rule.Revision); err != nil {
		return AuthRule{}, err
	}
	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "auth_rule.upsert", rule.PluginKey, "", "succeeded", fmt.Sprintf("rule=%s effect=%s scope=%s:%s", rule.ID, rule.Effect, rule.ScopeType, rule.ScopeID), now); err != nil {
		return AuthRule{}, err
	}
	if err := tx.Commit(); err != nil {
		return AuthRule{}, err
	}
	return rule, nil
}

func (s *Store) DeleteAuthRule(tenantID, actor, actorService, requestID, ruleID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	var pluginKey string
	_ = tx.QueryRow(`SELECT plugin_key FROM plugin_auth_rules WHERE id = $1 AND tenant_id = $2`, ruleID, tenantID).Scan(&pluginKey)
	if _, err := tx.Exec(`DELETE FROM plugin_auth_rules WHERE id = $1 AND tenant_id = $2`, ruleID, tenantID); err != nil {
		return err
	}
	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "auth_rule.deleted", pluginKey, "", "succeeded", "rule="+ruleID, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListAuthRules(tenantID, pluginKey string) ([]AuthRule, error) {
	where := "tenant_id = $1"
	args := []any{tenantID}
	if strings.TrimSpace(pluginKey) != "" {
		where += fmt.Sprintf(" AND plugin_key = $%d", len(args)+1)
		args = append(args, strings.TrimSpace(pluginKey))
	}
	rows, err := s.db.Query(`
		SELECT id, tenant_id, plugin_key, effect, scope_type, scope_id, include_sub_orgs,
		       actions_json, allowed_tools_json, denied_tools_json, valid_from_ms, valid_until_ms,
		       status, created_by, updated_at_ms, revision
		FROM plugin_auth_rules WHERE `+where+` ORDER BY updated_at_ms DESC
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AuthRule, 0)
	for rows.Next() {
		var r AuthRule
		var subOrg int
		var actionsJSON, allowedJSON, deniedJSON string
		if err := rows.Scan(
			&r.ID, &r.TenantID, &r.PluginKey, &r.Effect, &r.ScopeType, &r.ScopeID, &subOrg,
			&actionsJSON, &allowedJSON, &deniedJSON, &r.ValidFromMs, &r.ValidUntilMs,
			&r.Status, &r.CreatedBy, &r.UpdatedAt, &r.Revision,
		); err != nil {
			return nil, err
		}
		r.IncludeSubOrgs = subOrg != 0
		r.Actions = unmarshalStringSlice(actionsJSON)
		r.AllowedTools = unmarshalStringSlice(allowedJSON)
		r.DeniedTools = unmarshalStringSlice(deniedJSON)
		out = append(out, r)
	}
	return out, rows.Err()
}

// EvaluateSubjectAccess evaluates runtime or preview access using the shared A02 evaluator.
func (s *Store) EvaluateSubjectAccess(tenantID, pluginKey, action, toolName string, subject SubjectContext) AccessDecision {
	policy := s.GetPolicy(tenantID)
	entry, _ := s.GetCatalogEntry(tenantID, pluginKey)
	rules, _ := s.ListAuthRules(tenantID, pluginKey)
	return EvaluateAccess(policy, entry, rules, subject, action, toolName, time.Now().UTC().UnixMilli())
}

// ListApprovedCatalogForSubject returns only approved catalog entries the given subject is authorized to use.
func (s *Store) ListApprovedCatalogForSubject(tenantID string, subject SubjectContext) []CatalogEntry {
	policy := s.GetPolicy(tenantID)
	allApproved := s.ListCatalog(tenantID, true)
	allRules, _ := s.ListAuthRules(tenantID, "")
	nowMs := time.Now().UTC().UnixMilli()
	out := make([]CatalogEntry, 0, len(allApproved))
	for i := range allApproved {
		entry := allApproved[i]
		dec := EvaluateAccess(policy, &entry, allRules, subject, ActionUse, "", nowMs)
		if dec.Allowed {
			out = append(out, entry)
		}
	}
	return out
}

func (s *Store) EvaluateTool(tenantID, pluginKey, toolName string) ToolEvalResult {
	return s.EvaluateToolForSubject(tenantID, pluginKey, ActionUse, toolName, SubjectContext{TenantID: tenantID})
}

func (s *Store) EvaluateToolForSubject(tenantID, pluginKey, action, toolName string, subject SubjectContext) ToolEvalResult {
	dec := s.EvaluateSubjectAccess(tenantID, pluginKey, action, toolName, subject)
	endpoint := ""
	if entry, _ := s.GetCatalogEntry(tenantID, pluginKey); entry != nil {
		endpoint = entry.EndpointURL
	}
	return ToolEvalResult{
		Allowed:       dec.Allowed,
		Reason:        dec.Reason,
		PluginKey:     pluginKey,
		ToolName:      toolName,
		ActiveVersion: dec.ActiveVersion,
		EndpointURL:   endpoint,
	}
}

func (s *Store) ListAuditPaged(tenantID string, filter AuditFilter, page, pageSize int) ([]AuditEvent, int, error) {
	where := []string{"tenant_id = $1"}
	args := []any{tenantID}
	if filter.Actor != "" {
		where = append(where, fmt.Sprintf("actor_id = $%d", len(args)+1))
		args = append(args, filter.Actor)
	}
	if filter.TargetKey != "" {
		where = append(where, fmt.Sprintf("target_key = $%d", len(args)+1))
		args = append(args, filter.TargetKey)
	}
	if filter.RequestID != "" {
		where = append(where, fmt.Sprintf("request_id = $%d", len(args)+1))
		args = append(args, filter.RequestID)
	}
	if filter.Action != "" {
		where = append(where, fmt.Sprintf("action = $%d", len(args)+1))
		args = append(args, filter.Action)
	}
	if filter.SinceMs > 0 {
		where = append(where, fmt.Sprintf("created_at_ms >= $%d", len(args)+1))
		args = append(args, filter.SinceMs)
	}
	if filter.UntilMs > 0 {
		where = append(where, fmt.Sprintf("created_at_ms <= $%d", len(args)+1))
		args = append(args, filter.UntilMs)
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM plugin_audit_events WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	querySQL := `
		SELECT id, tenant_id, request_id, actor_id, actor_service, action, target_key, target_version, outcome, detail, created_at_ms
		FROM plugin_audit_events WHERE ` + whereSQL + ` ORDER BY created_at_ms DESC`
	queryArgs := append([]any(nil), args...)
	if pageSize > 0 {
		if page < 1 {
			page = 1
		}
		querySQL += fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(queryArgs)+1, len(queryArgs)+2)
		queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	}
	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]AuditEvent, 0)
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.ID, &e.TenantID, &e.RequestID, &e.Actor, &e.ActorService, &e.Action, &e.TargetKey, &e.TargetVersion, &e.Outcome, &e.Detail, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, total, rows.Err()
}

// SavePackageBlob writes a candidate package file independently and returns its verified SHA-256 digest (P07).
func (s *Store) SavePackageBlob(_ context.Context, tenantID string, data []byte) (string, string, error) {
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])
	if s.packageDir == "" {
		return "", digest, nil
	}
	dir := filepath.Join(s.packageDir, tenantID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	dst := filepath.Join(dir, digest+".zip")
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return "", "", err
	}
	return dst, digest, nil
}
