package governance

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"verdent.ai/praxis-plugins/internal/observability"
)

type runtimeBinding struct {
	Endpoint   string            `json:"endpoint"`
	Executable string            `json:"executable"`
	Tools      []string          `json:"tools"`
	Secrets    map[string]string `json:"secrets"`
}
type installation struct {
	Key     string            `json:"plugin_key"`
	Version string            `json:"version"`
	Digest  string            `json:"package_sha256"`
	Kind    string            `json:"kind"`
	Tools   map[string]string `json:"tools"`
}
type invocation struct {
	Workspace string         `json:"workspace,omitempty"`
	Runtime   string         `json:"runtime,omitempty"`
	Digest    string         `json:"package_sha256"`
	Tool      string         `json:"tool,omitempty"`
	Args      map[string]any `json:"arguments,omitempty"`
	Input     string         `json:"input,omitempty"`
}

var errUnavailable = errors.New("runtime not configured or unavailable")

func runtimeRoot() string {
	if root := os.Getenv("PRAXIS_PLUGIN_RUNTIME_DIR"); root != "" {
		return root
	}
	return "/run/secrets/praxis-plugins/runtime"
}

func (s *Store) approved(c CallerIdentity, key, digest string) (PackageManifest, map[string]string, error) {
	if c.UserID == "" || !importID.MatchString(key) || !analyzerID.MatchString(c.TenantID) || len(digest) != 64 {
		return PackageManifest{}, nil, ErrForbidden
	}
	data, meta, err := s.DownloadEmployeePackage(c.TenantID, key, c.SubjectContext())
	if err != nil || digest != meta.PackageSHA256 {
		observability.LogBizEvent(context.Background(), nil, slog.LevelWarn, "praxis-plugins", "plugin.approval.denied", map[string]any{
			"tenant_id":  c.TenantID,
			"user_id":    c.UserID,
			"plugin_key": key,
			"stage":      "download_or_digest_mismatch",
		})
		return PackageManifest{}, nil, ErrForbidden
	}
	manifest, files, _, sum, err := ValidateAndExtractPackage(meta.Kind, data)
	if err != nil || sum != digest || manifest.Version != meta.Version || manifest.PluginKey != key {
		observability.LogBizEvent(context.Background(), nil, slog.LevelWarn, "praxis-plugins", "plugin.approval.denied", map[string]any{
			"tenant_id":  c.TenantID,
			"user_id":    c.UserID,
			"plugin_key": key,
			"stage":      "manifest_validation",
		})
		return PackageManifest{}, nil, ErrConflict
	}
	return manifest, files, nil
}

type boundHeaders struct{ headers http.Header }

func (h boundHeaders) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	for k, v := range h.headers {
		clone.Header[k] = v
	}
	return http.DefaultTransport.RoundTrip(clone)
}

// Outbound destinations, executables and credentials must be provisioned by
// the operator for exactly this tenant, plugin and reviewed ZIP digest.
func openMCP(ctx context.Context, tenant string, i installation, m *MCPConfig) (*mcp.ClientSession, []string, error) {
	var b runtimeBinding
	raw, err := os.ReadFile(filepath.Join(runtimeRoot(), tenant, i.Key, i.Digest+".json"))
	if err != nil || decodeImport(raw, &b) != nil || len(b.Tools) == 0 || m == nil {
		return nil, nil, errUnavailable
	}
	var transport mcp.Transport
	if m.URL != "" {
		if b.Endpoint != m.URL || b.Executable != "" {
			return nil, nil, errUnavailable
		}
		headers := http.Header{}
		for k, ref := range m.Headers {
			if b.Secrets[ref] == "" || !slices.Contains([]string{"Authorization", "X-Api-Key", "X-Auth-Token"}, http.CanonicalHeaderKey(k)) {
				return nil, nil, errUnavailable
			}
			headers.Set(k, b.Secrets[ref])
		}
		client := &http.Client{Transport: boundHeaders{headers}, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		transport = &mcp.StreamableClientTransport{Endpoint: b.Endpoint, HTTPClient: client, DisableStandaloneSSE: true, MaxRetries: -1}
	} else {
		if !filepath.IsAbs(b.Executable) || filepath.Base(b.Executable) != m.Command || b.Endpoint != "" {
			return nil, nil, errUnavailable
		}
		// Secrets are passed only as environment variables, never on a command line.
		for _, arg := range m.Args {
			if secretReference.MatchString(arg) {
				return nil, nil, errUnavailable
			}
		}
		cmd := exec.CommandContext(ctx, b.Executable, m.Args...)
		cmd.Env = []string{}
		for k, ref := range m.Env {
			if b.Secrets[ref] == "" {
				return nil, nil, errUnavailable
			}
			cmd.Env = append(cmd.Env, k+"="+b.Secrets[ref])
		}
		transport = &mcp.CommandTransport{Command: cmd, MaxLineLength: 1 << 20, TerminateDuration: time.Second}
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "praxis-plugins", Version: "1.0"}, nil).Connect(ctx, transport, nil)
	if err != nil {
		return nil, nil, errUnavailable
	}
	return session, b.Tools, nil
}

