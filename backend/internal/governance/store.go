package governance

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	KindSaaS  = "saas"
	KindMCP   = "mcp"
	KindSkill = "skill"

	StatusApproved      = "approved"
	StatusPendingReview = "pending_review"
	StatusBlocked       = "blocked"

	RiskLow    = "low"
	RiskMedium = "medium"
	RiskHigh   = "high"
)

type CatalogEntry struct {
	TenantID      string   `json:"tenant_id"`
	PluginKey     string   `json:"plugin_key"`
	Kind          string   `json:"kind"` // saas | mcp | skill
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	IconURL       string   `json:"icon_url,omitempty"`
	EndpointURL   string   `json:"endpoint_url,omitempty"`
	OAuthAppKey   string   `json:"oauth_app_key,omitempty"`
	Status        string   `json:"status"` // approved | pending_review | blocked
	RiskTier      string   `json:"risk_tier"` // low | medium | high
	AllowedTools  []string `json:"allowed_tools,omitempty"` // empty = all non-denied tools (when policy permits)
	DeniedTools   []string `json:"denied_tools,omitempty"`
	AllowedRoles  []string `json:"allowed_roles,omitempty"`
	ApprovedBy    string   `json:"approved_by,omitempty"`
	ApprovedAt    int64    `json:"approved_at,omitempty"`
	UpdatedAt     int64    `json:"updated_at"`
	Revision      int64    `json:"revision"`
}

type TenantPolicy struct {
	TenantID             string `json:"tenant_id"`
	StrictAllowlist      bool   `json:"strict_allowlist"`
	AllowMemberCustomMCP bool   `json:"allow_member_custom_mcp"`
	RequireOAuthForSaaS  bool   `json:"require_oauth_for_saas"`
	DefaultToolMode      string `json:"default_tool_mode"` // approved_list | read_only | allow_all
	UpdatedBy            string `json:"updated_by,omitempty"`
	UpdatedAt            int64  `json:"updated_at"`
}

type PluginAccessRequest struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	RequestedBy   string `json:"requested_by"`
	PluginKey     string `json:"plugin_key"`
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	EndpointURL   string `json:"endpoint_url,omitempty"`
	Justification string `json:"justification"`
	Status        string `json:"status"` // pending | approved | rejected
	ReviewedBy    string `json:"reviewed_by,omitempty"`
	ReviewNote    string `json:"review_note,omitempty"`
	CreatedAt     int64  `json:"created_at"`
	ReviewedAt    int64  `json:"reviewed_at,omitempty"`
}

type AuditEvent struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	TargetKey string `json:"target_key"`
	Detail    string `json:"detail"`
	CreatedAt int64  `json:"created_at"`
}

type ToolEvalResult struct {
	Allowed   bool   `json:"allowed"`
	Reason    string `json:"reason"`
	PluginKey string `json:"plugin_key"`
	ToolName  string `json:"tool_name"`
}

