package governance

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	CapAuditExport = "plugins.audit.export"

	WorkflowBusinessPluginPublish = "plugin_publish"
	WorkflowBusinessQuotaRequest  = "quota_request"
)

type WorkflowNode struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"` // static_scan | ai_analysis | admin_approval | publish
	Label     string   `json:"label"`
	Required  bool     `json:"required"`
	Roles     []string `json:"roles,omitempty"`
	Approvers []string `json:"approvers,omitempty"`
}

type WorkflowDefinition struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenant_id"`
	BusinessType    string         `json:"business_type"` // plugin_publish | quota_request
	Version         int64          `json:"version"`
	Status          string         `json:"status"` // draft | published | archived
	Nodes           []WorkflowNode `json:"nodes"`
	ApproverRoles   []string       `json:"approver_roles"`
	ApproverUserIDs []string       `json:"approver_user_ids,omitempty"`
	ForbidSelf      bool           `json:"forbid_self"`
	CreatedBy       string         `json:"created_by"`
	PublishedAt     int64          `json:"published_at,omitempty"`
	UpdatedAt       int64          `json:"updated_at"`
}

type WorkflowInstance struct {
	ID                string `json:"id"`
	TenantID          string `json:"tenant_id"`
	BusinessType      string `json:"business_type"`
	DefinitionID      string `json:"definition_id"`
	DefinitionVersion int64  `json:"definition_version"`
	ResourceKey       string `json:"resource_key"`
	ResourceVersionID string `json:"resource_version_id"`
	CurrentNode       string `json:"current_node"`
	Status            string `json:"status"` // running | waiting_approval | approved | rejected | failed
	SubmittedBy       string `json:"submitted_by"`
	HandledBy         string `json:"handled_by,omitempty"`
	Decision          string `json:"decision,omitempty"`
	DecisionNote      string `json:"decision_note,omitempty"`
	RetryCount        int    `json:"retry_count"`
	CreatedAt         int64  `json:"created_at"`
	UpdatedAt         int64  `json:"updated_at"`
}

type WorkflowNotification struct {
	ID           string `json:"id"`
	TenantID     string `json:"tenant_id"`
	InstanceID   string `json:"instance_id"`
	EventType    string `json:"event_type"`
	Recipient    string `json:"recipient"`
	Status       string `json:"status"` // sent | failed
	Attempts     int    `json:"attempts"`
	LastError    string `json:"last_error,omitempty"`
	LastSentAtMs int64  `json:"last_sent_at_ms"`
}

type EmployeePackageItem struct {
	PluginKey     string   `json:"plugin_key"`
	Kind          string   `json:"kind"`
	SourceType    string   `json:"source_type"`
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	UpdatePolicy  string   `json:"update_policy"`
	PackageSHA256 string   `json:"package_sha256,omitempty"`
	Signature     string   `json:"signature"`
	AllowedTools  []string `json:"allowed_tools,omitempty"`
}

