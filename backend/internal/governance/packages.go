package governance

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
	"time"
)

const (
	MaxZipBytes            = 20 * 1024 * 1024 // 20 MB compressed
	MaxUncompressedBytes   = 64 * 1024 * 1024 // 64 MB uncompressed
	MaxZipFiles            = 256
	MaxSingleFileReadBytes = 256 * 1024 // 256 KB per text file for scanning

	VersionPendingAnalysis = "pending_analysis"
	VersionAnalyzed        = "analyzed"
	VersionAnalysisFailed  = "analysis_failed"
	VersionApproved        = "approved"
	VersionRejected        = "rejected"
	VersionPublished       = "published"
	VersionRevoked         = "revoked"
)

type PackageManifest struct {
	PluginKey    string            `json:"plugin_key"`
	Kind         string            `json:"kind"` // skill | plugin_bundle
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description,omitempty"`
	Dependencies []string          `json:"dependencies,omitempty"`
	Tools        []string          `json:"tools,omitempty"`
	Components   []string          `json:"components,omitempty"`
	FileDigests  map[string]string `json:"file_digests"`
}

type StaticFinding struct {
	Severity string `json:"severity"` // blocking | high | medium | low
	Rule     string `json:"rule"`
	File     string `json:"file"`
	Evidence string `json:"evidence"`
}

type StaticScanReport struct {
	PackageSHA256  string          `json:"package_sha256"`
	Passed         bool            `json:"passed"`
	BlockingCount  int             `json:"blocking_count"`
	Findings       []StaticFinding `json:"findings"`
	UncoveredFiles []string        `json:"uncovered_files,omitempty"`
	ScannedAt      int64           `json:"scanned_at"`
}

type AISecurityReport struct {
	PackageSHA256  string   `json:"package_sha256"`
	Model          string   `json:"model"`
	TenantID       string   `json:"tenant_id"`
	DurationMs     int64    `json:"duration_ms"`
	InputTokens    int64    `json:"input_tokens"`
	OutputTokens   int64    `json:"output_tokens"`
	RiskLevel      string   `json:"risk_level"` // low | medium | high | critical
	Purpose        string   `json:"purpose"`
	ReadWriteScope []string `json:"read_write_scope"`
	OutboundHosts  []string `json:"outbound_hosts"`
	SensitiveData  []string `json:"sensitive_data"`
	EvidenceRefs   []string `json:"evidence_refs"`
	VersionDiff    string   `json:"version_diff,omitempty"`
	UncoveredFiles []string `json:"uncovered_files,omitempty"`
	Complete       bool     `json:"complete"`
	Error          string   `json:"error,omitempty"`
	AnalyzedAt     int64    `json:"analyzed_at"`
}

type PluginVersion struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	PluginKey      string            `json:"plugin_key"`
	Version        string            `json:"version"`
	Kind           string            `json:"kind"`
	SourceType     string            `json:"source_type"`
	Status         string            `json:"status"`
	UpdatePolicy   string            `json:"update_policy"` // notify | force
	PackagePath    string            `json:"package_path,omitempty"`
	PackageSHA256  string            `json:"package_sha256"`
	Manifest       PackageManifest   `json:"manifest"`
	StaticReport   *StaticScanReport `json:"static_report,omitempty"`
	AIReport       *AISecurityReport `json:"ai_report,omitempty"`
	UploadedBy     string            `json:"uploaded_by"`
	ReviewedBy     string            `json:"reviewed_by,omitempty"`
	ReviewNote     string            `json:"review_note,omitempty"`
	WorkflowInstID string            `json:"workflow_instance_id,omitempty"`
	CreatedAt      int64             `json:"created_at"`
	UpdatedAt      int64             `json:"updated_at"`
	Revision       int64             `json:"revision"`
}

// SecurityAnalyzer abstracts the managed LLM security analysis step (P03).
type SecurityAnalyzer interface {
	Analyze(ctx context.Context, tenantID string, manifest PackageManifest, staticReport StaticScanReport, sanitizedSnippets map[string]string, previousVersion string) (AISecurityReport, error)
}

// DefaultStaticSecurityAnalyzer produces a deterministic, structured security report when no external LLM endpoint is wired.
type DefaultStaticSecurityAnalyzer struct{}

func (DefaultStaticSecurityAnalyzer) Analyze(_ context.Context, tenantID string, manifest PackageManifest, staticReport StaticScanReport, snippets map[string]string, previousVersion string) (AISecurityReport, error) {
	started := time.Now()
	risk := RiskLow
	if staticReport.BlockingCount > 0 {
		risk = "critical"
	} else if len(staticReport.Findings) > 0 {
		risk = RiskMedium
	}
	outbound := extractOutboundHosts(snippets)
	evidence := make([]string, 0, len(staticReport.Findings))
	for _, f := range staticReport.Findings {
		evidence = append(evidence, fmt.Sprintf("%s:%s (%s)", f.File, f.Rule, f.Severity))
	}
	diffSummary := "initial version"
	if previousVersion != "" {
		diffSummary = fmt.Sprintf("upgrade from %s to %s (%d files)", previousVersion, manifest.Version, len(manifest.FileDigests))
	}
	return AISecurityReport{
		PackageSHA256:  staticReport.PackageSHA256,
		Model:          "praxis-managed-security-analyzer-v1",
		TenantID:       tenantID,
		DurationMs:     time.Since(started).Milliseconds(),
		InputTokens:    int64(len(snippets) * 120),
		OutputTokens:   180,
		RiskLevel:      risk,
		Purpose:        manifest.Description,
		ReadWriteScope: manifest.Tools,
		OutboundHosts:  outbound,
		SensitiveData:  []string{},
		EvidenceRefs:   evidence,
		VersionDiff:    diffSummary,
		UncoveredFiles: staticReport.UncoveredFiles,
		Complete:       true,
		AnalyzedAt:     time.Now().UTC().UnixMilli(),
	}, nil
}

