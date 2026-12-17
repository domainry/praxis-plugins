package governance

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ImportSpec is part of the reviewed ZIP, so re-analysis and installation use the
// same immutable configuration. Credentials are never expanded into a package.
type ImportSpec struct {
	Market    string     `json:"market,omitempty"`
	PluginKey string     `json:"plugin_key"`
	Version   string     `json:"version"`
	Kind      string     `json:"kind"`
	SourceURL string     `json:"source_url,omitempty"`
	Ref       string     `json:"ref,omitempty"`
	Commit    string     `json:"commit,omitempty"`
	MCP       *MCPConfig `json:"mcp,omitempty"`
}
type MCPConfig struct {
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	URL     string            `json:"url,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Tools   []string          `json:"tools,omitempty"`
}

var (
	importID        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	commitID        = regexp.MustCompile(`^[a-f0-9]{40}$`)
	secretReference = regexp.MustCompile(`^secret://[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	credentialFlag  = regexp.MustCompile(`(?i)(?:token|password|passwd|api[-_]?key|secret|authorization|credential|private[-_]?key)`)
	invalidImport   = errors.New("invalid import metadata or MCP configuration")
)

func decodeImport(raw []byte, dst any) error {
	if len(raw) > 128<<10 {
		return invalidImport
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		return invalidImport
	}
	return nil
}

func cleanEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && len(raw) <= 2048 && !ContainsCredentialLikeText(raw)
}

func (spec ImportSpec) validate() error {
	if !importID.MatchString(spec.PluginKey) || !importID.MatchString(spec.Version) || RejectCredentials(spec.PluginKey, spec.Version, spec.Ref) != nil {
		return invalidImport
	}
	if spec.Market != "" && (spec.Kind != KindSkill || spec.SourceURL != "" || spec.Market != spec.PluginKey || market[spec.Market] == "" || spec.Version != "1.0.0") {
		return invalidImport
	}
	if spec.SourceURL != "" {
		if !cleanEndpoint(spec.SourceURL) || !importID.MatchString(spec.Ref) || !commitID.MatchString(spec.Commit) {
			return invalidImport
		}
	} else if spec.Ref != "" || spec.Commit != "" {
		return invalidImport
	}
	if spec.Kind == KindSkill && spec.MCP == nil {
		return nil
	}
	m := spec.MCP
	if spec.Kind != KindMCP || m == nil || len(m.Args) > 64 || len(m.Tools) > 128 || len(m.Env)+len(m.Headers) > 32 {
		return invalidImport
	}
	if m.URL != "" {
		if !cleanEndpoint(m.URL) || m.Command != "" || len(m.Args)+len(m.Env) != 0 {
			return invalidImport
		}
	} else if !importID.MatchString(m.Command) || len(m.Headers) != 0 || ContainsCredentialLikeText(m.Command) {
		return invalidImport
	}
	seen := map[string]bool{}
	for _, tool := range m.Tools {
		if !importID.MatchString(tool) || seen[tool] || ContainsCredentialLikeText(tool) {
			return invalidImport
		}
		seen[tool] = true
	}
	for _, refs := range []map[string]string{m.Env, m.Headers} {
		for name, ref := range refs {
			if !importID.MatchString(name) || !secretReference.MatchString(ref) || ContainsCredentialLikeText(ref) {
				return ErrCredentialInPayload
			}
		}
	}
	for _, arg := range m.Args {
		if len(arg) > 512 || strings.ContainsAny(arg, "\x00\r\n") || ContainsCredentialLikeText(arg) || credentialFlag.MatchString(arg) || strings.Contains(arg, "://") {
			return ErrCredentialInPayload
		}
	}
	return nil
}

func buildImport(spec ImportSpec, skill []byte) ([]byte, error) {
	if err := spec.validate(); err != nil {
		return nil, err
	}
	if (spec.Kind == KindSkill) != (len(skill) > 0) {
		return nil, invalidImport
	}
	raw, err := json.Marshal(spec)
	if err != nil || len(raw) > 128<<10 {
		return nil, invalidImport
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	add := func(name string, content []byte) error {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	}
	if err = add("praxis-import.json", raw); err != nil {
		return nil, err
	}
	if len(skill) > 0 {
		if err = add("SKILL.md", skill); err != nil {
			return nil, err
		}
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func readPublicFile(ctx context.Context, client *http.Client, location string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, invalidImport
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, invalidImport
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, invalidImport
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, (128<<10)+1))
	if err != nil || len(data) == 0 || len(data) > 128<<10 {
		return nil, invalidImport
	}
	return data, nil
}

func prepareImport(ctx context.Context, client *http.Client, raw []byte) (string, []byte, error) {
	var spec ImportSpec
	if decodeImport(raw, &spec) != nil || spec.Commit != "" || !importID.MatchString(spec.PluginKey) || !importID.MatchString(spec.Version) {
		return "", nil, invalidImport
	}
	var skill []byte
	if spec.Market != "" {
		skill = []byte(market[spec.Market])
	} else if spec.SourceURL != "" {
		u, err := url.Parse(spec.SourceURL)
		if err != nil || !cleanEndpoint(spec.SourceURL) || u.Host != "github.com" || !importID.MatchString(spec.Ref) || spec.MCP != nil || RejectCredentials(spec.Ref) != nil {
			return "", nil, invalidImport
		}
		parts := strings.Split(strings.TrimSuffix(strings.Trim(u.Path, "/"), ".git"), "/")
		if len(parts) != 2 || !importID.MatchString(parts[0]) || !importID.MatchString(parts[1]) {
			return "", nil, invalidImport
		}
		repo := strings.Join(parts, "/")
		data, err := readPublicFile(ctx, client, "https://api.github.com/repos/"+repo+"/commits/"+spec.Ref)
		var resolved struct {
			SHA string `json:"sha"`
		}
		if err != nil || json.Unmarshal(data, &resolved) != nil || !commitID.MatchString(resolved.SHA) {
			return "", nil, invalidImport
		}
		spec.Commit = resolved.SHA
		base := "https://raw.githubusercontent.com/" + repo + "/" + spec.Commit + "/"
		switch spec.Kind {
		case KindSkill:
			skill, err = readPublicFile(ctx, client, base+"SKILL.md")
			if err != nil || !utf8.Valid(skill) || ContainsCredentialLikeText(string(skill)) {
				return "", nil, invalidImport
			}
		case KindMCP:
			config, err := readPublicFile(ctx, client, base+"mcp.json")
			if err != nil {
				return "", nil, invalidImport
			}
			var wrapper struct {
				Servers map[string]*MCPConfig `json:"mcpServers"`
			}
			if decodeImport(config, &wrapper) != nil || len(wrapper.Servers) != 1 {
				return "", nil, invalidImport
			}
			for _, server := range wrapper.Servers {
				spec.MCP = server
			}
		default:
			return "", nil, invalidImport
		}
	} else if spec.Kind != KindMCP {
		return "", nil, invalidImport
	}
	blob, err := buildImport(spec, skill)
	return spec.Kind, blob, err
}

var market = map[string]string{
	"decision-notes":  "# 决策纪要\n从用户提交的会议记录中提取决策、依据、负责人、期限和未解决问题。未提及的字段标为待确认。不得虚构细节。",
	"release-summary": "# 发布说明\n将用户提交的变更记录整理为面向用户的发布说明。按功能、修复和已知限制分组，只采用记录中明确的信息。",
}