func (s *Store) initPhase2Schema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS plugin_versions (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			plugin_key TEXT NOT NULL,
			version TEXT NOT NULL,
			kind TEXT NOT NULL,
			source_type TEXT NOT NULL DEFAULT 'enterprise_upload',
			status TEXT NOT NULL DEFAULT 'pending_analysis',
			update_policy TEXT NOT NULL DEFAULT 'notify',
			package_path TEXT NOT NULL DEFAULT '',
			package_sha256 TEXT NOT NULL,
			manifest_json TEXT NOT NULL,
			static_report_json TEXT NOT NULL DEFAULT '',
			ai_report_json TEXT NOT NULL DEFAULT '',
			uploaded_by TEXT NOT NULL,
			reviewed_by TEXT NOT NULL DEFAULT '',
			review_note TEXT NOT NULL DEFAULT '',
			workflow_instance_id TEXT NOT NULL DEFAULT '',
			created_at_ms INTEGER NOT NULL,
			updated_at_ms INTEGER NOT NULL,
			revision INTEGER NOT NULL DEFAULT 1,
			base_catalog_revision INTEGER NOT NULL DEFAULT 0,
			UNIQUE(tenant_id, plugin_key, version)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_plugin_versions_lookup ON plugin_versions(tenant_id, plugin_key, status)`,
		`CREATE TABLE IF NOT EXISTS workflow_definitions (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			business_type TEXT NOT NULL,
			version INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			nodes_json TEXT NOT NULL,
			approver_roles_json TEXT NOT NULL DEFAULT '[]',
			approver_users_json TEXT NOT NULL DEFAULT '[]',
			forbid_self INTEGER NOT NULL DEFAULT 1,
			created_by TEXT NOT NULL,
			published_at_ms INTEGER NOT NULL DEFAULT 0,
			updated_at_ms INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_workflow_defs_active ON workflow_definitions(tenant_id, business_type, status, version DESC)`,
		`CREATE TABLE IF NOT EXISTS workflow_instances (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			business_type TEXT NOT NULL,
			definition_id TEXT NOT NULL,
			definition_version INTEGER NOT NULL,
			resource_key TEXT NOT NULL,
			resource_version_id TEXT NOT NULL,
			current_node TEXT NOT NULL,
			status TEXT NOT NULL,
			submitted_by TEXT NOT NULL,
			handled_by TEXT NOT NULL DEFAULT '',
			decision TEXT NOT NULL DEFAULT '',
			decision_note TEXT NOT NULL DEFAULT '',
			retry_count INTEGER NOT NULL DEFAULT 0,
			created_at_ms INTEGER NOT NULL,
			updated_at_ms INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS workflow_notifications (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			instance_id TEXT NOT NULL,
			event_type TEXT NOT NULL,
			recipient TEXT NOT NULL,
			status TEXT NOT NULL,
			attempts INTEGER NOT NULL DEFAULT 1,
			last_error TEXT NOT NULL DEFAULT '',
			last_sent_at_ms INTEGER NOT NULL,
			UNIQUE(tenant_id, instance_id, event_type, recipient)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("init phase2 schema: %w", err)
		}
	}
	_, _ = s.db.Exec(`ALTER TABLE plugin_versions ADD COLUMN base_catalog_revision INTEGER NOT NULL DEFAULT 0`)
	return nil
}

// --- F01: Versioned Workflow Definitions ---

func (s *Store) ensureDefaultWorkflowTx(tx *sql.Tx, tenantID, businessType string) (WorkflowDefinition, error) {
	var def WorkflowDefinition
	var nodesJSON, rolesJSON, usersJSON string
	var forbidSelf int
	err := tx.QueryRow(`
		SELECT id, tenant_id, business_type, version, status, nodes_json, approver_roles_json, approver_users_json, forbid_self, created_by, published_at_ms, updated_at_ms
		FROM workflow_definitions
		WHERE tenant_id = ? AND business_type = ? AND status = 'published'
		ORDER BY version DESC LIMIT 1
	`, tenantID, businessType).Scan(
		&def.ID, &def.TenantID, &def.BusinessType, &def.Version, &def.Status,
		&nodesJSON, &rolesJSON, &usersJSON, &forbidSelf, &def.CreatedBy, &def.PublishedAt, &def.UpdatedAt,
	)
	if err == nil {
		_ = json.Unmarshal([]byte(nodesJSON), &def.Nodes)
		def.ApproverRoles = unmarshalStringSlice(rolesJSON)
		def.ApproverUserIDs = unmarshalStringSlice(usersJSON)
		def.ForbidSelf = forbidSelf != 0
		return def, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return WorkflowDefinition{}, err
	}
	now := time.Now().UTC().UnixMilli()
	def = WorkflowDefinition{
		ID:           newID("wfdef"),
		TenantID:     tenantID,
		BusinessType: businessType,
		Version:      1,
		Status:       "published",
		Nodes: []WorkflowNode{
			{ID: "static_scan", Kind: "static_scan", Label: "静态安全检查", Required: true},
			{ID: "ai_analysis", Kind: "ai_analysis", Label: "受管模型安全分析", Required: true},
			{ID: "admin_approval", Kind: "admin_approval", Label: "管理员人工审批", Required: true, Roles: []string{"praxis_tenant_administrator", "security_admin"}},
			{ID: "publish", Kind: "publish", Label: "发布生效", Required: true},
		},
		ApproverRoles: []string{"praxis_tenant_administrator", "security_admin"},
		ForbidSelf:    true,
		CreatedBy:     "system",
		PublishedAt:   now,
		UpdatedAt:     now,
	}
	_, err = tx.Exec(`
		INSERT INTO workflow_definitions (id, tenant_id, business_type, version, status, nodes_json, approver_roles_json, approver_users_json, forbid_self, created_by, published_at_ms, updated_at_ms)
		VALUES (?, ?, ?, 1, 'published', ?, ?, '[]', 1, 'system', ?, ?)
	`, def.ID, tenantID, businessType, marshalJSON(def.Nodes, "[]"), marshalJSON(def.ApproverRoles, "[]"), now, now)
	return def, err
}

func (s *Store) SaveWorkflowDraft(tenantID, actor, requestID string, def WorkflowDefinition) (WorkflowDefinition, error) {
	if def.BusinessType == "" {
		return WorkflowDefinition{}, errors.New("business_type is required")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return WorkflowDefinition{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	var maxVer int64
	_ = tx.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM workflow_definitions WHERE tenant_id = ? AND business_type = ?`, tenantID, def.BusinessType).Scan(&maxVer)
	def.ID = newID("wfdef")
	def.TenantID = tenantID
	def.Version = maxVer + 1
	def.Status = "draft"
	def.CreatedBy = actor
	def.UpdatedAt = now
	forbidInt := 0
	if def.ForbidSelf {
		forbidInt = 1
	}
	if _, err := tx.Exec(`
		INSERT INTO workflow_definitions (id, tenant_id, business_type, version, status, nodes_json, approver_roles_json, approver_users_json, forbid_self, created_by, published_at_ms, updated_at_ms)
		VALUES (?, ?, ?, ?, 'draft', ?, ?, ?, ?, ?, 0, ?)
	`, def.ID, tenantID, def.BusinessType, def.Version, marshalJSON(def.Nodes, "[]"),
		marshalJSON(def.ApproverRoles, "[]"), marshalJSON(def.ApproverUserIDs, "[]"), forbidInt, actor, now); err != nil {
		return WorkflowDefinition{}, err
	}
	_ = appendAuditTx(tx, tenantID, requestID, actor, "", "workflow.draft_saved", def.BusinessType, fmt.Sprintf("v%d", def.Version), "succeeded", "id="+def.ID, now)
	if err := tx.Commit(); err != nil {
		return WorkflowDefinition{}, err
	}
	return def, nil
}

func (s *Store) PublishWorkflowDefinition(tenantID, actor, requestID, defID string) (WorkflowDefinition, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return WorkflowDefinition{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var def WorkflowDefinition
	var nodesJSON, rolesJSON, usersJSON string
	var forbidSelf int
	err = tx.QueryRow(`
		SELECT id, tenant_id, business_type, version, status, nodes_json, approver_roles_json, approver_users_json, forbid_self, created_by, published_at_ms, updated_at_ms
		FROM workflow_definitions WHERE id = ? AND tenant_id = ?
	`, defID, tenantID).Scan(
		&def.ID, &def.TenantID, &def.BusinessType, &def.Version, &def.Status,
		&nodesJSON, &rolesJSON, &usersJSON, &forbidSelf, &def.CreatedBy, &def.PublishedAt, &def.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return WorkflowDefinition{}, ErrNotFound
	}
	if err != nil {
		return WorkflowDefinition{}, err
	}
	_ = json.Unmarshal([]byte(nodesJSON), &def.Nodes)
	def.ApproverRoles = unmarshalStringSlice(rolesJSON)
	def.ApproverUserIDs = unmarshalStringSlice(usersJSON)
	def.ForbidSelf = forbidSelf != 0

	// F01: Validate approver config before allowing publish!
	if len(def.ApproverRoles) == 0 && len(def.ApproverUserIDs) == 0 {
		return WorkflowDefinition{}, errors.New("workflow definition must configure at least one approver role or user")
	}
	if len(def.Nodes) == 0 {
		return WorkflowDefinition{}, errors.New("workflow definition must contain at least one node")
	}

	now := time.Now().UTC().UnixMilli()
	_, _ = tx.Exec(`UPDATE workflow_definitions SET status = 'archived', updated_at_ms = ? WHERE tenant_id = ? AND business_type = ? AND status = 'published'`, now, tenantID, def.BusinessType)
	if _, err := tx.Exec(`UPDATE workflow_definitions SET status = 'published', published_at_ms = ?, updated_at_ms = ? WHERE id = ? AND tenant_id = ?`, now, now, defID, tenantID); err != nil {
		return WorkflowDefinition{}, err
	}
	def.Status = "published"
	def.PublishedAt = now
	def.UpdatedAt = now
	_ = appendAuditTx(tx, tenantID, requestID, actor, "", "workflow.published", def.BusinessType, fmt.Sprintf("v%d", def.Version), "succeeded", "id="+def.ID, now)
	if err := tx.Commit(); err != nil {
		return WorkflowDefinition{}, err
	}
	return def, nil
}

func (s *Store) GetActiveWorkflowDefinition(tenantID, businessType string) (WorkflowDefinition, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return WorkflowDefinition{}, err
	}
	defer func() { _ = tx.Rollback() }()
	def, err := s.ensureDefaultWorkflowTx(tx, tenantID, businessType)
	if err != nil {
		return WorkflowDefinition{}, err
	}
	_ = tx.Commit()
	return def, nil
}

// --- P02: Upload Candidate Package Version (Skill or Plugin Bundle) ---

func (s *Store) UploadPackageVersion(ctx context.Context, tenantID, actor, actorService, requestID, expectedKind string, rawZip []byte, updatePolicy string) (PluginVersion, error) {
	manifest, _, _, pkgSHA, err := ValidateAndExtractPackage(expectedKind, rawZip)
	if err != nil {
		return PluginVersion{}, err
	}
	if updatePolicy != "force" {
		updatePolicy = "notify"
	}
	pkgPath, savedSHA, err := s.SavePackageBlob(ctx, tenantID, rawZip)
	if err != nil {
		return PluginVersion{}, err
	}
	if savedSHA != pkgSHA {
		return PluginVersion{}, errors.New("package sha256 mismatch after isolated storage")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return PluginVersion{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return PluginVersion{}, err
	}
	wfDef, err := s.ensureDefaultWorkflowTx(tx, tenantID, WorkflowBusinessPluginPublish)
	if err != nil {
		return PluginVersion{}, err
	}
	now := time.Now().UTC().UnixMilli()
	verID := newID("ver")
	instID := newID("wfi")

	var baseCatRev int64
	_ = tx.QueryRow(`SELECT revision FROM plugin_catalog_entries WHERE tenant_id = ? AND plugin_key = ?`, tenantID, manifest.PluginKey).Scan(&baseCatRev)

	ver := PluginVersion{
		ID:                  verID,
		TenantID:            tenantID,
		PluginKey:           manifest.PluginKey,
		Version:             manifest.Version,
		Kind:                expectedKind,
		SourceType:          SourceEnterpriseUpload,
		Status:              VersionPendingAnalysis,
		UpdatePolicy:        updatePolicy,
		PackagePath:         pkgPath,
		PackageSHA256:       pkgSHA,
		Manifest:            manifest,
		UploadedBy:          actor,
		WorkflowInstID:      instID,
		CreatedAt:           now,
		UpdatedAt:           now,
		Revision:            1,
		BaseCatalogRevision: baseCatRev,
	}

	if _, err := tx.Exec(`
		INSERT INTO plugin_versions (
			id, tenant_id, plugin_key, version, kind, source_type, status, update_policy,
			package_path, package_sha256, manifest_json, uploaded_by, workflow_instance_id,
			created_at_ms, updated_at_ms, revision, base_catalog_revision
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)
	`, ver.ID, tenantID, ver.PluginKey, ver.Version, ver.Kind, ver.SourceType, ver.Status, ver.UpdatePolicy,
		ver.PackagePath, ver.PackageSHA256, marshalJSON(ver.Manifest, "{}"), ver.UploadedBy, ver.WorkflowInstID, now, now, baseCatRev); err != nil {
		return PluginVersion{}, fmt.Errorf("version already exists or insert failed: %w", err)
	}

	if _, err := tx.Exec(`
		INSERT INTO workflow_instances (
			id, tenant_id, business_type, definition_id, definition_version, resource_key, resource_version_id,
			current_node, status, submitted_by, created_at_ms, updated_at_ms
		) VALUES (?, ?, ?, ?, ?, ?, ?, 'static_scan', 'running', ?, ?, ?)
	`, instID, tenantID, WorkflowBusinessPluginPublish, wfDef.ID, wfDef.Version, ver.PluginKey, ver.ID, actor, now, now); err != nil {
		return PluginVersion{}, err
	}

	if err := appendAuditTx(tx, tenantID, requestID, actor, actorService, "package.uploaded", ver.PluginKey, ver.Version, "succeeded", "sha256="+pkgSHA[:16], now); err != nil {
		return PluginVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return PluginVersion{}, err
	}
	return ver, nil
}

// --- P03: Static Scan + Managed Model Security Analysis ---

func (s *Store) AnalyzePackageVersion(ctx context.Context, tenantID, actor, requestID, versionID string, rawZip []byte, analyzer SecurityAnalyzer) (PluginVersion, error) {
	if analyzer == nil {
		analyzer = NewGatewaySecurityAnalyzerFromEnv()
	}
	ver, err := s.GetPackageVersion(tenantID, versionID)
	if err != nil {
		return PluginVersion{}, err
	}
	if len(rawZip) == 0 && ver.PackagePath != "" {
		rawZip, err = os.ReadFile(ver.PackagePath)
		if err != nil {
			return PluginVersion{}, fmt.Errorf("read isolated package: %w", err)
		}
	}
	manifest, snippets, uncovered, pkgSHA, err := ValidateAndExtractPackage(ver.Kind, rawZip)
	if err != nil {
		return PluginVersion{}, err
	}
	if pkgSHA != ver.PackageSHA256 {
		return PluginVersion{}, errors.New("package digest mismatch during analysis")
	}

	staticReport := RunStaticScan(pkgSHA, snippets, uncovered)
	prevVersion := ""
	if cat, _ := s.GetCatalogEntry(tenantID, ver.PluginKey); cat != nil {
		prevVersion = cat.ActiveVersion
	}

	var aiReport AISecurityReport
	var aiErr error
	if staticReport.Passed {
		aiReport, aiErr = analyzer.Analyze(ctx, tenantID, manifest, staticReport, snippets, prevVersion)
		if aiErr != nil {
			aiReport = AISecurityReport{
				PackageSHA256: pkgSHA,
				TenantID:      tenantID,
				Complete:      false,
				Error:         aiErr.Error(),
				AnalyzedAt:    time.Now().UTC().UnixMilli(),
			}
		}
	} else {
		aiReport = AISecurityReport{
			PackageSHA256: pkgSHA,
			TenantID:      tenantID,
			RiskLevel:     "critical",
			Complete:      false,
			Error:         "blocked_by_static_scan",
			AnalyzedAt:    time.Now().UTC().UnixMilli(),
		}
	}

	nextStatus := VersionAnalyzed
	nextNode := "admin_approval"
	wfStatus := "waiting_approval"
	outcome := "succeeded"
	if !staticReport.Passed || aiErr != nil || !aiReport.Complete || aiReport.PackageSHA256 != pkgSHA {
		nextStatus = VersionAnalysisFailed
		nextNode = "ai_analysis"
		wfStatus = "failed"
		outcome = "failed"
	}

	tx, err := s.db.Begin()
	if err != nil {
		return PluginVersion{}, err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	if _, err := tx.Exec(`
		UPDATE plugin_versions
		SET status = ?, static_report_json = ?, ai_report_json = ?, updated_at_ms = ?, revision = revision + 1
		WHERE id = ? AND tenant_id = ?
	`, nextStatus, marshalJSON(staticReport, "{}"), marshalJSON(aiReport, "{}"), now, versionID, tenantID); err != nil {
		return PluginVersion{}, err
	}
	if ver.WorkflowInstID != "" {
		_, _ = tx.Exec(`UPDATE workflow_instances SET current_node = ?, status = ?, updated_at_ms = ? WHERE id = ? AND tenant_id = ?`,
			nextNode, wfStatus, now, ver.WorkflowInstID, tenantID)
	}
	_ = appendAuditTx(tx, tenantID, requestID, actor, "", "package.analyzed", ver.PluginKey, ver.Version, outcome, fmt.Sprintf("static_passed=%v ai_complete=%v risk=%s", staticReport.Passed, aiReport.Complete, aiReport.RiskLevel), now)
	if err := tx.Commit(); err != nil {
		return PluginVersion{}, err
	}
	ver.Status = nextStatus
	ver.StaticReport = &staticReport
	ver.AIReport = &aiReport
	ver.UpdatedAt = now
	ver.Revision++
	if aiErr != nil {
		return ver, aiErr
	}
	return ver, nil
}

// --- P04: Mandatory Admin Version Approval & Atomic Publish ---

func (s *Store) ReviewPackageVersion(tenantID, actor, actorService, requestID, versionID, decision, reviewNote string, actorRoles ...[]string) (PluginVersion, error) {
	if decision != "approved" && decision != "rejected" {
		return PluginVersion{}, errors.New("decision must be approved or rejected")
	}
	if err := RejectCredentials(reviewNote); err != nil {
		return PluginVersion{}, err
	}
	if decision == "rejected" && strings.TrimSpace(reviewNote) == "" {
		return PluginVersion{}, errors.New("rejection requires review_note")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return PluginVersion{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.ensureTenantSeededTx(tx, tenantID); err != nil {
		return PluginVersion{}, err
	}

	ver, err := scanPluginVersionTx(tx, tenantID, versionID)
	if err != nil {
		return PluginVersion{}, err
	}
	if ver.Status != VersionAnalyzed {
		return PluginVersion{}, ErrConflict
	}
	if ver.UploadedBy == actor && actor != "" {
		return PluginVersion{}, errors.New("uploader self-approval is forbidden")
	}
	// F01: Enforce designated approvers (BOTH users AND roles) from pinned workflow definition version; missing definition blocks approval!
	var callerRoles []string
	if len(actorRoles) > 0 {
		callerRoles = actorRoles[0]
	}
	hasAnyRole := func(allowedRoles []string) bool {
		for _, want := range allowedRoles {
			w := strings.TrimSpace(want)
			if w == "" {
				continue
			}
			for _, got := range callerRoles {
				if strings.TrimSpace(got) == w {
					return true
				}
			}
		}
		return false
	}
	if ver.WorkflowInstID != "" {
		var defID string
		var defVer int
		if err := tx.QueryRow(`SELECT definition_id, definition_version FROM workflow_instances WHERE id = ? AND tenant_id = ?`, ver.WorkflowInstID, tenantID).Scan(&defID, &defVer); err != nil || defID == "" {
			return PluginVersion{}, fmt.Errorf("%w: pinned workflow definition not found for instance %q", ErrForbidden, ver.WorkflowInstID)
		}
		var nodesJSON, approverUsersJSON, approverRolesJSON string
		if err := tx.QueryRow(`SELECT nodes_json, approver_users_json, approver_roles_json FROM workflow_definitions WHERE id = ? AND tenant_id = ? AND version = ?`, defID, tenantID, defVer).Scan(&nodesJSON, &approverUsersJSON, &approverRolesJSON); err != nil {
			return PluginVersion{}, fmt.Errorf("%w: workflow definition %q v%d not found", ErrForbidden, defID, defVer)
		}
		defApproverUsers := unmarshalStringSlice(approverUsersJSON)
		defApproverRoles := unmarshalStringSlice(approverRolesJSON)
		if len(defApproverUsers) > 0 || len(defApproverRoles) > 0 {
			userOK := false
			for _, a := range defApproverUsers {
				if strings.TrimSpace(a) == actor {
					userOK = true
					break
				}
			}
			roleOK := len(defApproverRoles) > 0 && hasAnyRole(defApproverRoles)
			if !userOK && !roleOK {
				return PluginVersion{}, fmt.Errorf("%w: actor %q does not satisfy workflow definition v%d approver_users/approver_roles", ErrForbidden, actor, defVer)
			}
		}
		var nodes []WorkflowNode
		if json.Unmarshal([]byte(nodesJSON), &nodes) == nil {
			for _, node := range nodes {
				if node.Kind == "admin_approval" && (len(node.Approvers) > 0 || len(node.Roles) > 0) {
					userOK := false
					for _, a := range node.Approvers {
						if strings.TrimSpace(a) == actor {
							userOK = true
							break
						}
					}
					roleOK := len(node.Roles) > 0 && hasAnyRole(node.Roles)
					if !userOK && !roleOK {
						return PluginVersion{}, fmt.Errorf("%w: actor %q is not designated in workflow definition v%d approval node", ErrForbidden, actor, defVer)
					}
				}
			}
		}
	}
	now := time.Now().UTC().UnixMilli()

	if decision == "rejected" {
		// P04: Enforce BOTH emergency-revoke block AND catalog revision concurrency (reject stale approvals / silent downgrades!)
	var existingCatalogStatus string
	var existingCatalogRev int64
	if catStatusErr := tx.QueryRow(`SELECT status, revision FROM plugin_catalog_entries WHERE tenant_id = ? AND plugin_key = ?`, tenantID, ver.PluginKey).Scan(&existingCatalogStatus, &existingCatalogRev); catStatusErr == nil {
		if existingCatalogStatus == StatusBlocked || existingCatalogStatus == "revoked" || existingCatalogStatus == "disabled" {
			return PluginVersion{}, fmt.Errorf("%w: plugin %q is %s and cannot be published until explicitly unblocked", ErrConflict, ver.PluginKey, existingCatalogStatus)
		}
		if existingCatalogRev != ver.BaseCatalogRevision {
			return PluginVersion{}, fmt.Errorf("%w: catalog revision changed from %d to %d since version %s was submitted (stale approval / downgrade rejected)", ErrConflict, ver.BaseCatalogRevision, existingCatalogRev, ver.Version)
		}
	} else if errors.Is(catStatusErr, sql.ErrNoRows) && ver.BaseCatalogRevision > 0 {
		return PluginVersion{}, fmt.Errorf("%w: catalog entry for %q was deleted since version was submitted", ErrConflict, ver.PluginKey)
	}

	res, err := tx.Exec(`
			UPDATE plugin_versions SET status = ?, reviewed_by = ?, review_note = ?, updated_at_ms = ?, revision = revision + 1
			WHERE id = ? AND tenant_id = ? AND status = ?
		`, VersionRejected, actor, reviewNote, now, versionID, tenantID, VersionAnalyzed)
		if err != nil {
			return PluginVersion{}, err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return PluginVersion{}, ErrConflict
		}
		if ver.WorkflowInstID != "" {
			_, _ = tx.Exec(`UPDATE workflow_instances SET status = 'rejected', handled_by = ?, decision = 'rejected', decision_note = ?, updated_at_ms = ? WHERE id = ?`,
				actor, reviewNote, now, ver.WorkflowInstID)
			_, _ = tx.Exec(`INSERT OR IGNORE INTO workflow_notifications (id, tenant_id, instance_id, event_type, recipient, status, attempts, last_sent_at_ms) VALUES (?, ?, ?, 'version.rejected', ?, 'pending', 0, 0)`,
				newID("ntf"), tenantID, ver.WorkflowInstID, ver.UploadedBy)
		}
		_ = appendAuditTx(tx, tenantID, requestID, actor, actorService, "package.rejected", ver.PluginKey, ver.Version, "succeeded", "version rejected", now)
		if err := tx.Commit(); err != nil {
			return PluginVersion{}, err
		}
		ver.Status = VersionRejected
		ver.ReviewedBy = actor
		ver.ReviewNote = reviewNote
		ver.UpdatedAt = now
		ver.Revision++
		return ver, nil
	}

	// Approval checks (P04): static scan passed, AI report complete with real request_id, purpose, evidence, tokens, and exact reviewed tool list!
	if ver.StaticReport == nil || !ver.StaticReport.Passed || ver.StaticReport.PackageSHA256 != ver.PackageSHA256 {
		return PluginVersion{}, errors.New("cannot publish: static security scan did not pass for this package digest")
	}
	if ver.AIReport == nil || !ver.AIReport.Complete || ver.AIReport.PackageSHA256 != ver.PackageSHA256 ||
		strings.TrimSpace(ver.AIReport.RequestID) == "" || strings.TrimSpace(ver.AIReport.Purpose) == "" ||
		len(ver.AIReport.EvidenceRefs) == 0 || ver.AIReport.InputTokens <= 0 || ver.AIReport.OutputTokens <= 0 {
		return PluginVersion{}, errors.New("cannot publish: AI security report is incomplete, missing evidence/purpose/tokens, or does not match package digest")
	}
	if len(ver.Manifest.Tools) != len(ver.AIReport.ReadWriteScope) {
		return PluginVersion{}, errors.New("cannot publish: manifest tools changed since AI security review")
	}
	for i := range ver.Manifest.Tools {
		if ver.Manifest.Tools[i] != ver.AIReport.ReadWriteScope[i] {
			return PluginVersion{}, errors.New("cannot publish: manifest tools do not match reviewed scope")
		}
	}

	// P04: Enforce BOTH emergency-revoke block AND catalog revision concurrency (reject stale approvals / silent downgrades!)
	var existingCatalogStatus string
	var existingCatalogRev int64
	if catStatusErr := tx.QueryRow(`SELECT status, revision FROM plugin_catalog_entries WHERE tenant_id = ? AND plugin_key = ?`, tenantID, ver.PluginKey).Scan(&existingCatalogStatus, &existingCatalogRev); catStatusErr == nil {
		if existingCatalogStatus == StatusBlocked || existingCatalogStatus == "revoked" || existingCatalogStatus == "disabled" {
			return PluginVersion{}, fmt.Errorf("%w: plugin %q is %s and cannot be published until explicitly unblocked", ErrConflict, ver.PluginKey, existingCatalogStatus)
		}
		if existingCatalogRev != ver.BaseCatalogRevision {
			return PluginVersion{}, fmt.Errorf("%w: catalog revision changed from %d to %d since version %s was submitted (stale approval / downgrade rejected)", ErrConflict, ver.BaseCatalogRevision, existingCatalogRev, ver.Version)
		}
	} else if errors.Is(catStatusErr, sql.ErrNoRows) && ver.BaseCatalogRevision > 0 {
		return PluginVersion{}, fmt.Errorf("%w: catalog entry for %q was deleted since version was submitted", ErrConflict, ver.PluginKey)
	}

	res, err := tx.Exec(`
		UPDATE plugin_versions SET status = ?, reviewed_by = ?, review_note = ?, updated_at_ms = ?, revision = revision + 1
		WHERE id = ? AND tenant_id = ? AND status = ?
	`, VersionPublished, actor, reviewNote, now, versionID, tenantID, VersionAnalyzed)
	if err != nil {
		return PluginVersion{}, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return PluginVersion{}, ErrConflict
	}

	// Atomically promote active version pointer in catalog
	if _, err := tx.Exec(`
		INSERT INTO plugin_catalog_entries (
			tenant_id, plugin_key, kind, source_type, name, description, status, risk_tier,
			active_version, package_sha256, allowed_tools_json, denied_tools_json, tool_digests_json,
			allowed_roles_json, approved_by, approved_at_ms, updated_at_ms, revision
		) VALUES (?, ?, ?, ?, ?, ?, 'approved', ?, ?, ?, ?, '[]', '{}', '[]', ?, ?, ?, 1)
		ON CONFLICT(tenant_id, plugin_key) DO UPDATE SET
			kind=excluded.kind, source_type=excluded.source_type, name=excluded.name,
			description=CASE WHEN excluded.description != '' THEN excluded.description ELSE plugin_catalog_entries.description END,
			status='approved', active_version=excluded.active_version, package_sha256=excluded.package_sha256,
			allowed_tools_json=excluded.allowed_tools_json, approved_by=excluded.approved_by,
			approved_at_ms=excluded.approved_at_ms, updated_at_ms=excluded.updated_at_ms,
			revision=plugin_catalog_entries.revision + 1
	`, tenantID, ver.PluginKey, ver.Kind, SourceEnterpriseUpload, ver.Manifest.Name, ver.Manifest.Description,
		ver.AIReport.RiskLevel, ver.Version, ver.PackageSHA256, marshalJSON(ver.Manifest.Tools, "[]"), actor, now, now); err != nil {
		return PluginVersion{}, err
	}

	if _, err := tx.Exec(`INSERT INTO plugin_publish_events (id, tenant_id, plugin_key, version, event_type, actor_id, created_at_ms) VALUES (?, ?, ?, ?, 'package.published', ?, ?)`,
		newID("pub"), tenantID, ver.PluginKey, ver.Version, actor, now); err != nil {
		return PluginVersion{}, err
	}
	if ver.WorkflowInstID != "" {
		_, _ = tx.Exec(`UPDATE workflow_instances SET current_node = 'publish', status = 'approved', handled_by = ?, decision = 'approved', decision_note = ?, updated_at_ms = ? WHERE id = ?`,
			actor, reviewNote, now, ver.WorkflowInstID)
		// F02: Insert as 'pending' (attempts=0) — NEVER mark 'sent' before real outbound delivery receipt!
		_, _ = tx.Exec(`INSERT OR IGNORE INTO workflow_notifications (id, tenant_id, instance_id, event_type, recipient, status, attempts, last_sent_at_ms) VALUES (?, ?, ?, 'version.published', ?, 'pending', 0, 0)`,
			newID("ntf"), tenantID, ver.WorkflowInstID, ver.UploadedBy)
	}
	_ = appendAuditTx(tx, tenantID, requestID, actor, actorService, "package.published", ver.PluginKey, ver.Version, "succeeded", "sha256="+ver.PackageSHA256[:16], now)
	if err := tx.Commit(); err != nil {
		return PluginVersion{}, err
	}
	ver.Status = VersionPublished
	ver.ReviewedBy = actor
	ver.ReviewNote = reviewNote
	ver.UpdatedAt = now
	ver.Revision++
	return ver, nil
}

// --- P05: Employee Distribution, Signature Verification & Emergency Revoke ---

func signDistributionPackage(tenantID, pluginKey, version, pkgSHA string) string {
	key := os.Getenv("PRAXIS_PLUGINS_SIGNING_KEY")
	if key == "" {
		key = "praxis-plugins-dev-signing-key"
	}
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte(tenantID + "|" + pluginKey + "|" + version + "|" + pkgSHA))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Store) ListEmployeePackages(tenantID string, subject SubjectContext) []EmployeePackageItem {
	approved := s.ListApprovedCatalogForSubject(tenantID, subject)
	out := make([]EmployeePackageItem, 0, len(approved))
	for _, entry := range approved {
		updatePolicy := "notify"
		_ = s.db.QueryRow(`SELECT update_policy FROM plugin_versions WHERE tenant_id = ? AND plugin_key = ? AND version = ?`,
			tenantID, entry.PluginKey, entry.ActiveVersion).Scan(&updatePolicy)
		out = append(out, EmployeePackageItem{
			PluginKey:     entry.PluginKey,
			Kind:          entry.Kind,
			SourceType:    entry.SourceType,
			Name:          entry.Name,
			Version:       entry.ActiveVersion,
			UpdatePolicy:  updatePolicy,
			PackageSHA256: entry.PackageSHA256,
			Signature:     signDistributionPackage(tenantID, entry.PluginKey, entry.ActiveVersion, entry.PackageSHA256),
			AllowedTools:  entry.AllowedTools,
		})
	}
	return out
}

func (s *Store) DownloadEmployeePackage(tenantID, pluginKey string, subject SubjectContext) ([]byte, EmployeePackageItem, error) {
	dec := s.EvaluateSubjectAccess(tenantID, pluginKey, ActionUse, "", subject)
	if !dec.Allowed {
		return nil, EmployeePackageItem{}, ErrForbidden
	}
	entry, err := s.GetCatalogEntry(tenantID, pluginKey)
	if err != nil || entry == nil || entry.Status != StatusApproved {
		return nil, EmployeePackageItem{}, ErrNotFound
	}
	var pkgPath, pkgSHA, updatePolicy string
	err = s.db.QueryRow(`SELECT package_path, package_sha256, update_policy FROM plugin_versions WHERE tenant_id = ? AND plugin_key = ? AND version = ? AND status = ?`,
		tenantID, pluginKey, entry.ActiveVersion, VersionPublished).Scan(&pkgPath, &pkgSHA, &updatePolicy)
	if err != nil || pkgPath == "" {
		return nil, EmployeePackageItem{}, ErrNotFound
	}
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return nil, EmployeePackageItem{}, err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != pkgSHA {
		return nil, EmployeePackageItem{}, errors.New("package integrity verification failed")
	}
	meta := EmployeePackageItem{
		PluginKey:     entry.PluginKey,
		Kind:          entry.Kind,
		SourceType:    entry.SourceType,
		Name:          entry.Name,
		Version:       entry.ActiveVersion,
		UpdatePolicy:  updatePolicy,
		PackageSHA256: pkgSHA,
		Signature:     signDistributionPackage(tenantID, entry.PluginKey, entry.ActiveVersion, pkgSHA),
		AllowedTools:  entry.AllowedTools,
	}
	return data, meta, nil
}

func (s *Store) RevokePluginPackage(tenantID, actor, actorService, requestID, pluginKey, reason string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UTC().UnixMilli()
	_, err = tx.Exec(`UPDATE plugin_catalog_entries SET status = ?, updated_at_ms = ?, revision = revision + 1 WHERE tenant_id = ? AND plugin_key = ?`,
		StatusBlocked, now, tenantID, pluginKey)
	if err != nil {
		return err
	}
	_, _ = tx.Exec(`UPDATE plugin_versions SET status = ?, updated_at_ms = ?, revision = revision + 1 WHERE tenant_id = ? AND plugin_key = ? AND status IN (?, ?, ?)`,
		VersionRevoked, now, tenantID, pluginKey, VersionPublished, VersionPendingAnalysis, VersionAnalyzed)
	_ = appendAuditTx(tx, tenantID, requestID, actor, actorService, "package.revoked", pluginKey, "", "succeeded", reason, now)
	return tx.Commit()
}

// --- F02: Workflow Instance Query & Idempotent Notification Retry ---

func (s *Store) GetWorkflowInstance(tenantID, instanceID string) (WorkflowInstance, error) {
	var inst WorkflowInstance
	err := s.db.QueryRow(`
		SELECT id, tenant_id, business_type, definition_id, definition_version, resource_key, resource_version_id,
		       current_node, status, submitted_by, handled_by, decision, decision_note, retry_count, created_at_ms, updated_at_ms
		FROM workflow_instances WHERE id = ? AND tenant_id = ?
	`, instanceID, tenantID).Scan(
		&inst.ID, &inst.TenantID, &inst.BusinessType, &inst.DefinitionID, &inst.DefinitionVersion,
		&inst.ResourceKey, &inst.ResourceVersionID, &inst.CurrentNode, &inst.Status, &inst.SubmittedBy,
		&inst.HandledBy, &inst.Decision, &inst.DecisionNote, &inst.RetryCount, &inst.CreatedAt, &inst.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return WorkflowInstance{}, ErrNotFound
	}
	return inst, err
}

var ErrNotificationChannelUnconfigured = errors.New("notification delivery webhook is not configured")

// NotificationPayload represents the outbound workflow notification sent to an external delivery service (F02).
type NotificationPayload struct {
	TenantID   string `json:"tenant_id"`
	InstanceID string `json:"instance_id"`
	EventType  string `json:"event_type"`
	Recipient  string `json:"recipient"`
	Attempt    int    `json:"attempt"`
}

// NotificationDeliverer abstracts real outbound delivery of workflow notifications (F02).
type NotificationDeliverer interface {
	Deliver(ctx context.Context, payload NotificationPayload) (receiptID string, err error)
}

// HTTPNotificationDeliverer delivers notifications via an HTTP webhook endpoint (PRAXIS_NOTIFICATION_WEBHOOK_URL).
type HTTPNotificationDeliverer struct {
	WebhookURL string
	Token      string
	HTTPClient *http.Client
}

func NewHTTPNotificationDelivererFromEnv() *HTTPNotificationDeliverer {
	return &HTTPNotificationDeliverer{
		WebhookURL: strings.TrimSpace(os.Getenv("PRAXIS_NOTIFICATION_WEBHOOK_URL")),
		Token:      strings.TrimSpace(os.Getenv("PRAXIS_NOTIFICATION_WEBHOOK_TOKEN")),
		HTTPClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (d *HTTPNotificationDeliverer) Deliver(ctx context.Context, payload NotificationPayload) (string, error) {
	if d == nil || strings.TrimSpace(d.WebhookURL) == "" {
		return "", ErrNotificationChannelUnconfigured
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if d.Token != "" {
		req.Header.Set("Authorization", "Bearer "+d.Token)
	}
	client := d.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("notification delivery failed: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("notification webhook returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	receiptID := strings.TrimSpace(resp.Header.Get("X-Receipt-ID"))
	if receiptID == "" {
		var ack struct {
			ReceiptID string `json:"receipt_id"`
			ID        string `json:"id"`
		}
		if json.Unmarshal(respBody, &ack) == nil {
			if ack.ReceiptID != "" {
				receiptID = ack.ReceiptID
			} else {
				receiptID = ack.ID
			}
		}
	}
	if receiptID == "" {
		receiptID = fmt.Sprintf("http-%d-%d", resp.StatusCode, time.Now().UTC().UnixNano())
	}
	return receiptID, nil
}

// RetryWorkflowNotification attempts a real outbound delivery through deliverer (or env webhook if nil).
// On failure, status remains 'failed' and last_error preserves the real delivery error.
func (s *Store) RetryWorkflowNotification(tenantID, actor, requestID, instanceID, eventType, recipient string, deliverer ...NotificationDeliverer) (WorkflowNotification, error) {
	var d NotificationDeliverer
	if len(deliverer) > 0 && deliverer[0] != nil {
		d = deliverer[0]
	} else {
		d = NewHTTPNotificationDelivererFromEnv()
	}

	var prevAttempts int
	_ = s.db.QueryRow(`SELECT attempts FROM workflow_notifications WHERE tenant_id = ? AND instance_id = ? AND event_type = ? AND recipient = ?`,
		tenantID, instanceID, eventType, recipient).Scan(&prevAttempts)
	attempt := prevAttempts + 1

	receiptID, deliverErr := d.Deliver(context.Background(), NotificationPayload{
		TenantID:   tenantID,
		InstanceID: instanceID,
		EventType:  eventType,
		Recipient:  recipient,
		Attempt:    attempt,
	})

	now := time.Now().UTC().UnixMilli()
	status := "sent"
	lastErr := ""
	sentAt := now
	if deliverErr != nil {
		status = "failed"
		lastErr = deliverErr.Error()
		sentAt = 0
	}

	_, err := s.db.Exec(`
		INSERT INTO workflow_notifications (id, tenant_id, instance_id, event_type, recipient, status, attempts, last_error, last_sent_at_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(tenant_id, instance_id, event_type, recipient) DO UPDATE SET
			status = excluded.status,
			attempts = workflow_notifications.attempts + 1,
			last_error = excluded.last_error,
			last_sent_at_ms = CASE WHEN excluded.last_sent_at_ms > 0 THEN excluded.last_sent_at_ms ELSE workflow_notifications.last_sent_at_ms END
	`, newID("ntf"), tenantID, instanceID, eventType, recipient, status, attempt, lastErr, sentAt)
	if err != nil {
		return WorkflowNotification{}, err
	}
	var n WorkflowNotification
	err = s.db.QueryRow(`
		SELECT id, tenant_id, instance_id, event_type, recipient, status, attempts, last_error, last_sent_at_ms
		FROM workflow_notifications WHERE tenant_id = ? AND instance_id = ? AND event_type = ? AND recipient = ?
	`, tenantID, instanceID, eventType, recipient).Scan(&n.ID, &n.TenantID, &n.InstanceID, &n.EventType, &n.Recipient, &n.Status, &n.Attempts, &n.LastError, &n.LastSentAtMs)
	if err != nil {
		return WorkflowNotification{}, err
	}
	if deliverErr != nil {
		return n, deliverErr
	}
	if tx, txErr := s.db.Begin(); txErr == nil {
		_ = appendAuditTx(tx, tenantID, requestID, actor, "", "workflow.notification.sent", instanceID, "", "succeeded", "receipt="+receiptID, now)
		_ = tx.Commit()
	}
	return n, nil
}

func (s *Store) GetPackageVersion(tenantID, versionID string) (PluginVersion, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return PluginVersion{}, err
	}
	defer func() { _ = tx.Rollback() }()
	return scanPluginVersionTx(tx, tenantID, versionID)
}

func (s *Store) ListPackageVersions(tenantID, pluginKey string) ([]PluginVersion, error) {
	where := "tenant_id = ?"
	args := []any{tenantID}
	if pluginKey != "" {
		where += " AND plugin_key = ?"
		args = append(args, pluginKey)
	}
	rows, err := s.db.Query(`
		SELECT id, tenant_id, plugin_key, version, kind, source_type, status, update_policy,
		       package_path, package_sha256, manifest_json, static_report_json, ai_report_json,
		       uploaded_by, reviewed_by, review_note, workflow_instance_id, created_at_ms, updated_at_ms, revision
		FROM plugin_versions WHERE `+where+` ORDER BY created_at_ms DESC LIMIT 100
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PluginVersion, 0)
	for rows.Next() {
		var v PluginVersion
		var manifestJSON, staticJSON, aiJSON string
		if err := rows.Scan(
			&v.ID, &v.TenantID, &v.PluginKey, &v.Version, &v.Kind, &v.SourceType, &v.Status, &v.UpdatePolicy,
			&v.PackagePath, &v.PackageSHA256, &manifestJSON, &staticJSON, &aiJSON,
			&v.UploadedBy, &v.ReviewedBy, &v.ReviewNote, &v.WorkflowInstID, &v.CreatedAt, &v.UpdatedAt, &v.Revision,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(manifestJSON), &v.Manifest)
		if strings.TrimSpace(staticJSON) != "" {
			var sr StaticScanReport
			if json.Unmarshal([]byte(staticJSON), &sr) == nil {
				v.StaticReport = &sr
			}
		}
		if strings.TrimSpace(aiJSON) != "" {
			var ar AISecurityReport
			if json.Unmarshal([]byte(aiJSON), &ar) == nil {
				v.AIReport = &ar
			}
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func scanPluginVersionTx(tx *sql.Tx, tenantID, versionID string) (PluginVersion, error) {
	var v PluginVersion
	var manifestJSON, staticJSON, aiJSON string
	err := tx.QueryRow(`
		SELECT id, tenant_id, plugin_key, version, kind, source_type, status, update_policy,
		       package_path, package_sha256, manifest_json, static_report_json, ai_report_json,
		       uploaded_by, reviewed_by, review_note, workflow_instance_id, created_at_ms, updated_at_ms, revision, base_catalog_revision
		FROM plugin_versions WHERE id = ? AND tenant_id = ?
	`, versionID, tenantID).Scan(
		&v.ID, &v.TenantID, &v.PluginKey, &v.Version, &v.Kind, &v.SourceType, &v.Status, &v.UpdatePolicy,
		&v.PackagePath, &v.PackageSHA256, &manifestJSON, &staticJSON, &aiJSON,
		&v.UploadedBy, &v.ReviewedBy, &v.ReviewNote, &v.WorkflowInstID, &v.CreatedAt, &v.UpdatedAt, &v.Revision, &v.BaseCatalogRevision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PluginVersion{}, ErrNotFound
	}
	if err != nil {
		return PluginVersion{}, err
	}
	_ = json.Unmarshal([]byte(manifestJSON), &v.Manifest)
	if strings.TrimSpace(staticJSON) != "" {
		var sr StaticScanReport
		if json.Unmarshal([]byte(staticJSON), &sr) == nil {
			v.StaticReport = &sr
		}
	}
	if strings.TrimSpace(aiJSON) != "" {
		var ar AISecurityReport
		if json.Unmarshal([]byte(aiJSON), &ar) == nil {
			v.AIReport = &ar
		}
	}
	return v, nil
}