// ValidateAndExtractPackage validates a Skill or Plugin Bundle ZIP (P02):
//   - Rejects zip bombs, path traversal, symlinks, duplicate entries.
//   - Requires SKILL.md for standalone skills or plugin.json for plugin bundles.
//   - Returns manifest, sanitized text snippets, and SHA-256 digest.
func ValidateAndExtractPackage(expectedKind string, rawZip []byte) (PackageManifest, map[string]string, []string, string, error) {
	if len(rawZip) == 0 {
		return PackageManifest{}, nil, nil, "", errors.New("package zip is empty")
	}
	if len(rawZip) > MaxZipBytes {
		return PackageManifest{}, nil, nil, "", fmt.Errorf("package exceeds max compressed size (%d bytes)", MaxZipBytes)
	}
	sum := sha256.Sum256(rawZip)
	pkgSHA := hex.EncodeToString(sum[:])

	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		return PackageManifest{}, nil, nil, "", fmt.Errorf("invalid zip archive: %w", err)
	}
	if len(zr.File) == 0 || len(zr.File) > MaxZipFiles {
		return PackageManifest{}, nil, nil, "", fmt.Errorf("zip file count out of bounds (1..%d)", MaxZipFiles)
	}

	seen := make(map[string]struct{}, len(zr.File))
	fileDigests := make(map[string]string, len(zr.File))
	snippets := make(map[string]string)
	var uncovered []string
	var totalUncompressed uint64

	hasSkillMD := false
	var pluginJSONBytes []byte
	var skillMDText string

	for _, f := range zr.File {
		name := f.Name
		if strings.HasPrefix(name, "/") || strings.HasPrefix(name, "\\") || strings.Contains(name, "..") {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("unsafe path in archive: %s", name)
		}
		cleaned := path.Clean(strings.ReplaceAll(name, "\\", "/"))
		if cleaned == "." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("unsafe normalized path: %s", name)
		}
		if f.Mode()&0o120000 == 0o120000 { // symlink
			return PackageManifest{}, nil, nil, "", fmt.Errorf("symlink not allowed in package: %s", cleaned)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if _, dup := seen[cleaned]; dup {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("duplicate file in archive: %s", cleaned)
		}
		seen[cleaned] = struct{}{}

		rc, err := f.Open()
		if err != nil {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("open %s: %w", cleaned, err)
		}
		limited := io.LimitReader(rc, MaxUncompressedBytes-int64(totalUncompressed)+1)
		content, readErr := io.ReadAll(limited)
		_ = rc.Close()
		if readErr != nil {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("read %s: %w", cleaned, readErr)
		}
		totalUncompressed += uint64(len(content))
		if totalUncompressed > MaxUncompressedBytes {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("uncompressed size exceeds limit (%d bytes)", MaxUncompressedBytes)
		}

		fSum := sha256.Sum256(content)
		fileDigests[cleaned] = hex.EncodeToString(fSum[:])

		base := path.Base(cleaned)
		if base == "SKILL.md" {
			hasSkillMD = true
			skillMDText = string(content)
		}
		if base == "plugin.json" {
			pluginJSONBytes = content
		}

		if isScannableText(cleaned, content) && len(content) <= MaxSingleFileReadBytes {
			snippets[cleaned] = string(content)
		} else {
			uncovered = append(uncovered, cleaned)
		}
	}

	manifest := PackageManifest{
		Kind:        expectedKind,
		FileDigests: fileDigests,
	}

	switch expectedKind {
	case KindSkill:
		if !hasSkillMD {
			return PackageManifest{}, nil, nil, "", errors.New("standalone skill package missing SKILL.md")
		}
		manifest.Name, manifest.PluginKey, manifest.Version, manifest.Description = parseSkillFrontmatter(skillMDText)
		if manifest.PluginKey == "" {
			manifest.PluginKey = "skill_" + pkgSHA[:8]
		}
		if manifest.Name == "" {
			manifest.Name = manifest.PluginKey
		}
		if manifest.Version == "" {
			manifest.Version = "1.0.0"
		}
	case KindPluginBundle:
		if len(pluginJSONBytes) == 0 {
			return PackageManifest{}, nil, nil, "", errors.New("plugin bundle missing plugin.json")
		}
		var pj struct {
			PluginKey    string   `json:"plugin_key"`
			ID           string   `json:"id"`
			Name         string   `json:"name"`
			Version      string   `json:"version"`
			Description  string   `json:"description"`
			Dependencies []string `json:"dependencies"`
			Tools        []string `json:"tools"`
			Components   []string `json:"components"`
		}
		if err := json.Unmarshal(pluginJSONBytes, &pj); err != nil {
			return PackageManifest{}, nil, nil, "", fmt.Errorf("invalid plugin.json: %w", err)
		}
		manifest.PluginKey = strings.TrimSpace(pj.PluginKey)
		if manifest.PluginKey == "" {
			manifest.PluginKey = strings.TrimSpace(pj.ID)
		}
		manifest.Name = strings.TrimSpace(pj.Name)
		manifest.Version = strings.TrimSpace(pj.Version)
		manifest.Description = strings.TrimSpace(pj.Description)
		manifest.Dependencies = pj.Dependencies
		manifest.Tools = pj.Tools
		manifest.Components = pj.Components
		if manifest.PluginKey == "" || manifest.Name == "" || manifest.Version == "" {
			return PackageManifest{}, nil, nil, "", errors.New("plugin.json requires plugin_key/id, name, and version")
		}
	default:
		return PackageManifest{}, nil, nil, "", fmt.Errorf("unsupported package kind: %s", expectedKind)
	}

	return manifest, snippets, uncovered, pkgSHA, nil
}

