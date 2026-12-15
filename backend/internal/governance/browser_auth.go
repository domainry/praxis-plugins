package governance

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const BrowserAuthBasePath = "/api/plugins/v1/auth"

// BrowserAuthProxy handles Console browser-session exchange, refresh, and logout
// for the praxis-plugins module by delegating to the authoritative praxis-identity service (A01).
type BrowserAuthProxy struct {
	IdentityURL string
	HTTPClient  *http.Client
}

func NewBrowserAuthProxyFromEnv() *BrowserAuthProxy {
	return &BrowserAuthProxy{
		IdentityURL: strings.TrimRight(strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_URL")), "/"),
		HTTPClient:  &http.Client{Timeout: 8 * time.Second},
	}
}

func (p *BrowserAuthProxy) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+BrowserAuthBasePath+"/callback", p.handleCallback)
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/code/exchange", p.proxyTo("/api/auth/code/exchange"))
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/refresh", p.proxyTo("/api/auth/refresh"))
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/logout", p.proxyTo("/api/auth/logout"))
}

func (p *BrowserAuthProxy) handleCallback(w http.ResponseWriter, r *http.Request) {
	setBrowserAuthSecurityHeaders(w.Header())
	q := r.URL.Query()
	code, state := q["code"], q["state"]
	if len(q) != 2 || len(code) != 1 || len(state) != 1 ||
		!safeAuthTokenValue(code[0], 2048) || !safeAuthTokenValue(state[0], 512) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "authorization_callback_invalid"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (p *BrowserAuthProxy) proxyTo(upstreamPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setBrowserAuthSecurityHeaders(w.Header())
		if p == nil || strings.TrimSpace(p.IdentityURL) == "" {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error":   "identity_unconfigured",
				"message": "PRAXIS_IDENTITY_URL 未配置，无法完成浏览器会话交换",
			})
			return
		}
		rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_request_body"})
			return
		}
		// Inject audience/application_key when forwarding JSON body if not already set
		outBody := rawBody
		if len(bytes.TrimSpace(rawBody)) > 0 {
			var payload map[string]any
			if err := json.Unmarshal(rawBody, &payload); err == nil && payload != nil {
				if _, ok := payload["application_key"]; !ok {
					payload["application_key"] = "praxis-plugins"
				}
				if encoded, err := json.Marshal(payload); err == nil {
					outBody = encoded
				}
			}
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, p.IdentityURL+upstreamPath, bytes.NewReader(outBody))
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "proxy_request_failed"})
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		if cookie := r.Header.Get("Cookie"); cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			req.Header.Set("Origin", origin)
		}
		if reqID := requestIDFromRequest(r); reqID != "" {
			req.Header.Set("X-Request-ID", reqID)
		}

		client := p.HTTPClient
		if client == nil {
			client = &http.Client{Timeout: 8 * time.Second}
		}
		resp, err := client.Do(req)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{
				"error":   "identity_unreachable",
				"message": "无法连接身份认证服务完成会话交换",
			})
			return
		}
		defer resp.Body.Close()

		for _, sc := range resp.Header.Values("Set-Cookie") {
			w.Header().Add("Set-Cookie", sc)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 1<<20))
	}
}

func safeAuthTokenValue(value string, maxLen int) bool {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maxLen || !utf8.ValidString(value) {
		return false
	}
	for _, ch := range value {
		if ch <= 0x20 || ch == 0x7f {
			return false
		}
	}
	return true
}

func setBrowserAuthSecurityHeaders(h http.Header) {
	h.Set("Cache-Control", "no-store")
	h.Set("Pragma", "no-cache")
	h.Set("X-Content-Type-Options", "nosniff")
}
