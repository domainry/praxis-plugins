package governance

import (
	"slices"
	"strings"
)

const (
	EffectAllow = "allow"
	EffectDeny  = "deny"

	ScopeAll          = "all"
	ScopeOrganization = "organization"
	ScopeRole         = "role"
	ScopeUser         = "user"

	ActionUse        = "use"
	ActionAutoInvoke = "auto_invoke"
	ActionRead       = "read"
	ActionWrite      = "write"
)

// AuthRule represents a shared authorization rule for a plugin, skill, MCP, or SaaS resource.
type AuthRule struct {
	ID             string   `json:"id"`
	TenantID       string   `json:"tenant_id"`
	PluginKey      string   `json:"plugin_key"`
	Effect         string   `json:"effect"`     // allow | deny
	ScopeType      string   `json:"scope_type"` // all | organization | role | user
	ScopeID        string   `json:"scope_id,omitempty"`
	IncludeSubOrgs bool     `json:"include_sub_orgs,omitempty"`
	Actions        []string `json:"actions"` // use | auto_invoke | read | write
	AllowedTools   []string `json:"allowed_tools,omitempty"`
	DeniedTools    []string `json:"denied_tools,omitempty"`
	ValidFromMs    int64    `json:"valid_from_ms,omitempty"`
	ValidUntilMs   int64    `json:"valid_until_ms,omitempty"`
	Status         string   `json:"status"` // active | disabled
	CreatedBy      string   `json:"created_by,omitempty"`
	UpdatedAt      int64    `json:"updated_at"`
	Revision       int64    `json:"revision"`
}

// SubjectContext carries verified membership facts from Identity for authorization evaluation.
type SubjectContext struct {
	TenantID       string   `json:"tenant_id"`
	UserID         string   `json:"user_id"`
	OrgIDs         []string `json:"org_ids,omitempty"`
	AncestorOrgIDs []string `json:"ancestor_org_ids,omitempty"`
	Roles          []string `json:"roles,omitempty"`
}

// AccessDecision is returned identically by both runtime enforcement and admin preview.
type AccessDecision struct {
	Allowed        bool       `json:"allowed"`
	Reason         string     `json:"reason"`
	PluginKey      string     `json:"plugin_key"`
	Action         string     `json:"action"`
	ToolName       string     `json:"tool_name,omitempty"`
	ActiveVersion  string     `json:"active_version,omitempty"`
	MatchedAllows  []AuthRule `json:"matched_allows,omitempty"`
	MatchedDenies  []AuthRule `json:"matched_denies,omitempty"`
	EffectiveTools []string   `json:"effective_tools,omitempty"`
}

func ruleAppliesToSubject(rule AuthRule, subject SubjectContext, nowMs int64) bool {
	if rule.Status != "active" {
		return false
	}
	if rule.ValidFromMs > 0 && nowMs < rule.ValidFromMs {
		return false
	}
	if rule.ValidUntilMs > 0 && nowMs > rule.ValidUntilMs {
		return false
	}
	switch rule.ScopeType {
	case ScopeAll:
		return true
	case ScopeUser:
		return subject.UserID != "" && rule.ScopeID == subject.UserID
	case ScopeRole:
		return rule.ScopeID != "" && slices.Contains(subject.Roles, rule.ScopeID)
	case ScopeOrganization:
		if rule.ScopeID == "" {
			return false
		}
		if slices.Contains(subject.OrgIDs, rule.ScopeID) {
			return true
		}
		if rule.IncludeSubOrgs && slices.Contains(subject.AncestorOrgIDs, rule.ScopeID) {
			return true
		}
		return false
	default:
		return false
	}
}

func ruleMatchesAction(rule AuthRule, action string) bool {
	if len(rule.Actions) == 0 {
		return true
	}
	return slices.Contains(rule.Actions, action) || slices.Contains(rule.Actions, "*")
}

func ruleMatchesTool(tools []string, toolName string) bool {
	if toolName == "" {
		return true
	}
	if len(tools) == 0 {
		return true
	}
	for _, t := range tools {
		t = strings.TrimSpace(t)
		if t == "*" || t == toolName {
			return true
		}
		if strings.HasSuffix(t, "*") && strings.HasPrefix(toolName, strings.TrimSuffix(t, "*")) {
			return true
		}
	}
	return false
}

