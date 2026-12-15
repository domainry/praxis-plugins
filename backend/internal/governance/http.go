package governance

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
)

func parsePageParams(r *http.Request) (int, int, bool) {
	q := r.URL.Query()
	rawPage := strings.TrimSpace(q.Get("page"))
	rawSize := strings.TrimSpace(q.Get("page_size"))
	if rawPage == "" && rawSize == "" {
		return 1, 0, false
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
	return page, size, true
}

func paginateSlice[T any](items []T, page, pageSize int, enabled bool) ([]T, int, int, int) {
	total := len(items)
	if !enabled {
		return items, total, 1, total
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []T{}, total, page, pageSize
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, page, pageSize
}

//go:embed all:assets
var embeddedAssets embed.FS

func tenantFromRequest(r *http.Request) string {
	if t := strings.TrimSpace(r.Header.Get("X-Praxis-Tenant-ID")); t != "" {
		return t
	}
	if t := strings.TrimSpace(r.URL.Query().Get("tenant_id")); t != "" {
		return t
	}
	return "default"
}

func actorFromRequest(r *http.Request) string {
	if a := strings.TrimSpace(r.Header.Get("X-Praxis-Actor")); a != "" {
		return a
	}
	return "enterprise_admin"
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /live", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "praxis-plugins"})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "service": "praxis-plugins"})
	})

	// Admin Console Management APIs (/api/plugins-management/v1/*)
	mux.HandleFunc("GET /api/plugins-management/v1/catalog", func(w http.ResponseWriter, r *http.Request) {
		tenant := tenantFromRequest(r)
		onlyApproved := r.URL.Query().Get("approved_only") == "true"
		all := store.ListCatalog(tenant, onlyApproved)
		page, size, paged := parsePageParams(r)
		items, total, curPage, curSize := paginateSlice(all, page, size, paged)
		writeJSON(w, http.StatusOK, map[string]any{
			"items":     items,
			"total":     total,
			"page":      curPage,
			"page_size": curSize,
			"policy":    store.GetPolicy(tenant),
		})
	})

	mux.HandleFunc("PUT /api/plugins-management/v1/catalog/{plugin_key}", func(w http.ResponseWriter, r *http.Request) {
		tenant := tenantFromRequest(r)
		actor := actorFromRequest(r)
		var entry CatalogEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		entry.PluginKey = r.PathValue("plugin_key")
		saved, err := store.UpsertCatalogEntry(tenant, actor, entry)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	})

	mux.HandleFunc("DELETE /api/plugins-management/v1/catalog/{plugin_key}", func(w http.ResponseWriter, r *http.Request) {
		tenant := tenantFromRequest(r)
		actor := actorFromRequest(r)
		key := r.PathValue("plugin_key")
		if err := store.DeleteCatalogEntry(tenant, actor, key); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": key})
	})

	mux.HandleFunc("GET /api/plugins-management/v1/policy", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, store.GetPolicy(tenantFromRequest(r)))
	})

	mux.HandleFunc("PUT /api/plugins-management/v1/policy", func(w http.ResponseWriter, r *http.Request) {
		var body TenantPolicy
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		saved, err := store.UpdatePolicy(tenantFromRequest(r), actorFromRequest(r), body)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, saved)
	})

	mux.HandleFunc("GET /api/plugins-management/v1/requests", func(w http.ResponseWriter, r *http.Request) {
		all := store.ListRequests(tenantFromRequest(r))
		page, size, paged := parsePageParams(r)
		items, total, curPage, curSize := paginateSlice(all, page, size, paged)
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": curPage, "page_size": curSize})
	})

	mux.HandleFunc("POST /api/plugins-management/v1/requests", func(w http.ResponseWriter, r *http.Request) {
		var req PluginAccessRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		created, err := store.CreateRequest(tenantFromRequest(r), actorFromRequest(r), req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, created)
	})

	mux.HandleFunc("POST /api/plugins-management/v1/requests/{id}/review", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Decision     string   `json:"decision"`
			ReviewNote   string   `json:"review_note"`
			AllowedTools []string `json:"allowed_tools,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		updated, err := store.ReviewRequest(tenantFromRequest(r), actorFromRequest(r), r.PathValue("id"), body.Decision, body.ReviewNote, body.AllowedTools)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, updated)
	})

	mux.HandleFunc("GET /api/plugins-management/v1/audit", func(w http.ResponseWriter, r *http.Request) {
		all := store.ListAudit(tenantFromRequest(r))
		page, size, paged := parsePageParams(r)
		items, total, curPage, curSize := paginateSlice(all, page, size, paged)
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "page": curPage, "page_size": curSize})
	})

	// Runtime Policy Enforcement APIs consumed by praxis-recorder
	mux.HandleFunc("GET /v1/approved-catalog", func(w http.ResponseWriter, r *http.Request) {
		tenant := tenantFromRequest(r)
		items := store.ListCatalog(tenant, true)
		writeJSON(w, http.StatusOK, map[string]any{
			"tenant_id": tenant,
			"policy":    store.GetPolicy(tenant),
			"items":     items,
			"total":     len(items),
		})
	})

	mux.HandleFunc("POST /v1/evaluate/tool", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			TenantID  string `json:"tenant_id"`
			PluginKey string `json:"plugin_key"`
			ToolName  string `json:"tool_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		tenant := strings.TrimSpace(body.TenantID)
		if tenant == "" {
			tenant = tenantFromRequest(r)
		}
		res := store.EvaluateTool(tenant, body.PluginKey, body.ToolName)
		writeJSON(w, http.StatusOK, res)
	})

	// Serve Source Owner Console Module assets (/praxis/modules/praxis-plugins/0.1.0/*)
	if sub, err := fs.Sub(embeddedAssets, "assets"); err == nil {
		fileServer := http.FileServer(http.FS(sub))
		mux.Handle("GET /praxis/modules/praxis-plugins/0.1.0/", http.StripPrefix("/praxis/modules/praxis-plugins/0.1.0/", fileServer))
	}

	return mux
}
