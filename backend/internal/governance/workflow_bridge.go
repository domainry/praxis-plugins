package governance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type workflowCommand struct {
	Flow                                                     string
	Version                                                  int
	Tenant, Source, ID, Reviewer, Decision, Note, Nonce, Run string
	At, Revision                                             int64
	Tools                                                    []string
	Confirmed                                                bool
}
type workflowSource struct{ Key, Name, Metric, Result string }
type workflowItem struct {
	Source, ID, Applicant, ApplicantName, Manager, Title, Reason, Period string
	Created, Value, Revision                                             int64
	Details, Tools                                                       []string
	RequiresTools                                                        bool
}
type workflowBatch struct {
	Sources []workflowSource
	Items   []workflowItem
	Applied bool
}

// The private endpoint accepts only short-lived, service-specific signed
// commands. A retry is bound to the same immutable request and decision.
func workflowEndpoint(handle func(context.Context, workflowCommand) (workflowBatch, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("PRAXIS_WORKFLOW_KEY")
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		h := hmac.New(sha256.New, []byte(key))
		h.Write(raw)
		var q workflowCommand
		now := time.Now().Unix()
		if len(key) < 32 || r.Method != "POST" || err != nil || !hmac.Equal([]byte(hex.EncodeToString(h.Sum(nil))), []byte(r.Header.Get("X-Workflow-MAC"))) || json.Unmarshal(raw, &q) != nil || q.At < now-60 || q.At > now+60 || len(q.Nonce) != 32 || q.Tenant == "" || q.ID != "" && (q.Reviewer == "" || q.Run == "" || q.Decision != "approved" && q.Decision != "rejected") {
			w.WriteHeader(403)
			return
		}
		result, err := handle(r.Context(), q)
		if err != nil {
			w.WriteHeader(409)
			return
		}
		body, err := json.Marshal(result)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		h.Reset()
		h.Write([]byte(q.Nonce))
		h.Write(body)
		w.Header().Set("X-Workflow-MAC", hex.EncodeToString(h.Sum(nil)))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(body)
	}
}

func (s *Store) workflow(ctx context.Context, q workflowCommand) (workflowBatch, error) {
	const access = "plugins.access"
	const publish = "plugins.publish"
	b := workflowBatch{Sources: []workflowSource{{access, "插件接入", "申请能力数", "按审批确认的工具范围接入插件"}, {publish, "插件版本发布", "工具数", "复核扫描报告与版本后发布"}}}
	if q.ID != "" {
		var e error
		switch q.Source {
		case access:
			_, e = s.ReviewRequest(q.Tenant, q.Reviewer, "workflow", q.Run, q.ID, q.Decision, q.Note, q.Tools, q.Revision)
		case publish:
			_, e = s.applyPackageDecision(q.Tenant, q.Reviewer, "workflow", q.Run, q.ID, q.Decision, q.Note, q.Flow, q.Version)
		default:
			return b, ErrForbidden
		}
		b.Applied = e == nil
		return b, e
	}
	items, _, e := s.ListRequestsPaged(q.Tenant, "", "pending", 1, 0)
	if e != nil {
		return b, e
	}
	for _, r := range items {
		b.Items = append(b.Items, workflowItem{Source: access, ID: r.ID, Applicant: r.RequestedBy, Created: r.CreatedAt, Title: "插件接入 · " + r.Name, Reason: r.Justification, Details: []string{r.PluginKey, r.EndpointURL}, Value: int64(len(r.RequestedCapabilities)), RequiresTools: true, Tools: r.RequestedCapabilities, Revision: r.TargetRevision})
	}
	for page := 1; ; page++ {
		versions, total, e := s.ListPackageVersions(q.Tenant, "", VersionAnalyzed, page, 100)
		if e != nil {
			return b, e
		}
		for _, v := range versions {
			details := []string{v.PackageSHA256, "工具范围 · " + strings.Join(v.Manifest.Tools, "、")}
			if v.AIReport != nil {
				details = append(details, "风险等级 · "+v.AIReport.RiskLevel, v.AIReport.Purpose, "外联域名 · "+strings.Join(v.AIReport.OutboundHosts, "、"), "敏感数据 · "+strings.Join(v.AIReport.SensitiveData, "、"))
			}
			b.Items = append(b.Items, workflowItem{Source: publish, ID: v.ID, Applicant: v.UploadedBy, Created: v.UpdatedAt, Title: fmt.Sprintf("%s · %s", v.PluginKey, v.Version), Reason: "插件版本发布 · " + v.Manifest.Name, Details: details, Value: int64(len(v.Manifest.Tools))})
		}
		if page*100 >= total {
			break
		}
	}
	for i := range b.Items {
		v := &b.Items[i]
		if err := s.db.QueryRowContext(ctx, "SELECT manager,display_name FROM plugin_workflow_applicants WHERE tenant_id=$1 AND resource_id=$2", q.Tenant, v.ID).Scan(&v.Manager, &v.ApplicantName); err != nil {
			return b, err
		}
	}
	return b, nil
}
