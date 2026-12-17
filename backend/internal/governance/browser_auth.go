package governance

import (
	"context"
	"errors"
	sdk "github.com/domainry/domainry-identity-sdk"
	"github.com/domainry/domainry-identity-sdk/authorization/principal"
	"github.com/domainry/domainry-identity-sdk/browsergateway"
	"github.com/domainry/domainry-identity-sdk/remote"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const BrowserAuthBasePath = "/api/plugins/v1/auth"

// Bind the browser exchange and the management API to the same application audience.
func OpenHandler(ctx context.Context, store *Store) (http.Handler, error) {
	return openHandler(ctx, store, &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }})
}
func openHandler(ctx context.Context, store *Store, client *http.Client) (http.Handler, error) {
	endpoint := strings.TrimRight(os.Getenv("PRAXIS_IDENTITY_URL"), "/")
	dev := os.Getenv("PRAXIS_PLUGINS_DEVELOPMENT") == "true"
	if !strings.HasPrefix(endpoint, "https://") && !(dev && endpoint == "http://identity:31810") {
		return nil, errors.New("invalid plugin Identity endpoint")
	}
	factory := remote.NewFactory(remote.Config{Endpoint: endpoint, Issuer: os.Getenv("IDENTITY_ISSUER"), Audience: PluginsAudience, UserAgent: PluginsAudience, RequestTimeout: 8 * time.Second,
		BrowserApplicationCredential: os.Getenv("IDENTITY_BROWSER_APPLICATION_CREDENTIAL"), BrowserApplicationCredentialFile: os.Getenv("IDENTITY_BROWSER_APPLICATION_CREDENTIAL_FILE"),
		HTTPClient: client})
	binding, err := factory.Open(ctx, sdk.ApplicationRef{ApplicationKey: PluginsAudience})
	if err != nil {
		return nil, err
	}
	auth, err := principal.NewAuthenticator(binding, principal.Options{})
	if err != nil {
		return nil, err
	}
	gateway, err := browsergateway.New(binding, browsergateway.Config{AllowGlobalApplication: true, ApplicationKey: PluginsAudience,
		Cookie: browsergateway.CookieConfig{Name: "praxis_plugins_identity_refresh", Path: BrowserAuthBasePath, Secure: !dev, SameSite: http.SameSiteLaxMode}})
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/code/exchange", gateway.ExchangeAuthorizationCode)
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/refresh", gateway.Refresh)
	mux.HandleFunc("POST "+BrowserAuthBasePath+"/logout", gateway.Logout)
	mux.Handle("/", NewHandler(store, &PraxisIdentityVerifier{Authenticator: auth, ServiceToken: os.Getenv("PRAXIS_PLUGINS_SERVICE_TOKEN")}))
	return mux, nil
}
func handleCallback(w http.ResponseWriter, r *http.Request) {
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
