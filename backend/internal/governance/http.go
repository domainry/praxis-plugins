package governance

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

func parsePageParams(r *http.Request) (int, int) {
	q := r.URL.Query()
	rawPage := strings.TrimSpace(q.Get("page"))
	rawSize := strings.TrimSpace(q.Get("page_size"))
	if rawPage == "" && rawSize == "" {
		return 1, 0
	}
	page := 1
	if v, err := strconv.Atoi(rawPage); err == nil && v > 0 {
		page = v
	}
	size := 20
	if v, err := strconv.Atoi(rawSize); err == nil && v > 0 {
		if v > 100 {
			v = 100
		}
		size = v
	}
	return page, size
}

//go:embed all:assets
var embeddedAssets embed.FS

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUnauthenticated):
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthenticated", "message": "需要有效身份认证"})
	case errors.Is(err, ErrCrossTenant):
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "cross_tenant_forbidden", "message": "禁止跨租户访问"})
	default:
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "forbidden", "message": "无权执行此操作"})
	}
}

func requestIDFromRequest(r *http.Request) string {
	for _, h := range []string{"X-Request-ID", "X-Praxis-Request-ID", "Idempotency-Key"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			return v
		}
	}
	return ""
}

func NewHandler(store *Store, verifier ...IdentityVerifier) http.Handler {
	var auth IdentityVerifier
	if len(verifier) > 0 && verifier[0] != nil {
		auth = verifier[0]
	} else {
		auth = NewPraxisIdentityVerifierFromEnv()
	}

	requireAuth := func(requiredCaps ...string) func(func(http.ResponseWriter, *http.Request, CallerIdentity)) http.HandlerFunc {
		return func(next func(http.ResponseWriter, *http.Request, CallerIdentity)) http.HandlerFunc {
			return func(w http.ResponseWriter, r *http.Request) {
				caller, err := auth.Authenticate(r.Context(), r)
				if err != nil {
					writeAuthError(w, err)
					return
				}
				if len(requiredCaps) > 0 && !caller.HasAnyCapability(requiredCaps...) {
					writeAuthError(w, ErrForbidden)
					return
				}
				next(w, r, caller)
			}
		}
	}

	mux := http.NewServeMux()

	// A01: Console browser session exchange, refresh, callback, and logout proxy
	NewBrowserAuthProxyFromEnv().Register(mux)

	mux.HandleFunc("GET /live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "praxis-plugins"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "service": "praxis-plugins"})
	})

	// Admin & Employee Management APIs (/api/plugins-management/v1/*)
	mux.HandleFunc("GET /api/plugins-management/v1/catalog", requireAuth(CapCatalogRead, CapCatalogPublish, CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		isAdmin := caller.HasAnyCapability(CapCatalogPublish, CapPolicyManage, CapRequestReview)
		onlyApproved := r.URL.Query().Get("approved_only") == "true" || !isAdmin
		kind := r.URL.Query().Get("kind")
		search := r.URL.Query().Get("q")
		page, size := parsePageParams(r)
		items, total, err := store.ListCatalogPaged(caller.TenantID, onlyApproved, kind, search, page, size)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		if !isAdmin {
			allowed := store.ListApprovedCatalogForSubject(caller.TenantID, caller.SubjectContext())
			allowedSet := make(map[string]struct{}, len(allowed))
			for _, e := range allowed {
				allowedSet[e.PluginKey] = struct{}{}
			}
			filtered := make([]CatalogEntry, 0, len(items))
			for _, e := range items {
				if _, ok := allowedSet[e.PluginKey]; ok {
					filtered = append(filtered, e)
				}
			}
			items = filtered
			total = len(allowed)
		}
		curSize := size
		if curSize == 0 {
			curSize = total
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"items":     items,
			"total":     total,
			"page":      page,
			"page_size": curSize,
			"policy":    store.GetPolicy(caller.TenantID),
		})
	}))

	mux.HandleFunc("PUT /api/plugins-management/v1/catalog/{plugin_key}", requireAuth(CapCatalogPublish)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var entry CatalogEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		entry.PluginKey = r.PathValue("plugin_key")
		saved, err := store.UpsertCatalogEntry(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), entry)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	}))

	mux.HandleFunc("DELETE /api/plugins-management/v1/catalog/{plugin_key}", requireAuth(CapCatalogPublish)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		key := r.PathValue("plugin_key")
		if err := store.DeleteCatalogEntry(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), key); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": key})
	}))

	mux.HandleFunc("GET /api/plugins-management/v1/policy", requireAuth(CapCatalogRead, CapPolicyManage)(func(w http.ResponseWriter, _ *http.Request, caller CallerIdentity) {
		writeJSON(w, http.StatusOK, store.GetPolicy(caller.TenantID))
	}))

	mux.HandleFunc("PUT /api/plugins-management/v1/policy", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body TenantPolicy
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		saved, err := store.UpdatePolicy(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), body)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	}))

	mux.HandleFunc("GET /api/plugins-management/v1/requests", requireAuth(CapCatalogRead, CapRequestCreate, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		onlyForUser := ""
		if !caller.HasCapability(CapRequestReview) {
			onlyForUser = caller.UserID
		}
		statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
		page, size := parsePageParams(r)
		items, total, err := store.ListRequestsPaged(caller.TenantID, onlyForUser, statusFilter, page, size)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		curSize := size
		if curSize == 0 {
			curSize = total
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "page_size": curSize})
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/requests", requireAuth(CapRequestCreate)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var req PluginAccessRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		created, err := store.CreateRequest(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, created)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/requests/{id}/review", requireAuth(CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			Decision                string   `json:"decision"`
			ReviewNote              string   `json:"review_note"`
			AllowedTools            []string `json:"allowed_tools,omitempty"`
			ExpectedCatalogRevision int64    `json:"expected_catalog_revision,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		updated, err := store.ReviewRequest(
			caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r),
			r.PathValue("id"), body.Decision, body.ReviewNote, body.AllowedTools, body.ExpectedCatalogRevision,
		)
		if err != nil {
			if errors.Is(err, ErrConflict) {
				writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
				return
			}
			if errors.Is(err, ErrNotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, updated)
	}))

	// A02 Shared Authorization Rules & Employee Permission Preview
	mux.HandleFunc("GET /api/plugins-management/v1/authorization/rules", requireAuth(CapPolicyManage, CapCatalogPublish, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		pluginKey := strings.TrimSpace(r.URL.Query().Get("plugin_key"))
		rules, err := store.ListAuthRules(caller.TenantID, pluginKey)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": rules, "total": len(rules)})
	}))

	mux.HandleFunc("PUT /api/plugins-management/v1/authorization/rules", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var rule AuthRule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		saved, err := store.UpsertAuthRule(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), rule)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	}))

	mux.HandleFunc("DELETE /api/plugins-management/v1/authorization/rules/{id}", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		if err := store.DeleteAuthRule(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), r.PathValue("id")); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": r.PathValue("id")})
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/authorization/preview", requireAuth(CapPolicyManage, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			UserID         string   `json:"user_id"`
			OrgIDs         []string `json:"org_ids,omitempty"`
			AncestorOrgIDs []string `json:"ancestor_org_ids,omitempty"`
			Roles          []string `json:"roles,omitempty"`
			PluginKey      string   `json:"plugin_key,omitempty"`
			Action         string   `json:"action,omitempty"`
			ToolName       string   `json:"tool_name,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		targetUserID := strings.TrimSpace(body.UserID)
		subject, identityResolved := ResolveEmployeeSubjectFromIdentity(r.Context(), caller.TenantID, targetUserID, r.Header.Get("Authorization"))
		if !identityResolved {
			// Only fall back to request body when identity lookup is unconfigured/unavailable
			subject = SubjectContext{
				TenantID:       caller.TenantID,
				UserID:         targetUserID,
				OrgIDs:         body.OrgIDs,
				AncestorOrgIDs: body.AncestorOrgIDs,
				Roles:          body.Roles,
			}
		}
		action := strings.TrimSpace(body.Action)
		if action == "" {
			action = ActionUse
		}
		if strings.TrimSpace(body.PluginKey) != "" {
			decision := store.EvaluateSubjectAccess(caller.TenantID, body.PluginKey, action, body.ToolName, subject)
			writeJSON(w, http.StatusOK, decision)
			return
		}
		all := store.ListCatalog(caller.TenantID, false)
		decisions := make([]AccessDecision, 0, len(all))
		for _, entry := range all {
			decisions = append(decisions, store.EvaluateSubjectAccess(caller.TenantID, entry.PluginKey, action, body.ToolName, subject))
		}
		modelAuthz, modelStatus := FetchGatewayRoutesForPreview(r.Context(), r.Header.Get("Authorization"))
		writeJSON(w, http.StatusOK, map[string]any{
			"subject":              subject,
			"identity_resolved":    identityResolved,
			"action":               action,
			"items":                decisions,
			"total":                len(decisions),
			"model_authorizations": modelAuthz,
			"model_gateway_status": modelStatus,
		})
	}))

	mux.HandleFunc("GET /api/plugins-management/v1/audit", requireAuth(CapAuditRead, CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		q := r.URL.Query()
		sinceMs, _ := strconv.ParseInt(strings.TrimSpace(q.Get("since_ms")), 10, 64)
		untilMs, _ := strconv.ParseInt(strings.TrimSpace(q.Get("until_ms")), 10, 64)
		filter := AuditFilter{
			Actor:     strings.TrimSpace(q.Get("actor")),
			TargetKey: strings.TrimSpace(q.Get("target_key")),
			RequestID: strings.TrimSpace(q.Get("request_id")),
			Action:    strings.TrimSpace(q.Get("action")),
			SinceMs:   sinceMs,
			UntilMs:   untilMs,
		}
		page, size := parsePageParams(r)
		items, total, err := store.ListAuditPaged(caller.TenantID, filter, page, size)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		curSize := size
		if curSize == 0 {
			curSize = total
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": page, "page_size": curSize})
	}))

	// P02/P03/P04/P05: Enterprise Package Upload, Security Analysis, Mandatory Admin Approval & Revoke
	mux.HandleFunc("GET /api/plugins-management/v1/packages/versions", requireAuth(CapCatalogRead, CapCatalogPublish, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		items, err := store.ListPackageVersions(caller.TenantID, strings.TrimSpace(r.URL.Query().Get("plugin_key")))
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/packages/upload", requireAuth(CapCatalogPublish)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		kind := strings.TrimSpace(r.URL.Query().Get("kind"))
		if kind == "" {
			kind = KindSkill
		}
		updatePolicy := strings.TrimSpace(r.URL.Query().Get("update_policy"))
		rawZip, err := io.ReadAll(io.LimitReader(r.Body, MaxZipBytes+1))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "read body failed"})
			return
		}
		ver, err := store.UploadPackageVersion(r.Context(), caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), kind, rawZip, updatePolicy)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, ver)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/packages/{version_id}/analyze", requireAuth(CapCatalogPublish, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		ver, err := store.AnalyzePackageVersion(r.Context(), caller.TenantID, caller.UserID, requestIDFromRequest(r), r.PathValue("version_id"), nil, NewGatewaySecurityAnalyzerFromEnv())
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, ErrSecurityAnalyzerUnavailable) {
				status = http.StatusBadGateway
			}
			writeJSON(w, status, map[string]any{"error": err.Error(), "version": ver})
			return
		}
		writeJSON(w, http.StatusOK, ver)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/packages/{version_id}/review", requireAuth(CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			Decision   string `json:"decision"`
			ReviewNote string `json:"review_note"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		ver, err := store.ReviewPackageVersion(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), r.PathValue("version_id"), body.Decision, body.ReviewNote, caller.Roles)
		if err != nil {
			if errors.Is(err, ErrConflict) {
				writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, ver)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/packages/{plugin_key}/revoke", requireAuth(CapCatalogPublish, CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			Reason string `json:"reason"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if err := store.RevokePluginPackage(caller.TenantID, caller.UserID, caller.ActorService, requestIDFromRequest(r), r.PathValue("plugin_key"), body.Reason); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"revoked": r.PathValue("plugin_key")})
	}))

	// F01/F02: Versioned Workflows & Instances
	mux.HandleFunc("GET /api/plugins-management/v1/workflows/definitions", requireAuth(CapPolicyManage, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		bType := strings.TrimSpace(r.URL.Query().Get("business_type"))
		if bType == "" {
			bType = WorkflowBusinessPluginPublish
		}
		active, err := store.GetActiveWorkflowDefinition(caller.TenantID, bType)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, active)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/workflows/definitions", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var def WorkflowDefinition
		if err := json.NewDecoder(r.Body).Decode(&def); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		saved, err := store.SaveWorkflowDraft(caller.TenantID, caller.UserID, requestIDFromRequest(r), def)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, saved)
	}))

	mux.HandleFunc("POST /api/plugins-management/v1/workflows/definitions/{id}/publish", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		pub, err := store.PublishWorkflowDefinition(caller.TenantID, caller.UserID, requestIDFromRequest(r), r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, pub)
	}))

	mux.HandleFunc("GET /api/plugins-management/v1/workflows/instances/{id}", requireAuth(CapCatalogRead, CapRequestReview, CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		inst, err := store.GetWorkflowInstance(caller.TenantID, r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		if !caller.HasAnyCapability(CapRequestReview, CapPolicyManage) && inst.SubmittedBy != caller.UserID {
			writeAuthError(w, ErrForbidden)
			return
		}
		writeJSON(w, http.StatusOK, inst)
	}))

	// H02: Audit Export with separate export capability
	mux.HandleFunc("GET /api/plugins-management/v1/audit/export", requireAuth(CapAuditExport)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		q := r.URL.Query()
		items, _, err := store.ListAuditPaged(caller.TenantID, AuditFilter{
			Actor:     strings.TrimSpace(q.Get("actor")),
			TargetKey: strings.TrimSpace(q.Get("target_key")),
			RequestID: strings.TrimSpace(q.Get("request_id")),
			Action:    strings.TrimSpace(q.Get("action")),
		}, 1, 5000)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"id", "tenant_id", "request_id", "actor", "actor_service", "action", "target_key", "target_version", "outcome", "detail", "created_at_ms"})
		for _, ev := range items {
			_ = cw.Write([]string{ev.ID, ev.TenantID, ev.RequestID, ev.Actor, ev.ActorService, ev.Action, ev.TargetKey, ev.TargetVersion, ev.Outcome, ev.Detail, strconv.FormatInt(ev.CreatedAt, 10)})
		}
		cw.Flush()
	}))

	// W01: Managed Enterprise Web Tools (web_search & web_fetch)
	mux.HandleFunc("GET /api/plugins-management/v1/web-tools", requireAuth(CapCatalogRead, CapPolicyManage)(func(w http.ResponseWriter, _ *http.Request, caller CallerIdentity) {
		cfg, err := store.GetWebToolsConfig(caller.TenantID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, cfg)
	}))
	mux.HandleFunc("PUT /api/plugins-management/v1/web-tools", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var cfg WebToolsConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		saved, err := store.UpsertWebToolsConfig(caller.TenantID, caller.UserID, requestIDFromRequest(r), cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	}))
	mux.HandleFunc("POST /v1/web-tools/evaluate", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			ToolName  string `json:"tool_name"`
			TargetURL string `json:"target_url,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		dec := store.EvaluateWebToolCall(caller.TenantID, requestIDFromRequest(r), caller.SubjectContext(), body.ToolName, body.TargetURL)
		writeJSON(w, http.StatusOK, dec)
	}))
	mux.HandleFunc("POST /v1/web-tools/execute", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			ToolName  string `json:"tool_name"`
			TargetURL string `json:"target_url,omitempty"`
			Query     string `json:"query,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		target := body.TargetURL
		if body.ToolName == ToolWebSearch {
			target = body.Query
		}
		res, err := store.ExecuteManagedWebTool(r.Context(), caller.TenantID, requestIDFromRequest(r), caller.SubjectContext(), body.ToolName, target, nil)
		if err != nil {
			status := http.StatusBadGateway
			if errors.Is(err, ErrForbidden) {
				status = http.StatusForbidden
			}
			writeJSON(w, status, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	mux.HandleFunc("GET /api/plugins-management/v1/audit/trace/{request_id}", requireAuth(CapCatalogRead, CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		reqID := strings.TrimSpace(r.PathValue("request_id"))
		if reqID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "request_id is required"})
			return
		}
		localEvents, _, err := store.ListAuditPaged(caller.TenantID, AuditFilter{RequestID: reqID}, 1, 100)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		correlated := CorrelateCrossServiceAudit(r.Context(), reqID, r.Header.Get("Authorization"))
		writeJSON(w, http.StatusOK, map[string]any{
			"request_id":      reqID,
			"plugin_events":   localEvents,
			"cross_service":   correlated,
		})
	}))

	// I02: Bidirectional authorization lookup by resource
	mux.HandleFunc("GET /api/plugins-management/v1/authorization/by-resource/{plugin_key}", requireAuth(CapPolicyManage, CapRequestReview)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		res, err := store.GetResourceAuthorization(caller.TenantID, r.PathValue("plugin_key"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	// I05: Idempotent tenant initialization & readiness
	mux.HandleFunc("POST /api/plugins-management/v1/tenant/initialize", requireAuth(CapPolicyManage)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		res, err := store.InitializeTenant(caller.TenantID, caller.UserID, requestIDFromRequest(r))
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))
	mux.HandleFunc("GET /api/plugins-management/v1/tenant/readiness", requireAuth(CapCatalogRead, CapPolicyManage)(func(w http.ResponseWriter, _ *http.Request, caller CallerIdentity) {
		writeJSON(w, http.StatusOK, store.CheckTenantReadiness(caller.TenantID))
	}))

	// P05: Employee Package Distribution & Verified Download
	mux.HandleFunc("GET /v1/distribution/packages", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, _ *http.Request, caller CallerIdentity) {
		items := store.ListEmployeePackages(caller.TenantID, caller.SubjectContext())
		writeJSON(w, http.StatusOK, map[string]any{"tenant_id": caller.TenantID, "items": items, "total": len(items)})
	}))

	mux.HandleFunc("GET /v1/distribution/packages/{plugin_key}/download", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		data, meta, err := store.DownloadEmployeePackage(caller.TenantID, r.PathValue("plugin_key"), caller.SubjectContext())
		if err != nil {
			if errors.Is(err, ErrForbidden) {
				writeAuthError(w, ErrForbidden)
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("X-Praxis-Package-SHA256", meta.PackageSHA256)
		w.Header().Set("X-Praxis-Package-Signature", meta.Signature)
		w.Header().Set("X-Praxis-Package-Version", meta.Version)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}))

	// Runtime Policy Enforcement APIs consumed by praxis-recorder / praxis-client / praxis-code
	mux.HandleFunc("GET /v1/approved-catalog", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, _ *http.Request, caller CallerIdentity) {
		items := store.ListApprovedCatalogForSubject(caller.TenantID, caller.SubjectContext())
		writeJSON(w, http.StatusOK, map[string]any{
			"tenant_id": caller.TenantID,
			"policy":    store.GetPolicy(caller.TenantID),
			"items":     items,
			"total":     len(items),
		})
	}))

	mux.HandleFunc("POST /v1/evaluate/tool", requireAuth(CapCatalogRead)(func(w http.ResponseWriter, r *http.Request, caller CallerIdentity) {
		var body struct {
			TenantID  string `json:"tenant_id"`
			PluginKey string `json:"plugin_key"`
			Action    string `json:"action"`
			ToolName  string `json:"tool_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		if reqTenant := strings.TrimSpace(body.TenantID); reqTenant != "" && reqTenant != caller.TenantID {
			writeAuthError(w, ErrCrossTenant)
			return
		}
		res := store.EvaluateToolForSubject(caller.TenantID, body.PluginKey, body.Action, body.ToolName, caller.SubjectContext())
		writeJSON(w, http.StatusOK, res)
	}))

	// Serve Source Owner Console Module assets (/praxis/modules/praxis-plugins/0.2.1/*)
	if sub, err := fs.Sub(embeddedAssets, "assets"); err == nil {
		fileServer := http.FileServer(http.FS(sub))
		mux.Handle("GET /praxis/modules/praxis-plugins/0.2.1/", http.StripPrefix("/praxis/modules/praxis-plugins/0.2.1/", fileServer))
	}

	return mux
}