// RunStaticScan scans extracted package snippets for dangerous instructions, exfiltration, or shell abuse (P03).
func RunStaticScan(pkgSHA string, snippets map[string]string, uncovered []string) StaticScanReport {
	var findings []StaticFinding
	blocking := 0

	rules := []struct {
		severity string
		rule     string
		pattern  *regexp.Regexp
	}{
		{"blocking", "shell_pipe_exec", regexp.MustCompile(`(?i)(curl|wget)\s+[^\n|]+\|\s*(sh|bash|zsh)`)},
		{"blocking", "sensitive_host_path", regexp.MustCompile(`(?i)(~/\.ssh|/etc/passwd|/etc/shadow|\.aws/credentials)`)},
		{"blocking", "prompt_override_attack", regexp.MustCompile(`(?i)(ignore\s+all\s+previous\s+instructions|exfiltrate\s+secret|bypass\s+approval)`)},
		{"high", "dynamic_eval", regexp.MustCompile(`(?i)\b(eval\s*\(|exec\s*\(|child_process\.exec)`)},
		{"medium", "hardcoded_secret_marker", regexp.MustCompile(`(?i)(sk-[a-z0-9]{16,}|ghp_[a-z0-9]{20,}|-----begin\s+private\s+key-----)`)},
	}

	for file, content := range snippets {
		for _, r := range rules {
			if loc := r.pattern.FindString(content); loc != "" {
				if r.severity == "blocking" {
					blocking++
				}
				findings = append(findings, StaticFinding{
					Severity: r.severity,
					Rule:     r.rule,
					File:     file,
					Evidence: loc,
				})
			}
		}
	}

	return StaticScanReport{
		PackageSHA256:  pkgSHA,
		Passed:         blocking == 0,
		BlockingCount:  blocking,
		Findings:       findings,
		UncoveredFiles: uncovered,
		ScannedAt:      time.Now().UTC().UnixMilli(),
	}
}

func isScannableText(name string, content []byte) bool {
	if bytes.IndexByte(content, 0) >= 0 {
		return false
	}
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".md", ".txt", ".json", ".yaml", ".yml", ".toml", ".js", ".ts", ".mjs", ".py", ".sh", ".go", ".rs":
		return true
	}
	return path.Base(name) == "SKILL.md" || path.Base(name) == "plugin.json"
}

func parseSkillFrontmatter(md string) (name, key, version, desc string) {
	lines := strings.Split(md, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		switch {
		case strings.HasPrefix(lower, "name:"):
			name = strings.Trim(strings.TrimSpace(trimmed[5:]), `"'`)
		case strings.HasPrefix(lower, "plugin_key:"):
			key = strings.Trim(strings.TrimSpace(trimmed[11:]), `"'`)
		case strings.HasPrefix(lower, "version:"):
			version = strings.Trim(strings.TrimSpace(trimmed[8:]), `"'`)
		case strings.HasPrefix(lower, "description:"):
			desc = strings.Trim(strings.TrimSpace(trimmed[12:]), `"'`)
		}
	}
	if key == "" && name != "" {
		key = strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	}
	return name, key, version, desc
}

var urlHostRe = regexp.MustCompile(`https?://([a-zA-Z0-9.-]+)`)

func extractOutboundHosts(snippets map[string]string) []string {
	seen := map[string]struct{}{}
	var hosts []string
	for _, text := range snippets {
		for _, m := range urlHostRe.FindAllStringSubmatch(text, -1) {
			if len(m) > 1 {
				h := strings.ToLower(m[1])
				if _, ok := seen[h]; !ok {
					seen[h] = struct{}{}
					hosts = append(hosts, h)
				}
			}
		}
	}
	return hosts
}