func (s *Store) discover(ctx context.Context, c CallerIdentity, i installation, m *MCPConfig) (*mcp.ClientSession, map[string]string, error) {
	session, allowed, err := openMCP(ctx, c.TenantID, i, m)
	if err != nil {
		return nil, nil, err
	}
	tools := map[string]string{}
	for t, err := range session.Tools(ctx, nil) {
		if err != nil || t == nil || len(tools) >= 128 {
			session.Close()
			return nil, nil, errUnavailable
		}
		if !importID.MatchString(t.Name) || !slices.Contains(allowed, t.Name) || len(m.Tools) > 0 && !slices.Contains(m.Tools, t.Name) || !s.EvaluateSubjectAccess(c.TenantID, i.Key, ActionUse, t.Name, c.SubjectContext()).Allowed {
			continue
		}
		raw, err := json.Marshal(t)
		if err != nil || tools[t.Name] != "" {
			session.Close()
			return nil, nil, ErrConflict
		}
		hash := sha256.Sum256(raw)
		tools[t.Name] = hex.EncodeToString(hash[:])
	}
	if len(tools) == 0 {
		session.Close()
		return nil, nil, ErrForbidden
	}
	return session, tools, nil
}

func (s *Store) install(ctx context.Context, c CallerIdentity, key, digest, requestID string) (installation, error) {
	manifest, files, err := s.approved(c, key, digest)
	if err != nil {
		return installation{}, err
	}
	i := installation{Key: key, Digest: digest, Version: manifest.Version, Kind: manifest.Kind, Tools: map[string]string{}}
	switch manifest.Kind {
	case KindMCP:
		session, tools, err := s.discover(ctx, c, i, manifest.Import.MCP)
		if err != nil {
			return installation{}, err
		}
		session.Close()
		i.Tools = tools
	case KindSkill:
		if strings.TrimSpace(files["SKILL.md"]) == "" {
			return installation{}, ErrInvalid
		}
	default:
		return installation{}, ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return installation{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO plugin_installations(tenant_id,user_id,plugin_key,package_sha256,tools_json) VALUES ($1,$2,$3,$4,$5) ON CONFLICT(tenant_id,user_id,plugin_key) DO UPDATE SET package_sha256=excluded.package_sha256,tools_json=excluded.tools_json`, c.TenantID, c.UserID, key, digest, marshalJSON(i.Tools, "{}"))
	if err != nil {
		return installation{}, err
	}
	if err = appendAuditTx(tx, c.TenantID, requestID, c.UserID, c.ActorService, "package.installed", key, i.Version, "succeeded", digest, time.Now().UnixMilli()); err != nil {
		return installation{}, err
	}
	return i, tx.Commit()
}

func (s *Store) invoke(ctx context.Context, c CallerIdentity, key string, call invocation) (string, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT tools_json FROM plugin_installations WHERE tenant_id=$1 AND user_id=$2 AND plugin_key=$3 AND package_sha256=$4`, c.TenantID, c.UserID, key, call.Digest).Scan(&raw); err != nil {
		return "", ErrForbidden
	}
	manifest, files, err := s.approved(c, key, call.Digest)
	if err != nil {
		return "", err
	}
	if manifest.Kind == KindSkill {
		if strings.TrimSpace(call.Input) == "" || call.Tool != "" || files["SKILL.md"] == "" {
			return "", ErrInvalid
		}
		return runSkill(ctx, c.TenantID, files["SKILL.md"], call.Input)
	}
	var installed map[string]string
	if manifest.Import == nil || manifest.Import.MCP == nil || json.Unmarshal([]byte(raw), &installed) != nil || installed[call.Tool] == "" {
		return "", ErrForbidden
	}
	session, current, err := s.discover(ctx, c, installation{Key: key, Digest: call.Digest}, manifest.Import.MCP)
	if err != nil {
		return "", err
	}
	defer session.Close()
	if current[call.Tool] != installed[call.Tool] {
		return "", ErrConflict
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: call.Tool, Arguments: call.Args})
	if err != nil || result.IsError {
		return "", errUnavailable
	}
	data, err := json.Marshal(result)
	if err != nil || len(data) > 1<<20 {
		return "", errUnavailable
	}
	return string(data), nil
}

