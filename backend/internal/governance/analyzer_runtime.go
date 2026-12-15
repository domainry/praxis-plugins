package governance

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// A workload provisions one atomic file per tenant. Reload it for each job
// so rotating a short-lived token and its bound key needs no service restart.
type analyzerRuntime struct {
	TenantID   string `json:"tenant_id"`
	Workspace  string `json:"workspace_id"`
	Route      string `json:"route_key"`
	Revision   string `json:"route_revision"`
	Token      string `json:"access_token"`
	PrivateKey string `json:"private_key_pem"`
}

var analyzerID = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9_.-]{0,199}$`)

func loadAnalyzerRuntime(dir, tenant string) (analyzerRuntime, error) {
	var rt analyzerRuntime
	if dir == "" || !analyzerID.MatchString(tenant) {
		return rt, errors.New("invalid analyzer runtime configuration")
	}
	b, err := os.ReadFile(filepath.Join(dir, tenant+".json"))
	if err != nil {
		return rt, errors.New("analysis runtime credentials unavailable for tenant")
	}
	if json.Unmarshal(b, &rt) != nil || rt.TenantID != tenant || rt.Token == "" || rt.PrivateKey == "" || rt.Revision == "" {
		return analyzerRuntime{}, errors.New("invalid or mismatched analyzer runtime credentials")
	}
	return rt, nil
}

func signAnalyzerProof(rt analyzerRuntime, target string) (string, error) {
	block, _ := pem.Decode([]byte(rt.PrivateKey))
	if block == nil {
		return "", errors.New("missing analyzer PKCS8 key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := parsed.(ed25519.PrivateKey)
	if err != nil || !ok {
		return "", errors.New("invalid analyzer Ed25519 key")
	}
	encode := base64.RawURLEncoding.EncodeToString
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(rt.Token))
	header, err := json.Marshal(map[string]any{"typ": "dpop+jwt", "alg": "EdDSA", "jwk": map[string]string{
		"kty": "OKP", "crv": "Ed25519", "x": encode(key.Public().(ed25519.PublicKey)),
	}})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{"iat": time.Now().Unix(), "jti": encode(nonce), "htm": http.MethodPost, "htu": target, "ath": encode(hash[:])})
	if err != nil {
		return "", err
	}
	input := encode(header) + "." + encode(claims)
	return input + "." + encode(ed25519.Sign(key, []byte(input))), nil
}

func (a *GatewaySecurityAnalyzer) runtime(tenant string) (analyzerRuntime, error) {
	rt, err := loadAnalyzerRuntime(a.RuntimeDir, tenant)
	if err != nil {
		return rt, err
	}
	if rt.Route == "" {
		rt.Route = strings.TrimSpace(os.Getenv("PRAXIS_LLM_GATEWAY_ROUTE"))
	}
	if rt.Route == "" {
		rt.Route = "primary"
	}
	if !analyzerID.MatchString(rt.Route) || !analyzerID.MatchString(rt.Revision) || !analyzerID.MatchString(rt.Workspace) || rt.Token == "" {
		return rt, errors.New("invalid analyzer route, revision, workspace or token")
	}
	return rt, nil
}

func (a *GatewaySecurityAnalyzer) request(ctx context.Context, rt analyzerRuntime, body []byte) (*http.Request, error) {
	path := "/api/llm/routes/" + rt.Route + "/v1/chat/completions"
	endpoint := strings.TrimRight(a.Endpoint, "/")
	origin := strings.TrimRight(a.PublicOrigin, "/")
	if origin == "" {
		origin = endpoint
	}
	for _, base := range []string{endpoint, origin} {
		u, e := url.Parse(base)
		if e != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
			return nil, errors.New("invalid analyzer gateway origin")
		}
	}
	proof, err := signAnalyzerProof(rt, origin+path)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Praxis-Request-ID", newID("analysis"))
	req.Header.Set("X-Praxis-Workspace-ID", rt.Workspace)
	req.Header.Set("X-Praxis-Route-Revision", rt.Revision)
	req.Header.Set("Authorization", "DPoP "+rt.Token)
	req.Header.Set("DPoP", proof)
	return req, nil
}
