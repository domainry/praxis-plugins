// Praxis Plugins Enterprise Governance — Unified Console Source Module (v0.2.2)
// Single entry: Security & Governance -> Plugin Management (/plugins)
// Uses host.request({ audience: "praxis-plugins", ... }) for trusted authenticated requests (A01).

const AUDIENCE = "praxis-plugins";
const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

const COPY = {
  "zh-CN": {
    title: "插件管理",
    desc: "统一管理企业 Skill、插件包、MCP 与 SaaS 连接器，集中处理待审申请、细粒度授权规则与审计记录。",
    tabAll: "全部插件",
    tabPending: "待我处理",
    tabSkill: "Skill",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "企业包与版本",
    tabWebTools: "联网工具",
    tabWorkflows: "审批工作流",
    tabAudit: "审计记录",
    policyBtn: "接入策略",
    previewBtn: "权限预览",
    approve: "批准",
    block: "禁用",
    reject: "驳回",
    savePolicy: "保存接入策略",
    close: "关闭",
    strictLabel: "启用严格白名单（仅允许已批准的插件与 Skill）",
    customMCPLabel: "允许普通成员自行接入外部自定义 MCP URL",
    oauthLabel: "SaaS 插件强制使用企业预配 OAuth 授权",
    emptyRequests: "当前没有待处理的接入申请。",
    emptyCatalog: "当前条件下没有插件记录。",
    emptyAudit: "暂无审计记录。",
    approved: "已发布",
    blocked: "已禁用",
    pending: "待审批",
    rejected: "已驳回",
    rowsPerPage: "每页行数",
    previous: "上一页",
    next: "下一页",
    pageSummary: (s, e, total) => `第 ${s}-${e} 条 · 共 ${total} 条`,
    pageNumber: (p, pages) => `第 ${p} / ${pages} 页`,
    rulesTitle: "授权规则（全员 / 组织 / 角色 / 员工）",
    addRule: "添加规则",
    deleteRule: "移除",
    previewTitle: "员工权限预览",
    previewRun: "执行判定",
    allowedToolsPrompt: "请输入明确允许调用的工具列表（逗号分隔，禁止留空或使用 *）：",
    rejectReasonPrompt: "请输入驳回原因（必填）：",
  },
  "en-US": {
    title: "Plugin Management",
    desc: "Unified governance for Skills, plugin bundles, MCP servers, and SaaS connectors with approvals, authorization rules, and audit.",
    tabAll: "All plugins",
    tabPending: "Pending review",
    tabSkill: "Skills",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "Packages & Versions",
    tabWebTools: "Web Tools",
    tabWorkflows: "Workflows",
    tabAudit: "Audit log",
    policyBtn: "Access policy",
    previewBtn: "Access preview",
    approve: "Approve",
    block: "Disable",
    reject: "Reject",
    savePolicy: "Save policy",
    close: "Close",
    strictLabel: "Enforce strict enterprise allowlist",
    customMCPLabel: "Allow non-admin members to connect custom MCP URLs",
    oauthLabel: "Require enterprise OAuth for SaaS connectors",
    emptyRequests: "No pending access requests.",
    emptyCatalog: "No plugin records match.",
    emptyAudit: "No audit records.",
    approved: "Published",
    blocked: "Disabled",
    pending: "Pending",
    rejected: "Rejected",
    rowsPerPage: "Rows per page",
    previous: "Previous",
    next: "Next",
    pageSummary: (s, e, total) => `${s}-${e} of ${total}`,
    pageNumber: (p, pages) => `Page ${p} / ${pages}`,
    rulesTitle: "Authorization rules (All / Org / Role / User)",
    addRule: "Add rule",
    deleteRule: "Remove",
    previewTitle: "Employee access preview",
    previewRun: "Evaluate",
    allowedToolsPrompt: "Enter explicit allowed tools (comma-separated, non-empty, no wildcard *):",
    rejectReasonPrompt: "Enter rejection reason (required):",
  },
  "ja-JP": {
    title: "プラグイン管理",
    desc: "Skill・プラグイン・MCP・SaaS を一元管理し、承認・認可ルール・監査ログを統制します。",
    tabAll: "すべて",
    tabPending: "承認待ち",
    tabSkill: "Skill",
    tabMCP: "MCP",
    tabSaaS: "SaaS",
    tabVersions: "企業パッケージ",
    tabWebTools: "Webツール",
    tabWorkflows: "ワークフロー",
    tabAudit: "監査ログ",
    policyBtn: "接続ポリシー",
    previewBtn: "権限プレビュー",
    approve: "承認",
    block: "無効化",
    reject: "却下",
    savePolicy: "ポリシーを保存",
    close: "閉じる",
    strictLabel: "厳格な企業許可リストを有効化",
    customMCPLabel: "一般メンバーによるカスタム MCP URL 接続を許可",
    oauthLabel: "SaaS プラグインに企業 OAuth を必須化",
    emptyRequests: "承認待ちの申請はありません。",
    emptyCatalog: "該当するプラグインがありません。",
    emptyAudit: "監査ログがありません。",
    approved: "公開中",
    blocked: "無効",
    pending: "承認待ち",
    rejected: "却下",
    rowsPerPage: "表示件数",
    previous: "前へ",
    next: "次へ",
    pageSummary: (s, e, total) => `${s}-${e} / ${total} 件`,
    pageNumber: (p, pages) => `${p} / ${pages} ページ`,
    rulesTitle: "認可ルール（全員 / 組織 / ロール / ユーザー）",
    addRule: "ルール追加",
    deleteRule: "削除",
    previewTitle: "従業員権限プレビュー",
    previewRun: "判定を実行",
    allowedToolsPrompt: "許可するツール名をカンマ区切りで入力してください（空欄・* 不可）：",
    rejectReasonPrompt: "却下理由を入力してください（必須）：",
  },
};

function tOf(host) {
  const loc = host && typeof host.locale === "string" ? host.locale : "zh-CN";
  return COPY[loc] || COPY["zh-CN"];
}