func runSkill(ctx context.Context, tenant, skill, input string) (string, error) {
	gateway := NewGatewaySecurityAnalyzerFromEnv()
	gateway.RuntimeDir = filepath.Join(runtimeRoot(), "skills")
	rt, err := gateway.runtime(tenant)
	if err != nil {
		return "", errUnavailable
	}
	raw, _ := json.Marshal(map[string]any{"model": rt.Route, "messages": []map[string]string{{"role": "system", "content": skill}, {"role": "user", "content": input}}})
	req, err := gateway.request(ctx, rt, raw)
	if err != nil {
		return "", errUnavailable
	}
	res, err := gateway.HTTPClient.Do(req)
	if err != nil {
		return "", errUnavailable
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
	var output struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if err != nil || len(body) > 1<<20 || res.StatusCode != 200 || json.Unmarshal(body, &output) != nil || len(output.Choices) == 0 || len(bytes.TrimSpace([]byte(output.Choices[0].Message.Content))) == 0 {
		return "", errUnavailable
	}
	return output.Choices[0].Message.Content, nil
}

func (s *Store) serveInstallation(w http.ResponseWriter, r *http.Request, c CallerIdentity) {
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	key := r.PathValue("plugin_key")
	var call invocation
	body, err := io.ReadAll(io.LimitReader(r.Body, (64<<10)+1))
	if err != nil || len(body) > 64<<10 || decodeImport(body, &call) != nil || !importID.MatchString(key) {
		writeJSON(w, 400, map[string]string{"error": "无效的调用参数"})
		return
	}
	var value any
	if strings.HasSuffix(r.URL.Path, "/install") {
		if !importID.MatchString(call.Workspace) || !importID.MatchString(call.Runtime) {
			w.WriteHeader(400)
			return
		}
		var i installation
		i, err = s.install(ctx, c, key, call.Digest, requestIDFromRequest(r))
		if err == nil {
			var ticket string
			ticket, err = s.deliveries.issue(delivery{caller: c, key: key, digest: call.Digest, workspace: call.Workspace, runtime: call.Runtime})
			w.Header().Set("Cache-Control", "no-store")
			value = struct {
				installation
				Ticket string `json:"ticket"`
			}{i, ticket}
		}
	} else {
		var result string
		result, err = s.invoke(ctx, c, key, call)
		value = map[string]string{"result": result}
	}
	switch {
	case err == nil:
		writeJSON(w, 200, value)
	case errors.Is(err, ErrForbidden):
		writeJSON(w, 403, map[string]string{"error": "请检查版本是否已发布、已安装且本人拥有使用授权。"})
	case errors.Is(err, ErrConflict):
		writeJSON(w, 409, map[string]string{"error": "包或工具已变化，请重新核对并安装。"})
	case errors.Is(err, ErrInvalid):
		writeJSON(w, 400, map[string]string{"error": "仅支持 MCP 或根目录包含 SKILL.md 的独立技能，请检查输入。"})
	default:
		writeJSON(w, 503, map[string]string{"error": "运行服务不可用，请检查该版本的 MCP 运行配置、密钥引用或 Skill 模型连接。"})
	}
}

// workspaceCatalog is scoped to the person even when they also administer the tenant.
type workspaceEntry struct {
	TenantID    string   `json:"tenant_id"`
	PluginKey   string   `json:"plugin_key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Kind        string   `json:"kind"`
	Status      string   `json:"status"`
	Version     string   `json:"active_version"`
	Digest      string   `json:"package_sha256,omitempty"`
	Installed   bool     `json:"installed"`
	Update      bool     `json:"update_available,omitempty"`
	Tools       []string `json:"installed_tools,omitempty"`
}

func (s *Store) workspaceCatalog(ctx context.Context, c CallerIdentity, entries []CatalogEntry) ([]workspaceEntry, error) {
	policy := s.GetPolicy(c.TenantID)
	rules, err := s.ListAuthRules(c.TenantID, "")
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT plugin_key,package_sha256,tools_json FROM plugin_installations WHERE tenant_id=$1 AND user_id=$2", c.TenantID, c.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	installed := map[string]installation{}
	for rows.Next() {
		var i installation
		var raw string
		if err := rows.Scan(&i.Key, &i.Digest, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &i.Tools); err != nil {
			return nil, err
		}
		installed[i.Key] = i
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	out := make([]workspaceEntry, 0, len(entries))
	for _, e := range entries {
		if e.Status != StatusApproved || !EvaluateAccess(policy, &e, rules, c.SubjectContext(), ActionUse, "", now).Allowed {
			continue
		}
		item := workspaceEntry{TenantID: e.TenantID, PluginKey: e.PluginKey, Name: e.Name, Description: e.Description, Kind: e.Kind, Status: e.Status, Version: e.ActiveVersion, Digest: e.PackageSHA256}
		if i, ok := installed[e.PluginKey]; ok && item.Digest != "" {
			item.Installed = i.Digest == item.Digest
			item.Update = !item.Installed
			if item.Installed {
				for tool := range i.Tools {
					if EvaluateAccess(policy, &e, rules, c.SubjectContext(), ActionUse, tool, now).Allowed {
						item.Tools = append(item.Tools, tool)
					}
				}
				slices.Sort(item.Tools)
			}
		}
		out = append(out, item)
	}
	return out, nil
}