// EvaluateAccess is the single source of truth shared by runtime enforcement AND admin permission preview.
// Semantics (A02):
//   - Entry must exist and be approved/published (disabled/revoked/pending -> denied).
//   - Merge all active, in-window allow rules for the subject & action.
//   - Explicit deny always takes precedence over allow for the same action/tool.
//   - Denying write does NOT revoke an allowed read; denying auto_invoke does NOT revoke manual use.
//   - For tool calls, both the plugin entry (and its denied/allowed tool list) AND the rule must allow the tool.
//   - Default deny when no allow rule matches (unless policy is non-strict and no rules exist for this plugin).
func EvaluateAccess(
	policy TenantPolicy,
	entry *CatalogEntry,
	rules []AuthRule,
	subject SubjectContext,
	action string,
	toolName string,
	nowMs int64,
) AccessDecision {
	action = strings.TrimSpace(action)
	if action == "" {
		action = ActionUse
	}
	toolName = strings.TrimSpace(toolName)
	pluginKey := ""
	if entry != nil {
		pluginKey = entry.PluginKey
	}

	if entry == nil {
		if policy.StrictAllowlist {
			return AccessDecision{Allowed: false, Reason: "plugin_not_in_enterprise_allowlist", PluginKey: pluginKey, Action: action, ToolName: toolName}
		}
		return AccessDecision{Allowed: true, Reason: "allow_non_strict_policy", PluginKey: pluginKey, Action: action, ToolName: toolName}
	}

	if entry.Status != StatusApproved {
		return AccessDecision{
			Allowed: false, Reason: "plugin_status_" + string(entry.Status),
			PluginKey: entry.PluginKey, Action: action, ToolName: toolName, ActiveVersion: entry.ActiveVersion,
		}
	}

	// Catalog-level explicit tool denial always blocks
	if toolName != "" && len(entry.DeniedTools) > 0 && ruleMatchesTool(entry.DeniedTools, toolName) {
		return AccessDecision{
			Allowed: false, Reason: "tool_explicitly_denied_in_catalog",
			PluginKey: entry.PluginKey, Action: action, ToolName: toolName, ActiveVersion: entry.ActiveVersion,
		}
	}
	// Catalog-level tool allowlist check
	if toolName != "" && len(entry.AllowedTools) > 0 && !ruleMatchesTool(entry.AllowedTools, toolName) {
		return AccessDecision{
			Allowed: false, Reason: "tool_not_in_catalog_allowlist",
			PluginKey: entry.PluginKey, Action: action, ToolName: toolName, ActiveVersion: entry.ActiveVersion,
		}
	}

	var matchedAllows []AuthRule
	var matchedDenies []AuthRule

	for _, rule := range rules {
		if rule.PluginKey != entry.PluginKey {
			continue
		}
		if !ruleAppliesToSubject(rule, subject, nowMs) {
			continue
		}
		if !ruleMatchesAction(rule, action) {
			continue
		}
		if rule.Effect == EffectDeny {
			// Deny applies if no specific tool list (denies whole action) OR tool matches denied_tools
			if toolName == "" || len(rule.DeniedTools) == 0 || ruleMatchesTool(rule.DeniedTools, toolName) {
				matchedDenies = append(matchedDenies, rule)
			}
			continue
		}
		if rule.Effect == EffectAllow {
			if toolName != "" && len(rule.DeniedTools) > 0 && ruleMatchesTool(rule.DeniedTools, toolName) {
				matchedDenies = append(matchedDenies, rule)
				continue
			}
			if toolName == "" || len(rule.AllowedTools) == 0 || ruleMatchesTool(rule.AllowedTools, toolName) {
				matchedAllows = append(matchedAllows, rule)
			}
		}
	}

	// Explicit deny ALWAYS wins
	if len(matchedDenies) > 0 {
		return AccessDecision{
			Allowed: false, Reason: "explicit_deny_rule_matched",
			PluginKey: entry.PluginKey, Action: action, ToolName: toolName,
			ActiveVersion: entry.ActiveVersion, MatchedAllows: matchedAllows, MatchedDenies: matchedDenies,
		}
	}

	// If explicit allow rule matched -> ALLOW
	if len(matchedAllows) > 0 {
		return AccessDecision{
			Allowed: true, Reason: "allow_rule_matched",
			PluginKey: entry.PluginKey, Action: action, ToolName: toolName,
			ActiveVersion: entry.ActiveVersion, MatchedAllows: matchedAllows,
			EffectiveTools: entry.AllowedTools,
		}
	}

	// Backward compatibility: if no explicit AuthRules exist for this plugin at all, check legacy entry.AllowedRoles
	hasAnyRuleForPlugin := false
	for _, r := range rules {
		if r.PluginKey == entry.PluginKey && r.Status == "active" {
			hasAnyRuleForPlugin = true
			break
		}
	}
	if !hasAnyRuleForPlugin {
		if len(entry.AllowedRoles) == 0 {
			return AccessDecision{
				Allowed: true, Reason: "approved_enterprise_default",
				PluginKey: entry.PluginKey, Action: action, ToolName: toolName,
				ActiveVersion: entry.ActiveVersion, EffectiveTools: entry.AllowedTools,
			}
		}
		for _, role := range subject.Roles {
			if slices.Contains(entry.AllowedRoles, role) {
				return AccessDecision{
					Allowed: true, Reason: "approved_legacy_role_matched",
					PluginKey: entry.PluginKey, Action: action, ToolName: toolName,
					ActiveVersion: entry.ActiveVersion, EffectiveTools: entry.AllowedTools,
				}
			}
		}
	}

	return AccessDecision{
		Allowed: false, Reason: "default_deny_no_matching_allow_rule",
		PluginKey: entry.PluginKey, Action: action, ToolName: toolName,
		ActiveVersion: entry.ActiveVersion,
	}
}