async function apiRequest(host, path, init) {
  let res;
  if (host && typeof host.request === "function") {
    res = await host.request({
      audience: AUDIENCE,
      path,
      init: {
        ...init,
        headers: {
          "Content-Type": "application/json",
          ...(init && init.headers ? init.headers : {}),
        },
      },
    });
  } else {
    res = await window.fetch(path, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(init && init.headers ? init.headers : {}),
      },
    });
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.message || data.error || `HTTP ${res.status}`);
  }
  return data;
}

function el(tag, attrs, ...children) {
  const node = document.createElement(tag);
  if (attrs) {
    for (const [k, v] of Object.entries(attrs)) {
      if (k === "style" && typeof v === "object") Object.assign(node.style, v);
      else if (k === "disabled" || k === "checked") node[k] = Boolean(v);
      else if (k.startsWith("on") && typeof v === "function") node.addEventListener(k.slice(2).toLowerCase(), v);
      else if (v !== undefined && v !== null) node.setAttribute(k, String(v));
    }
  }
  for (const ch of children) {
    if (ch === null || ch === undefined || ch === false) continue;
    node.append(typeof ch === "string" ? document.createTextNode(ch) : ch);
  }
  return node;
}

function statusPill(status, t) {
  const map = {
    approved: { bg: "#ecfdf5", fg: "#047857", label: t.approved },
    blocked: { bg: "#fef2f2", fg: "#b91c1c", label: t.blocked },
    pending: { bg: "#fffbeb", fg: "#b45309", label: t.pending },
    pending_review: { bg: "#fffbeb", fg: "#b45309", label: t.pending },
    rejected: { bg: "#fef2f2", fg: "#b91c1c", label: t.rejected },
  };
  const cfg = map[status] || { bg: "#f1f5f9", fg: "#334155", label: status };
  return el("span", {
    style: {
      display: "inline-flex", alignItems: "center", padding: "2px 8px",
      borderRadius: "999px", fontSize: "12px", fontWeight: "600",
      background: cfg.bg, color: cfg.fg,
    },
  }, cfg.label);
}

function renderPagination({ total, page, pageSize, t, onPageChange, onPageSizeChange }) {
  if (total === 0 && page === 1) return null;
  const pages = Math.max(1, Math.ceil(total / pageSize));
  const cur = Math.min(Math.max(1, page), pages);
  const start = total === 0 ? 0 : (cur - 1) * pageSize + 1;
  const end = Math.min(total, cur * pageSize);

  const sel = el("select", {
    style: { padding: "4px 8px", borderRadius: "6px", border: "1px solid #cbd5e1", background: "#fff", fontSize: "12px" },
    onChange: (e) => onPageSizeChange(Number(e.target.value)),
  }, ...PAGE_SIZE_OPTIONS.map((sz) => el("option", { value: String(sz) }, String(sz))));
  sel.value = String(pageSize);

  const btn = (label, disabled, onClick) => el("button", {
    type: "button",
    disabled,
    onClick,
    style: {
      padding: "4px 10px", borderRadius: "6px", border: "1px solid #cbd5e1",
      background: disabled ? "#f8fafc" : "#fff", color: disabled ? "#94a3b8" : "#0f172a",
      fontSize: "12px", cursor: disabled ? "not-allowed" : "pointer",
    },
  }, label);

  return el("div", {
    style: {
      display: "flex", alignItems: "center", justifyContent: "space-between", flexWrap: "wrap",
      gap: "12px", padding: "12px 16px", borderTop: "1px solid #e2e8f0", fontSize: "12px", color: "#64748b",
    },
  },
    el("span", null, t.pageSummary(start, end, total)),
    el("div", { style: { display: "flex", alignItems: "center", gap: "8px" } },
      el("span", null, t.rowsPerPage),
      sel,
      btn(t.previous, cur <= 1, () => onPageChange(cur - 1)),
      el("span", null, t.pageNumber(cur, pages)),
      btn(t.next, cur >= pages, () => onPageChange(cur + 1)),
    ),
  );
}