type persistedState struct {
	Catalog  map[string]map[string]CatalogEntry `json:"catalog"`
	Policies map[string]TenantPolicy            `json:"policies"`
	Requests map[string][]PluginAccessRequest   `json:"requests"`
	Audits   map[string][]AuditEvent            `json:"audits"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	state    persistedState
}

func NewStore(filePath string) (*Store, error) {
	s := &Store{
		filePath: filePath,
		state: persistedState{
			Catalog:  map[string]map[string]CatalogEntry{},
			Policies: map[string]TenantPolicy{},
			Requests: map[string][]PluginAccessRequest{},
			Audits:   map[string][]AuditEvent{},
		},
	}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, &s.state)
			if s.state.Catalog == nil {
				s.state.Catalog = map[string]map[string]CatalogEntry{}
			}
			if s.state.Policies == nil {
				s.state.Policies = map[string]TenantPolicy{}
			}
			if s.state.Requests == nil {
				s.state.Requests = map[string][]PluginAccessRequest{}
			}
			if s.state.Audits == nil {
				s.state.Audits = map[string][]AuditEvent{}
			}
		}
	}
	return s, nil
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func (s *Store) persistLocked() error {
	if s.filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

func (s *Store) ensureTenantSeededLocked(tenantID string) {
	if _, ok := s.state.Policies[tenantID]; !ok {
		now := time.Now().UTC().UnixMilli()
		s.state.Policies[tenantID] = TenantPolicy{
			TenantID:             tenantID,
			StrictAllowlist:      true,
			AllowMemberCustomMCP: false,
			RequireOAuthForSaaS:  true,
			DefaultToolMode:      "approved_list",
			UpdatedBy:            "system",
			UpdatedAt:            now,
		}
	}
	if _, ok := s.state.Catalog[tenantID]; !ok {
		now := time.Now().UTC().UnixMilli()
		seed := []CatalogEntry{
			{TenantID: tenantID, PluginKey: "gmail", Kind: KindSaaS, Name: "Gmail", Description: "Enterprise mail read & thread search", OAuthAppKey: "google", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"list_messages", "read_message", "search_threads"}, DeniedTools: []string{"delete_message", "send_external_bulk"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "google_calendar", Kind: KindSaaS, Name: "Google Calendar", Description: "Meeting invites and schedule sync", OAuthAppKey: "google", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"list_events", "get_event"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "feishu", Kind: KindSaaS, Name: "Feishu / Lark", Description: "Enterprise messaging and approvals", OAuthAppKey: "feishu", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"list_messages", "read_doc", "list_approvals"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "slack", Kind: KindSaaS, Name: "Slack", Description: "Channel decisions and mentions", OAuthAppKey: "slack", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"list_channels", "read_messages", "search_messages"}, DeniedTools: []string{"post_public_channel"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "notion", Kind: KindSaaS, Name: "Notion", Description: "Approved workspace knowledge base", OAuthAppKey: "notion", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"search_pages", "read_page", "create_meeting_note"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "linear", Kind: KindSaaS, Name: "Linear", Description: "Engineering issue tracking", OAuthAppKey: "linear", Status: StatusApproved, RiskTier: RiskLow, AllowedTools: []string{"list_issues", "get_issue", "create_issue"}, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "praxis.skill.meeting_brief", Kind: KindSkill, Name: "会前 30 秒简报技能", Description: "官方认证：聚合人物档案、原声记忆与承诺台账", Status: StatusApproved, RiskTier: RiskLow, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
			{TenantID: tenantID, PluginKey: "praxis.skill.todo_planner", Kind: KindSkill, Name: "个人推进规划技能", Description: "官方认证：识别阻塞、逾期与优先推进事项", Status: StatusApproved, RiskTier: RiskLow, ApprovedBy: "enterprise_default", ApprovedAt: now, UpdatedAt: now, Revision: 1},
		}
		m := map[string]CatalogEntry{}
		for _, item := range seed {
			m[item.PluginKey] = item
		}
		s.state.Catalog[tenantID] = m
	}
}

func (s *Store) appendAuditLocked(tenantID, actor, action, targetKey, detail string) {
	ev := AuditEvent{
		ID:        newID("aud"),
		TenantID:  tenantID,
		Actor:     actor,
		Action:    action,
		TargetKey: targetKey,
		Detail:    detail,
		CreatedAt: time.Now().UTC().UnixMilli(),
	}
	list := append([]AuditEvent{ev}, s.state.Audits[tenantID]...)
	if len(list) > 500 {
		list = list[:500]
	}
	s.state.Audits[tenantID] = list
}

func (s *Store) GetPolicy(tenantID string) TenantPolicy {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	return s.state.Policies[tenantID]
}

func (s *Store) UpdatePolicy(tenantID, actor string, next TenantPolicy) (TenantPolicy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	if next.DefaultToolMode != "approved_list" && next.DefaultToolMode != "read_only" && next.DefaultToolMode != "allow_all" {
		next.DefaultToolMode = "approved_list"
	}
	next.TenantID = tenantID
	next.UpdatedBy = actor
	next.UpdatedAt = time.Now().UTC().UnixMilli()
	s.state.Policies[tenantID] = next
	s.appendAuditLocked(tenantID, actor, "policy.updated", "tenant_policy",
		fmt.Sprintf("strict_allowlist=%v allow_member_custom_mcp=%v mode=%s", next.StrictAllowlist, next.AllowMemberCustomMCP, next.DefaultToolMode))
	return next, s.persistLocked()
}

func (s *Store) ListCatalog(tenantID string, onlyApproved bool) []CatalogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	out := make([]CatalogEntry, 0, len(s.state.Catalog[tenantID]))
	for _, entry := range s.state.Catalog[tenantID] {
		if onlyApproved && entry.Status != StatusApproved {
			continue
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].PluginKey < out[j].PluginKey
	})
	return out
}

func (s *Store) UpsertCatalogEntry(tenantID, actor string, entry CatalogEntry) (CatalogEntry, error) {
	key := strings.TrimSpace(entry.PluginKey)
	if key == "" {
		return CatalogEntry{}, errors.New("plugin_key is required")
	}
	if entry.Kind != KindSaaS && entry.Kind != KindMCP && entry.Kind != KindSkill {
		entry.Kind = KindSaaS
	}
	if entry.Status != StatusApproved && entry.Status != StatusPendingReview && entry.Status != StatusBlocked {
		entry.Status = StatusPendingReview
	}
	if entry.RiskTier != RiskLow && entry.RiskTier != RiskMedium && entry.RiskTier != RiskHigh {
		entry.RiskTier = RiskMedium
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	prev, exists := s.state.Catalog[tenantID][key]
	now := time.Now().UTC().UnixMilli()
	entry.TenantID = tenantID
	entry.PluginKey = key
	if entry.Name == "" {
		entry.Name = key
	}
	entry.UpdatedAt = now
	if exists {
		entry.Revision = prev.Revision + 1
	} else {
		entry.Revision = 1
	}
	if entry.Status == StatusApproved {
		entry.ApprovedBy = actor
		entry.ApprovedAt = now
	}
	s.state.Catalog[tenantID][key] = entry
	s.appendAuditLocked(tenantID, actor, "catalog.upserted", key,
		fmt.Sprintf("kind=%s status=%s allowed_tools=%d denied_tools=%d", entry.Kind, entry.Status, len(entry.AllowedTools), len(entry.DeniedTools)))
	return entry, s.persistLocked()
}

func (s *Store) DeleteCatalogEntry(tenantID, actor, pluginKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	delete(s.state.Catalog[tenantID], pluginKey)
	s.appendAuditLocked(tenantID, actor, "catalog.deleted", pluginKey, "removed from enterprise catalog")
	return s.persistLocked()
}

func (s *Store) CreateRequest(tenantID, requestedBy string, req PluginAccessRequest) (PluginAccessRequest, error) {
	if strings.TrimSpace(req.PluginKey) == "" && strings.TrimSpace(req.Name) == "" {
		return PluginAccessRequest{}, errors.New("plugin_key or name is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	now := time.Now().UTC().UnixMilli()
	req.ID = newID("req")
	req.TenantID = tenantID
	req.RequestedBy = requestedBy
	if req.PluginKey == "" {
		req.PluginKey = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Name), " ", "_"))
	}
	if req.Kind == "" {
		req.Kind = KindMCP
	}
	req.Status = "pending"
	req.CreatedAt = now
	s.state.Requests[tenantID] = append([]PluginAccessRequest{req}, s.state.Requests[tenantID]...)
	s.appendAuditLocked(tenantID, requestedBy, "request.submitted", req.PluginKey, req.Justification)
	return req, s.persistLocked()
}

func (s *Store) ListRequests(tenantID string) []PluginAccessRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	out := append([]PluginAccessRequest(nil), s.state.Requests[tenantID]...)
	return out
}

func (s *Store) ReviewRequest(tenantID, actor, reqID, decision, note string, allowedTools []string) (PluginAccessRequest, error) {
	if decision != "approved" && decision != "rejected" {
		return PluginAccessRequest{}, errors.New("decision must be approved or rejected")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	list := s.state.Requests[tenantID]
	for i := range list {
		if list[i].ID == reqID {
			now := time.Now().UTC().UnixMilli()
			list[i].Status = decision
			list[i].ReviewedBy = actor
			list[i].ReviewNote = note
			list[i].ReviewedAt = now
			s.state.Requests[tenantID] = list
			if decision == "approved" {
				s.state.Catalog[tenantID][list[i].PluginKey] = CatalogEntry{
					TenantID:     tenantID,
					PluginKey:    list[i].PluginKey,
					Kind:         list[i].Kind,
					Name:         list[i].Name,
					EndpointURL:  list[i].EndpointURL,
					Description:  list[i].Justification,
					Status:       StatusApproved,
					RiskTier:     RiskMedium,
					AllowedTools: allowedTools,
					ApprovedBy:   actor,
					ApprovedAt:   now,
					UpdatedAt:    now,
					Revision:     1,
				}
			}
			s.appendAuditLocked(tenantID, actor, "request."+decision, list[i].PluginKey, note)
			return list[i], s.persistLocked()
		}
	}
	return PluginAccessRequest{}, errors.New("request not found")
}

func (s *Store) ListAudit(tenantID string) []AuditEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	return append([]AuditEvent(nil), s.state.Audits[tenantID]...)
}

func (s *Store) EvaluateTool(tenantID, pluginKey, toolName string) ToolEvalResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureTenantSeededLocked(tenantID)
	policy := s.state.Policies[tenantID]
	entry, exists := s.state.Catalog[tenantID][strings.TrimSpace(pluginKey)]
	if !exists {
		if policy.StrictAllowlist {
			return ToolEvalResult{Allowed: false, Reason: "plugin_not_in_enterprise_allowlist", PluginKey: pluginKey, ToolName: toolName}
		}
		return ToolEvalResult{Allowed: true, Reason: "allowlist_not_enforced", PluginKey: pluginKey, ToolName: toolName}
	}
	if entry.Status != StatusApproved {
		return ToolEvalResult{Allowed: false, Reason: "plugin_status_" + entry.Status, PluginKey: pluginKey, ToolName: toolName}
	}
	normTool := strings.ToLower(strings.TrimSpace(toolName))
	for _, denied := range entry.DeniedTools {
		if strings.ToLower(strings.TrimSpace(denied)) == normTool {
			return ToolEvalResult{Allowed: false, Reason: "tool_explicitly_denied", PluginKey: pluginKey, ToolName: toolName}
		}
	}
	if len(entry.AllowedTools) > 0 {
		for _, allowed := range entry.AllowedTools {
			if strings.ToLower(strings.TrimSpace(allowed)) == normTool || allowed == "*" {
				return ToolEvalResult{Allowed: true, Reason: "tool_in_approved_allowlist", PluginKey: pluginKey, ToolName: toolName}
			}
		}
		return ToolEvalResult{Allowed: false, Reason: "tool_not_in_approved_allowlist", PluginKey: pluginKey, ToolName: toolName}
	}
	if policy.DefaultToolMode == "read_only" {
		if strings.HasPrefix(normTool, "delete") || strings.HasPrefix(normTool, "send") || strings.HasPrefix(normTool, "post") || strings.HasPrefix(normTool, "write") || strings.HasPrefix(normTool, "update") {
			return ToolEvalResult{Allowed: false, Reason: "write_tool_blocked_by_read_only_policy", PluginKey: pluginKey, ToolName: toolName}
		}
	}
	return ToolEvalResult{Allowed: true, Reason: "approved", PluginKey: pluginKey, ToolName: toolName}
}