export function mountPraxisPluginsModule(container, host) {
  const t = tOf(host);
  let activeTab = "all"; // all | pending | skill | mcp | saas | audit
  let page = 1;
  let pageSize = 20;
  let search = "";
  let selectedPlugin = null;
  let showPolicy = false;
  let showPreview = false;
  let showQuickImport = false;
  let quickImportText = "";
  let errorMsg = "";

  async function render() {
    container.textContent = "";
    const root = el("main", { style: { display: "flex", flexDirection: "column", gap: "16px", padding: "4px 0" } });

    // Full-width page header
    const header = el("header", {
      style: { display: "flex", alignItems: "flex-start", justifyContent: "space-between", gap: "16px", flexWrap: "wrap" },
    },
      el("div", { className: "praxis-title" },
        el("h1", { style: { margin: "0", fontSize: "22px", fontWeight: "700", color: "#0f172a" } }, t.title),
        el("praxis-tip", { label: t.title, text: t.desc }),
      ),
      el("div", { style: { display: "flex", gap: "8px" } },
        el("button", {
          type: "button",
          onClick: () => { showQuickImport = !showQuickImport; showPreview = false; showPolicy = false; void render(); },
          style: { padding: "8px 14px", borderRadius: "8px", border: "1px solid #cbd5e1", background: showQuickImport ? "#eff6ff" : "#fff", color: "#0f172a", fontSize: "13px", fontWeight: "500", cursor: "pointer" },
        }, "快捷导入 MCP / Skill"),
        el("button", {
          type: "button",
          onClick: () => { showPreview = !showPreview; showPolicy = false; showQuickImport = false; void render(); },
          style: { padding: "8px 14px", borderRadius: "8px", border: "1px solid #cbd5e1", background: showPreview ? "#eff6ff" : "#fff", color: "#0f172a", fontSize: "13px", fontWeight: "500", cursor: "pointer" },
        }, t.previewBtn),
        el("button", {
          type: "button",
          onClick: () => { showPolicy = !showPolicy; showPreview = false; showQuickImport = false; void render(); },
          style: { padding: "8px 14px", borderRadius: "8px", border: "1px solid #2563eb", background: "#2563eb", color: "#fff", fontSize: "13px", fontWeight: "500", cursor: "pointer" },
        }, t.policyBtn),
      ),
    );
    root.append(header);

    if (errorMsg) {
      root.append(el("div", {
        role: "alert",
        style: { padding: "10px 14px", borderRadius: "8px", background: "#fef2f2", border: "1px solid #fecaca", color: "#b91c1c", fontSize: "13px" },
      }, errorMsg));
    }

    if (showQuickImport) {
      const importPanel = el("section", { style: { background: "#fff", border: "1px solid #e2e8f0", borderRadius: "12px", padding: "16px", display: "flex", flexDirection: "column", gap: "10px" } },
        el("strong", { style: { fontSize: "14px" } }, "快捷导入 MCP Server / Skill"),
        el("small", { style: { color: "#64748b", fontSize: "12px" } }, "粘贴标准 mcpServers JSON 配置或 Git 仓库 URL，自动解析并注册到企业目录。"),
        el("textarea", {
          rows: 5,
          value: quickImportText,
          placeholder: '{"mcpServers": {"github": {"command": "npx", "args": ["-y", "@modelcontextprotocol/server-github"]}}}\n或直接粘贴 https://github.com/org/my-mcp-server',
          onInput: (e) => { quickImportText = e.target.value; },
          style: { width: "100%", padding: "10px", borderRadius: "8px", border: "1px solid #cbd5e1", fontFamily: "monospace", fontSize: "12.5px", boxSizing: "border-box" },
        }),
        el("div", { style: { display: "flex", gap: "8px" } },
          el("button", {
            type: "button",
            onClick: async () => {
              const raw = quickImportText.trim();
              if (!raw) return;
              try {
                errorMsg = "";
                const itemsToImport = [];
                if (raw.startsWith("{")) {
                  const parsed = JSON.parse(raw);
                  const servers = parsed.mcpServers || parsed;
                  for (const [k, cfg] of Object.entries(servers)) {
                    const key = k.toLowerCase().replace(/[^a-z0-9._-]+/g, "-");
                    itemsToImport.push({ plugin_key: key, name: k, kind: "mcp", description: `Imported MCP: ${cfg?.command || cfg?.url || k}`, enabled: true, default_grant: false, source_url: cfg?.url || "" });
                  }
                } else {
                  const clean = raw.replace(/\.git$/, "").replace(/\/+$/, "");
                  const seg = clean.split("/").pop() || `plugin-${Date.now().toString(36)}`;
                  const key = seg.toLowerCase().replace(/[^a-z0-9._-]+/g, "-");
                  itemsToImport.push({ plugin_key: key, name: seg, kind: "skill", description: `Imported from ${raw}`, enabled: true, default_grant: false, source_url: raw });
                }
                for (const item of itemsToImport) {
                  await apiRequest(host, `/api/plugins-management/v1/catalog/${encodeURIComponent(item.plugin_key)}`, {
                    method: "PUT",
                    body: JSON.stringify(item),
                  });
                }
                quickImportText = "";
                showQuickImport = false;
                void render();
              } catch (e) {
                errorMsg = `导入失败: ${e.message}`;
                void render();
              }
            },
            style: { padding: "7px 14px", borderRadius: "8px", border: "none", background: "#2563eb", color: "#fff", fontSize: "13px", fontWeight: "500", cursor: "pointer" },
          }, "解析并导入"),
          el("button", {
            type: "button",
            onClick: () => { showQuickImport = false; void render(); },
            style: { padding: "7px 14px", borderRadius: "8px", border: "1px solid #cbd5e1", background: "#fff", color: "#334155", fontSize: "13px", cursor: "pointer" },
          }, "取消"),
        ),
      );
      root.append(importPanel);
    }

    // Inline Policy Panel
    if (showPolicy) {
      const policy = await apiRequest(host, "/api/plugins-management/v1/policy").catch((e) => { errorMsg = e.message; return null; });
      if (policy) {
        let draft = { ...policy };
        const panel = el("section", { style: { background: "#fff", border: "1px solid #e2e8f0", borderRadius: "12px", padding: "16px", display: "flex", flexDirection: "column", gap: "10px" } },
          el("strong", { style: { fontSize: "14px" } }, t.policyBtn),
          el("label", { style: { display: "flex", alignItems: "center", gap: "8px", fontSize: "13px" } },
            el("input", { type: "checkbox", checked: draft.strict_allowlist, onChange: (e) => { draft.strict_allowlist = e.target.checked; } }),
            t.strictLabel,
          ),
          el("label", { style: { display: "flex", alignItems: "center", gap: "8px", fontSize: "13px" } },
            el("input", { type: "checkbox", checked: draft.allow_member_custom_mcp, onChange: (e) => { draft.allow_member_custom_mcp = e.target.checked; } }),
            t.customMCPLabel,
          ),
          el("label", { style: { display: "flex", alignItems: "center", gap: "8px", fontSize: "13px" } },
            el("input", { type: "checkbox", checked: draft.require_oauth_for_saas, onChange: (e) => { draft.require_oauth_for_saas = e.target.checked; } }),
            t.oauthLabel,
          ),
          el("div", { style: { display: "flex", gap: "8px", marginTop: "4px" } },
            el("button", {
              type: "button",
              onClick: async () => {
                try {
                  errorMsg = "";
                  await apiRequest(host, "/api/plugins-management/v1/policy", { method: "PUT", body: JSON.stringify(draft) });
                  showPolicy = false;
                  void render();
                } catch (e) { errorMsg = e.message; void render(); }
              },
              style: { padding: "6px 14px", borderRadius: "8px", border: "0", background: "#2563eb", color: "#fff", fontSize: "13px", cursor: "pointer" },
            }, t.savePolicy),
            el("button", {
              type: "button",
              onClick: () => { showPolicy = false; void render(); },
              style: { padding: "6px 14px", borderRadius: "8px", border: "1px solid #cbd5e1", background: "#fff", fontSize: "13px", cursor: "pointer" },
            }, t.close),
          ),
        );
        root.append(panel);
      }
    }

    // Inline Employee Permission Preview Panel (A02)
    if (showPreview) {
      let userId = "";
      let orgIds = "";
      let roles = "";
      let pluginKey = "";
      let action = "use";
      let toolName = "";
      const resultBox = el("pre", { style: { margin: "8px 0 0", padding: "10px", background: "#f8fafc", borderRadius: "8px", fontSize: "12px", overflowX: "auto" } }, "");
      const inputStyle = { padding: "6px 10px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "13px" };
      const previewPanel = el("section", { style: { background: "#fff", border: "1px solid #e2e8f0", borderRadius: "12px", padding: "16px", display: "flex", flexDirection: "column", gap: "10px" } },
        el("strong", { style: { fontSize: "14px" } }, t.previewTitle),
        el("div", { style: { display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(160px, 1fr))", gap: "8px" } },
          el("input", { placeholder: "User ID", style: inputStyle, onInput: (e) => { userId = e.target.value; } }),
          el("input", { placeholder: "Org IDs (csv)", style: inputStyle, onInput: (e) => { orgIds = e.target.value; } }),
          el("input", { placeholder: "Roles (csv)", style: inputStyle, onInput: (e) => { roles = e.target.value; } }),
          el("input", { placeholder: "Plugin key (optional)", style: inputStyle, onInput: (e) => { pluginKey = e.target.value; } }),
          el("select", { style: inputStyle, onChange: (e) => { action = e.target.value; } },
            el("option", { value: "use" }, "use"),
            el("option", { value: "auto_invoke" }, "auto_invoke"),
            el("option", { value: "read" }, "read"),
            el("option", { value: "write" }, "write"),
          ),
          el("input", { placeholder: "Tool name (optional)", style: inputStyle, onInput: (e) => { toolName = e.target.value; } }),
        ),
        el("div", { style: { display: "flex", gap: "8px" } },
          el("button", {
            type: "button",
            onClick: async () => {
              try {
                const res = await apiRequest(host, "/api/plugins-management/v1/authorization/preview", {
                  method: "POST",
                  body: JSON.stringify({
                    user_id: userId.trim(),
                    org_ids: orgIds.split(",").map((s) => s.trim()).filter(Boolean),
                    roles: roles.split(",").map((s) => s.trim()).filter(Boolean),
                    plugin_key: pluginKey.trim(),
                    action,
                    tool_name: toolName.trim(),
                  }),
                });
                resultBox.textContent = JSON.stringify(res, null, 2);
              } catch (e) { resultBox.textContent = e.message; }
            },
            style: { padding: "6px 14px", borderRadius: "8px", border: "0", background: "#2563eb", color: "#fff", fontSize: "13px", cursor: "pointer" },
          }, t.previewRun),
          el("button", {
            type: "button",
            onClick: () => { showPreview = false; void render(); },
            style: { padding: "6px 14px", borderRadius: "8px", border: "1px solid #cbd5e1", background: "#fff", fontSize: "13px", cursor: "pointer" },
          }, t.close),
        ),
        resultBox,
      );
      root.append(previewPanel);
    }

    // Tabs + Search bar
    const tabs = [
      ["all", t.tabAll],
      ["pending", t.tabPending],
      ["versions", t.tabVersions],
      ["skill", t.tabSkill],
      ["mcp", t.tabMCP],
      ["saas", t.tabSaaS],
      ["webtools", t.tabWebTools],
      ["workflows", t.tabWorkflows],
      ["audit", t.tabAudit],
    ];
    const bar = el("div", { style: { display: "flex", alignItems: "center", justifyContent: "space-between", gap: "12px", flexWrap: "wrap" } },
      el("div", { style: { display: "flex", gap: "6px", flexWrap: "wrap" } },
        ...tabs.map(([key, label]) => el("button", {
          type: "button",
          onClick: () => { activeTab = key; page = 1; selectedPlugin = null; void render(); },
          style: {
            padding: "6px 12px", borderRadius: "8px", border: "1px solid " + (activeTab === key ? "#2563eb" : "#e2e8f0"),
            background: activeTab === key ? "#eff6ff" : "#fff", color: activeTab === key ? "#1d4ed8" : "#334155",
            fontSize: "13px", fontWeight: activeTab === key ? "600" : "500", cursor: "pointer",
          },
        }, label)),
      ),
      activeTab !== "pending" && activeTab !== "audit" ? el("input", {
        type: "search",
        value: search,
        placeholder: "搜索名称或标识…",
        onChange: (e) => { search = e.target.value; page = 1; void render(); },
        style: { padding: "6px 12px", borderRadius: "8px", border: "1px solid #cbd5e1", fontSize: "13px", minWidth: "220px" },
      }) : null,
    );
    root.append(bar);

    // Main Card + Optional Inspector
    const card = el("section", {
      style: { background: "#fff", border: "1px solid #e2e8f0", borderRadius: "12px", overflow: "hidden" },
    });

    try {
      if (activeTab === "versions") {
        // P02/P03/P04/P05: Enterprise Package Upload + Security Reports + Admin Approval
        let uploadKind = "skill";
        let updatePolicy = "notify";
        const fileInput = el("input", { type: "file", accept: ".zip" });
        const uploadBar = el("div", { style: { display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap", padding: "14px 16px", borderBottom: "1px solid #e2e8f0", background: "#f8fafc" } },
          el("select", { style: { padding: "6px 8px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "13px" }, onChange: (e) => { uploadKind = e.target.value; } },
            el("option", { value: "skill" }, "独立 Skill ZIP (SKILL.md)"),
            el("option", { value: "plugin_bundle" }, "插件包 ZIP (plugin.json)"),
          ),
          el("select", { style: { padding: "6px 8px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "13px" }, onChange: (e) => { updatePolicy = e.target.value; } },
            el("option", { value: "notify" }, "提醒更新 (notify)"),
            el("option", { value: "force" }, "强制更新 (force)"),
          ),
          fileInput,
          el("button", {
            type: "button",
            onClick: async () => {
              const file = fileInput.files && fileInput.files[0];
              if (!file) { errorMsg = "请先选择 ZIP 包文件"; void render(); return; }
              try {
                errorMsg = "";
                const bytes = await file.arrayBuffer();
                const res = host && typeof host.request === "function"
                  ? await host.request({ audience: AUDIENCE, path: `/api/plugins-management/v1/packages/upload?kind=${uploadKind}&update_policy=${updatePolicy}`, init: { method: "POST", headers: { "Content-Type": "application/zip" }, body: bytes } })
                  : await window.fetch(`/api/plugins-management/v1/packages/upload?kind=${uploadKind}&update_policy=${updatePolicy}`, { method: "POST", headers: { "Content-Type": "application/zip" }, body: bytes });
                if (!res.ok) { const d = await res.json().catch(() => ({})); throw new Error(d.error || `HTTP ${res.status}`); }
                void render();
              } catch (e) { errorMsg = e.message; void render(); }
            },
            style: { padding: "6px 14px", borderRadius: "8px", border: "0", background: "#2563eb", color: "#fff", fontSize: "13px", cursor: "pointer" },
          }, "上传候选包"),
        );
        card.append(uploadBar);
        const vData = await apiRequest(host, "/api/plugins-management/v1/packages/versions");
        const vItems = vData.items || [];
        if (vItems.length === 0) {
          card.append(el("div", { style: { padding: "28px", textAlign: "center", color: "#64748b", fontSize: "13px" } }, "暂无企业上传的候选包版本。"));
        } else {
          card.append(el("table", { style: { width: "100%", borderCollapse: "collapse", fontSize: "13px" } },
            el("thead", null, el("tr", { style: { background: "#f8fafc", borderBottom: "1px solid #e2e8f0", textAlign: "left" } },
              el("th", { style: { padding: "10px 14px" } }, "包标识 / 版本"),
              el("th", { style: { padding: "10px 14px" } }, "类型"),
              el("th", { style: { padding: "10px 14px" } }, "状态"),
              el("th", { style: { padding: "10px 14px" } }, "安全分析摘要"),
              el("th", { style: { padding: "10px 14px", textAlign: "right" } }, "操作"),
            )),
            el("tbody", null, ...vItems.map((v) => el("tr", { style: { borderBottom: "1px solid #f1f5f9" } },
              el("td", { style: { padding: "10px 14px" } }, el("strong", null, `${v.plugin_key} v${v.version}`), el("div", { style: { fontSize: "11px", color: "#64748b" } }, `SHA256: ${(v.package_sha256 || "").slice(0, 12)}… · 上传人: ${v.uploaded_by}`)),
              el("td", { style: { padding: "10px 14px" } }, v.kind),
              el("td", { style: { padding: "10px 14px" } }, statusPill(v.status, t)),
              el("td", { style: { padding: "10px 14px", fontSize: "12px", color: "#475569" } },
                v.ai_report ? `风险: ${v.ai_report.risk_level || "-"} · 静态阻断: ${v.static_report?.blocking_count || 0} · 模型: ${v.ai_report.model || "-"}` : "尚未分析"),
              el("td", { style: { padding: "10px 14px", textAlign: "right", whiteSpace: "nowrap" } },
                (v.status === "pending_analysis" || v.status === "analysis_failed") ? el("button", {
                  type: "button",
                  onClick: async () => { try { errorMsg = ""; await apiRequest(host, `/api/plugins-management/v1/packages/${encodeURIComponent(v.id)}/analyze`, { method: "POST" }); void render(); } catch (e) { errorMsg = e.message; void render(); } },
                  style: { marginRight: "8px", border: "0", background: "transparent", color: "#2563eb", cursor: "pointer" },
                }, "执行安全分析") : null,
                v.status === "analyzed" ? el("button", {
                  type: "button",
                  onClick: async () => { try { errorMsg = ""; await apiRequest(host, `/api/plugins-management/v1/packages/${encodeURIComponent(v.id)}/review`, { method: "POST", body: JSON.stringify({ decision: "approved", review_note: "approved in console" }) }); void render(); } catch (e) { errorMsg = e.message; void render(); } },
                  style: { marginRight: "8px", border: "0", background: "transparent", color: "#047857", fontWeight: "600", cursor: "pointer" },
                }, "批准发布") : null,
                v.status === "analyzed" ? el("button", {
                  type: "button",
                  onClick: async () => { const note = window.prompt(t.rejectReasonPrompt, ""); if (!note) return; try { errorMsg = ""; await apiRequest(host, `/api/plugins-management/v1/packages/${encodeURIComponent(v.id)}/review`, { method: "POST", body: JSON.stringify({ decision: "rejected", review_note: note }) }); void render(); } catch (e) { errorMsg = e.message; void render(); } },
                  style: { marginRight: "8px", border: "0", background: "transparent", color: "#dc2626", cursor: "pointer" },
                }, "驳回") : null,
                v.status === "published" ? el("button", {
                  type: "button",
                  onClick: async () => { try { errorMsg = ""; await apiRequest(host, `/api/plugins-management/v1/packages/${encodeURIComponent(v.plugin_key)}/revoke`, { method: "POST", body: JSON.stringify({ reason: "emergency revoke from console" }) }); void render(); } catch (e) { errorMsg = e.message; void render(); } },
                  style: { border: "0", background: "transparent", color: "#dc2626", cursor: "pointer" },
                }, "紧急停用") : null,
              ),
            ))),
          ));
        }
      } else if (activeTab === "webtools") {
        // W01: Managed Enterprise Web Tools (web_search & web_fetch)
        const wt = await apiRequest(host, "/api/plugins-management/v1/web-tools");
        let draft = { ...wt, allowed_domains: wt.allowed_domains || [], blocked_domains: wt.blocked_domains || [] };
        const inp = { padding: "6px 10px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "13px" };
        card.append(el("div", { style: { padding: "16px", display: "flex", flexDirection: "column", gap: "12px" } },
          el("strong", null, "企业受管联网工具配置（Web Search & Web Fetch）"),
          el("div", { style: { display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))", gap: "10px" } },
            el("label", { style: { display: "flex", flexDirection: "column", gap: "4px", fontSize: "12px" } }, "搜索引擎提供商",
              el("input", { value: draft.provider || "tavily", style: inp, onInput: (e) => { draft.provider = e.target.value; } })),
            el("label", { style: { display: "flex", flexDirection: "column", gap: "4px", fontSize: "12px" } }, "Secret 凭据引用 ID（禁填明文 Key）",
              el("input", { value: draft.credential_secret_id || "", style: inp, onInput: (e) => { draft.credential_secret_id = e.target.value; } })),
            el("label", { style: { display: "flex", flexDirection: "column", gap: "4px", fontSize: "12px" } }, "允许域名白名单（逗号分隔）",
              el("input", { value: draft.allowed_domains.join(","), style: inp, onInput: (e) => { draft.allowed_domains = e.target.value.split(",").map((s) => s.trim()).filter(Boolean); } })),
            el("label", { style: { display: "flex", flexDirection: "column", gap: "4px", fontSize: "12px" } }, "禁止域名黑名单（逗号分隔）",
              el("input", { value: draft.blocked_domains.join(","), style: inp, onInput: (e) => { draft.blocked_domains = e.target.value.split(",").map((s) => s.trim()).filter(Boolean); } })),
          ),
          el("div", { style: { display: "flex", gap: "16px", fontSize: "13px" } },
            el("label", { style: { display: "flex", alignItems: "center", gap: "6px" } }, el("input", { type: "checkbox", checked: Boolean(draft.search_enabled), onChange: (e) => { draft.search_enabled = e.target.checked; } }), "启用联网搜索 (web_search)"),
            el("label", { style: { display: "flex", alignItems: "center", gap: "6px" } }, el("input", { type: "checkbox", checked: Boolean(draft.fetch_enabled), onChange: (e) => { draft.fetch_enabled = e.target.checked; } }), "启用网页正文抓取 (web_fetch)"),
          ),
          el("div", null, el("button", {
            type: "button",
            onClick: async () => { try { errorMsg = ""; await apiRequest(host, "/api/plugins-management/v1/web-tools", { method: "PUT", body: JSON.stringify(draft) }); void render(); } catch (e) { errorMsg = e.message; void render(); } },
            style: { padding: "8px 16px", borderRadius: "8px", border: "0", background: "#2563eb", color: "#fff", fontSize: "13px", cursor: "pointer" },
          }, "保存联网工具配置")),
        ));
      } else if (activeTab === "workflows") {
        // F01/F02: Versioned Approval Workflow Definition
        const wf = await apiRequest(host, "/api/plugins-management/v1/workflows/definitions?business_type=plugin_publish");
        let rolesStr = (wf.approver_roles || []).join(",");
        let forbidSelf = wf.forbid_self !== false;
        card.append(el("div", { style: { padding: "16px", display: "flex", flexDirection: "column", gap: "12px" } },
          el("strong", null, `当前生效工作流：${wf.business_type} · v${wf.version} (${wf.status})`),
          el("div", { style: { fontSize: "13px", color: "#475569" } }, "节点流转：" + (wf.nodes || []).map((n) => n.label).join(" → ")),
          el("label", { style: { display: "flex", flexDirection: "column", gap: "4px", fontSize: "12px", maxWidth: "420px" } }, "审批人角色（逗号分隔，必填）",
            el("input", { value: rolesStr, style: { padding: "6px 10px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "13px" }, onInput: (e) => { rolesStr = e.target.value; } })),
          el("label", { style: { display: "flex", alignItems: "center", gap: "6px", fontSize: "13px" } },
            el("input", { type: "checkbox", checked: forbidSelf, onChange: (e) => { forbidSelf = e.target.checked; } }), "禁止上传者/申请人自批"),
          el("div", null, el("button", {
            type: "button",
            onClick: async () => {
              try {
                errorMsg = "";
                const draft = await apiRequest(host, "/api/plugins-management/v1/workflows/definitions", {
                  method: "POST",
                  body: JSON.stringify({ business_type: "plugin_publish", nodes: wf.nodes, approver_roles: rolesStr.split(",").map((s) => s.trim()).filter(Boolean), forbid_self: forbidSelf }),
                });
                await apiRequest(host, `/api/plugins-management/v1/workflows/definitions/${encodeURIComponent(draft.id)}/publish`, { method: "POST" });
                void render();
              } catch (e) { errorMsg = e.message; void render(); }
            },
            style: { padding: "8px 16px", borderRadius: "8px", border: "0", background: "#2563eb", color: "#fff", fontSize: "13px", cursor: "pointer" },
          }, "保存并发布新版本")),
        ));
      } else if (activeTab === "pending") {
        const data = await apiRequest(host, `/api/plugins-management/v1/requests?status=pending&page=${page}&page_size=${pageSize}`);
        const items = data.items || [];
        if (items.length === 0) {
          card.append(el("div", { style: { padding: "32px", textAlign: "center", color: "#64748b", fontSize: "13px" } }, t.emptyRequests));
        } else {
          const table = el("table", { style: { width: "100%", borderCollapse: "collapse", fontSize: "13px" } },
            el("thead", null, el("tr", { style: { background: "#f8fafc", borderBottom: "1px solid #e2e8f0", textAlign: "left" } },
              el("th", { style: { padding: "10px 14px" } }, "插件"),
              el("th", { style: { padding: "10px 14px" } }, "申请人"),
              el("th", { style: { padding: "10px 14px" } }, "业务用途"),
              el("th", { style: { padding: "10px 14px" } }, "状态"),
              el("th", { style: { padding: "10px 14px", textAlign: "right" } }, "操作"),
            )),
            el("tbody", null, ...items.map((req) => el("tr", { style: { borderBottom: "1px solid #f1f5f9" } },
              el("td", { style: { padding: "10px 14px" } }, el("strong", null, req.name), el("div", { style: { fontSize: "12px", color: "#64748b" } }, req.plugin_key)),
              el("td", { style: { padding: "10px 14px" } }, req.requested_by),
              el("td", { style: { padding: "10px 14px" } }, req.justification),
              el("td", { style: { padding: "10px 14px" } }, statusPill(req.status, t)),
              el("td", { style: { padding: "10px 14px", textAlign: "right", whiteSpace: "nowrap" } },
                el("button", {
                  type: "button",
                  onClick: async () => {
                    const defaultTools = (req.requested_capabilities || []).join(",");
                    const raw = window.prompt(t.allowedToolsPrompt, defaultTools);
                    if (raw === null) return;
                    const tools = raw.split(",").map((s) => s.trim()).filter(Boolean);
                    try {
                      errorMsg = "";
                      await apiRequest(host, `/api/plugins-management/v1/requests/${encodeURIComponent(req.id)}/review`, {
                        method: "POST",
                        body: JSON.stringify({
                          decision: "approved",
                          review_note: "approved via console",
                          allowed_tools: tools,
                          expected_catalog_revision: req.target_revision ?? 0,
                        }),
                      });
                      void render();
                    } catch (e) { errorMsg = e.message; void render(); }
                  },
                  style: { marginRight: "8px", border: "0", background: "transparent", color: "#2563eb", fontWeight: "500", cursor: "pointer" },
                }, t.approve),
                el("button", {
                  type: "button",
                  onClick: async () => {
                    const reason = window.prompt(t.rejectReasonPrompt, "");
                    if (!reason || !reason.trim()) return;
                    try {
                      errorMsg = "";
                      await apiRequest(host, `/api/plugins-management/v1/requests/${encodeURIComponent(req.id)}/review`, {
                        method: "POST",
                        body: JSON.stringify({ decision: "rejected", review_note: reason.trim() }),
                      });
                      void render();
                    } catch (e) { errorMsg = e.message; void render(); }
                  },
                  style: { border: "0", background: "transparent", color: "#dc2626", fontWeight: "500", cursor: "pointer" },
                }, t.reject),
              ),
            ))),
          );
          card.append(table);
        }
        const pager = renderPagination({ total: data.total || 0, page, pageSize, t, onPageChange: (p) => { page = p; void render(); }, onPageSizeChange: (sz) => { pageSize = sz; page = 1; void render(); } });
        if (pager) card.append(pager);
      } else if (activeTab === "audit") {
        const data = await apiRequest(host, `/api/plugins-management/v1/audit?page=${page}&page_size=${pageSize}`);
        const items = data.items || [];
        if (items.length === 0) {
          card.append(el("div", { style: { padding: "32px", textAlign: "center", color: "#64748b", fontSize: "13px" } }, t.emptyAudit));
        } else {
          const table = el("table", { style: { width: "100%", borderCollapse: "collapse", fontSize: "13px" } },
            el("thead", null, el("tr", { style: { background: "#f8fafc", borderBottom: "1px solid #e2e8f0", textAlign: "left" } },
              el("th", { style: { padding: "10px 14px" } }, "时间"),
              el("th", { style: { padding: "10px 14px" } }, "操作人"),
              el("th", { style: { padding: "10px 14px" } }, "动作"),
              el("th", { style: { padding: "10px 14px" } }, "对象"),
              el("th", { style: { padding: "10px 14px" } }, "详情"),
            )),
            el("tbody", null, ...items.map((ev) => el("tr", { style: { borderBottom: "1px solid #f1f5f9" } },
              el("td", { style: { padding: "10px 14px", color: "#64748b" } }, new Date(ev.created_at).toLocaleString()),
              el("td", { style: { padding: "10px 14px" } }, ev.actor + (ev.actor_service ? ` (${ev.actor_service})` : "")),
              el("td", { style: { padding: "10px 14px" } }, ev.action),
              el("td", { style: { padding: "10px 14px" } }, ev.target_key),
              el("td", { style: { padding: "10px 14px", color: "#475569" } }, ev.detail),
            ))),
          );
          card.append(table);
        }
        const pager = renderPagination({ total: data.total || 0, page, pageSize, t, onPageChange: (p) => { page = p; void render(); }, onPageSizeChange: (sz) => { pageSize = sz; page = 1; void render(); } });
        if (pager) card.append(pager);
      } else {
        const kindParam = activeTab === "all" ? "" : `&kind=${encodeURIComponent(activeTab)}`;
        const qParam = search.trim() ? `&q=${encodeURIComponent(search.trim())}` : "";
        const data = await apiRequest(host, `/api/plugins-management/v1/catalog?page=${page}&page_size=${pageSize}${kindParam}${qParam}`);
        const items = data.items || [];
        if (items.length === 0) {
          card.append(el("div", { style: { padding: "32px", textAlign: "center", color: "#64748b", fontSize: "13px" } }, t.emptyCatalog));
        } else {
          const table = el("table", { style: { width: "100%", borderCollapse: "collapse", fontSize: "13px" } },
            el("thead", null, el("tr", { style: { background: "#f8fafc", borderBottom: "1px solid #e2e8f0", textAlign: "left" } },
              el("th", { style: { padding: "10px 14px" } }, "名称"),
              el("th", { style: { padding: "10px 14px" } }, "类型"),
              el("th", { style: { padding: "10px 14px" } }, "版本"),
              el("th", { style: { padding: "10px 14px" } }, "状态"),
              el("th", { style: { padding: "10px 14px", textAlign: "right" } }, "操作"),
            )),
            el("tbody", null, ...items.map((item) => el("tr", {
              style: { borderBottom: "1px solid #f1f5f9", cursor: "pointer", background: selectedPlugin?.plugin_key === item.plugin_key ? "#eff6ff" : "#fff" },
              onClick: () => { selectedPlugin = selectedPlugin?.plugin_key === item.plugin_key ? null : item; void render(); },
            },
              el("td", { style: { padding: "10px 14px" } }, el("strong", null, item.name), el("div", { style: { fontSize: "12px", color: "#64748b" } }, item.plugin_key)),
              el("td", { style: { padding: "10px 14px" } }, item.kind.toUpperCase()),
              el("td", { style: { padding: "10px 14px" } }, item.active_version || "1.0.0"),
              el("td", { style: { padding: "10px 14px" } }, statusPill(item.status, t)),
              el("td", { style: { padding: "10px 14px", textAlign: "right", whiteSpace: "nowrap" }, onClick: (e) => e.stopPropagation() },
                el("button", {
                  type: "button",
                  onClick: async () => {
                    try {
                      errorMsg = "";
                      const nextStatus = item.status === "approved" ? "blocked" : "approved";
                      await apiRequest(host, `/api/plugins-management/v1/catalog/${encodeURIComponent(item.plugin_key)}`, {
                        method: "PUT",
                        body: JSON.stringify({ ...item, status: nextStatus }),
                      });
                      void render();
                    } catch (e) { errorMsg = e.message; void render(); }
                  },
                  style: { border: "0", background: "transparent", color: item.status === "approved" ? "#dc2626" : "#2563eb", fontWeight: "500", cursor: "pointer" },
                }, item.status === "approved" ? t.block : t.approve),
              ),
            ))),
          );
          card.append(table);
        }
        const pager = renderPagination({ total: data.total || 0, page, pageSize, t, onPageChange: (p) => { page = p; void render(); }, onPageSizeChange: (sz) => { pageSize = sz; page = 1; void render(); } });
        if (pager) card.append(pager);
      }
    } catch (e) {
      card.append(el("div", { style: { padding: "24px", color: "#b91c1c", fontSize: "13px" } }, e.message));
    }

    root.append(card);

    // Detail + Authorization Rules Drawer for selected plugin
    if (selectedPlugin) {
      const rulesData = await apiRequest(host, `/api/plugins-management/v1/authorization/rules?plugin_key=${encodeURIComponent(selectedPlugin.plugin_key)}`).catch(() => ({ items: [] }));
      const rules = rulesData.items || [];
      const detail = el("section", { style: { background: "#fff", border: "1px solid #e2e8f0", borderRadius: "12px", padding: "16px", display: "flex", flexDirection: "column", gap: "12px" } },
        el("div", { style: { display: "flex", justifyContent: "space-between", alignItems: "center" } },
          el("strong", { style: { fontSize: "15px" } }, `${selectedPlugin.name} (${selectedPlugin.plugin_key})`),
          el("button", { type: "button", onClick: () => { selectedPlugin = null; void render(); }, style: { border: "1px solid #cbd5e1", background: "#fff", borderRadius: "6px", padding: "4px 10px", fontSize: "12px", cursor: "pointer" } }, t.close),
        ),
        el("div", { style: { fontSize: "13px", color: "#475569" } }, selectedPlugin.description || "—"),
        el("strong", { style: { fontSize: "13px" } }, t.rulesTitle),
        (() => {
          let effect = "allow";
          let scopeType = "all";
          let scopeId = "";
          let includeSubOrgs = false;
          let actionsCsv = "use,read";
          const inp = { padding: "5px 8px", borderRadius: "6px", border: "1px solid #cbd5e1", fontSize: "12px" };
          return el("div", { style: { display: "flex", flexWrap: "wrap", gap: "6px", alignItems: "center", padding: "8px", background: "#f8fafc", borderRadius: "8px" } },
            el("select", { style: inp, onChange: (e) => { effect = e.target.value; } },
              el("option", { value: "allow" }, "允许 (allow)"),
              el("option", { value: "deny" }, "显式拒绝 (deny)"),
            ),
            el("select", { style: inp, onChange: (e) => { scopeType = e.target.value; } },
              el("option", { value: "all" }, "全员 (all)"),
              el("option", { value: "organization" }, "组织 (organization)"),
              el("option", { value: "role" }, "角色 (role)"),
              el("option", { value: "user" }, "员工 (user)"),
            ),
            el("input", { placeholder: "范围 ID（非全员必填）", style: inp, onInput: (e) => { scopeId = e.target.value; } }),
            el("input", { value: actionsCsv, placeholder: "动作: use,auto_invoke,read,write", style: inp, onInput: (e) => { actionsCsv = e.target.value; } }),
            el("label", { style: { display: "inline-flex", alignItems: "center", gap: "4px", fontSize: "12px" } },
              el("input", { type: "checkbox", onChange: (e) => { includeSubOrgs = e.target.checked; } }), "含下级组织",
            ),
            el("button", {
              type: "button",
              onClick: async () => {
                try {
                  errorMsg = "";
                  await apiRequest(host, "/api/plugins-management/v1/authorization/rules", {
                    method: "PUT",
                    body: JSON.stringify({
                      plugin_key: selectedPlugin.plugin_key,
                      effect,
                      scope_type: scopeType,
                      scope_id: scopeType === "all" ? "" : scopeId.trim(),
                      include_sub_orgs: includeSubOrgs,
                      actions: actionsCsv.split(",").map((s) => s.trim()).filter(Boolean),
                    }),
                  });
                  void render();
                } catch (e) { errorMsg = e.message; void render(); }
              },
              style: { padding: "5px 12px", borderRadius: "6px", border: "0", background: "#2563eb", color: "#fff", fontSize: "12px", cursor: "pointer" },
            }, t.addRule),
          );
        })(),
        rules.length === 0 ? el("div", { style: { fontSize: "12px", color: "#64748b" } }, "暂无自定义规则（按默认企业策略执行）。") :
          el("ul", { style: { margin: "0", paddingLeft: "18px", fontSize: "13px" } },
            ...rules.map((r) => el("li", { style: { marginBottom: "4px" } },
              `${r.effect.toUpperCase()} · ${r.scope_type}${r.scope_id ? ":" + r.scope_id : ""}${r.include_sub_orgs ? " (+下级)" : ""} · [${(r.actions || []).join(",")}] `,
              el("button", {
                type: "button",
                onClick: async () => {
                  await apiRequest(host, `/api/plugins-management/v1/authorization/rules/${encodeURIComponent(r.id)}`, { method: "DELETE" });
                  void render();
                },
                style: { border: "0", background: "transparent", color: "#dc2626", fontSize: "12px", cursor: "pointer", marginLeft: "6px" },
              }, t.deleteRule),
            )),
          ),
      );
      root.append(detail);
    }

    container.append(root);
  }

  void render();
  return { unmount() { container.textContent = ""; } };
}
