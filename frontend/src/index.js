// Praxis Plugins Enterprise Governance — Console Source Module (v0.1.0)
// Follows praxis-console-source-module-v1 (CSP-safe, zero innerHTML, zh-CN / en-US / ja-JP)

const COPY = {
  "zh-CN": {
    catalogTitle: "企业插件白名单目录",
    catalogDesc: "管理全员可见的 SaaS 连接器、企业 MCP 与安全 Skill，控制工具粒度权限。",
    approvalsTitle: "员工插件申请审批",
    approvalsDesc: "审核成员提交的新插件/MCP 接入申请，批准时可精确限定允许调用的工具。",
    policyTitle: "企业插件安全策略",
    policyDesc: "配置租户级严格白名单、禁止成员私接未知 URL 与工具默认策略。",
    approve: "批准上架",
    block: "禁用下架",
    reject: "拒绝",
    savePolicy: "保存安全策略",
    strictLabel: "启用严格白名单（仅允许管理员批准的插件与 Skill）",
    customMCPLabel: "允许普通成员自行接入外部自定义 MCP URL",
    oauthLabel: "SaaS 插件强制使用企业预配 OAuth 授权",
    emptyRequests: "当前没有待审批的员工插件申请。",
    emptyCatalog: "当前插件目录为空。",
    approved: "已授权",
    blocked: "已禁用",
    pending: "待审批",
    rowsPerPage: "每页行数",
    previous: "上一页",
    next: "下一页",
    pageSummary: (start, end, total) => `显示第 ${start} - ${end} 条，共 ${total} 条`,
    pageNumber: (page, pages) => `第 ${page} 页，共 ${pages} 页`,
  },
  "en-US": {
    catalogTitle: "Enterprise Plugin Allowlist",
    catalogDesc: "Approve or block SaaS connectors, MCP servers, and Skills with tool-level governance.",
    approvalsTitle: "Plugin Access Approvals",
    approvalsDesc: "Review employee requests for new plugins/MCPs and scope approved tool allowlists.",
    policyTitle: "Plugin Security Policy",
    policyDesc: "Enforce strict enterprise allowlists and block unauthorized custom MCP endpoints.",
    approve: "Approve",
    block: "Block",
    reject: "Reject",
    savePolicy: "Save Policy",
    strictLabel: "Enforce strict enterprise allowlist (approved plugins & skills only)",
    customMCPLabel: "Allow non-admin members to connect arbitrary custom MCP URLs",
    oauthLabel: "Require pre-registered enterprise OAuth for SaaS plugins",
    emptyRequests: "No pending plugin access requests.",
    emptyCatalog: "No plugins in the catalog.",
    approved: "Approved",
    blocked: "Blocked",
    pending: "Pending",
    rowsPerPage: "Rows per page",
    previous: "Previous",
    next: "Next",
    pageSummary: (start, end, total) => `Showing ${start}-${end} of ${total}`,
    pageNumber: (page, pages) => `Page ${page} of ${pages}`,
  },
  "ja-JP": {
    catalogTitle: "企業プラグイン許可リスト",
    catalogDesc: "SaaS連携・MCP・Skillの承認とツール単位の権限を管理します。",
    approvalsTitle: "プラグイン利用申請の承認",
    approvalsDesc: "メンバーからの新規プラグイン/MCP申請を審査し、許可ツールを限定して承認します。",
    policyTitle: "プラグインセキュリティポリシー",
    policyDesc: "厳格な許可リストと未承認MCP接続のブロックを設定します。",
    approve: "承認",
    block: "ブロック",
    reject: "却下",
    savePolicy: "ポリシーを保存",
    strictLabel: "厳格な許可リストを有効化（承認済みプラグイン/Skillのみ許可）",
    customMCPLabel: "一般メンバーによる任意のカスタムMCP接続を許可",
    oauthLabel: "SaaSプラグインに企業登録済みOAuth認証を必須化",
    emptyRequests: "承認待ちの申請はありません。",
    emptyCatalog: "プラグインカタログに項目がありません。",
    approved: "承認済み",
    blocked: "ブロック中",
    pending: "審査中",
    rowsPerPage: "1 ページの行数",
    previous: "前へ",
    next: "次へ",
    pageSummary: (start, end, total) => `${total} 件中 ${start}〜${end} 件を表示`,
    pageNumber: (page, pages) => `${pages} ページ中 ${page} ページ`,
  },
};

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

function tOf(host) {
  const loc = host && typeof host.locale === "string" ? host.locale : "zh-CN";
  return COPY[loc] || COPY["zh-CN"];
}

async function apiFetch(host, path, init) {
  const fetcher = host && typeof host.fetch === "function" ? host.fetch : window.fetch.bind(window);
  const res = await fetcher(path, {
    ...init,
    headers: { "Content-Type": "application/json", ...(init && init.headers ? init.headers : {}) },
  });
  return res.json();
}

function el(tag, attrs, ...children) {
  const node = document.createElement(tag);
  if (attrs) {
    for (const [k, v] of Object.entries(attrs)) {
      if (k === "style" && typeof v === "object") Object.assign(node.style, v);
      else if (k === "disabled") node.disabled = Boolean(v);
      else if (k.startsWith("on") && typeof v === "function") node.addEventListener(k.slice(2).toLowerCase(), v);
      else if (v !== undefined && v !== null) node.setAttribute(k, String(v));
    }
  }
  for (const ch of children) {
    if (ch === null || ch === undefined) continue;
    node.append(typeof ch === "string" ? document.createTextNode(ch) : ch);
  }
  return node;
}

function renderPagination({ total, page, pageSize, t, onPageChange, onPageSizeChange }) {
  if (total === 0 && page === 1) return null;
  const pages = Math.max(1, Math.ceil(total / pageSize));
  const currentPage = Math.min(Math.max(1, page), pages);
  const start = total === 0 ? 0 : (currentPage - 1) * pageSize + 1;
  const end = Math.min(total, currentPage * pageSize);

  const select = el("select", {
    style: { padding: "4px 8px", borderRadius: "6px", border: "1px solid #cbd5e1", background: "#fff", fontSize: "12px", color: "#0f172a" },
    onChange: (event) => onPageSizeChange(Number(event.target.value)),
  }, ...PAGE_SIZE_OPTIONS.map((size) => el("option", { value: String(size) }, String(size))));
  select.value = String(pageSize);

  const btnStyle = (disabled) => ({
    padding: "4px 10px",
    borderRadius: "6px",
    border: "1px solid #cbd5e1",
    background: disabled ? "#f8fafc" : "#fff",
    color: disabled ? "#94a3b8" : "#0f172a",
    cursor: disabled ? "not-allowed" : "pointer",
    fontSize: "12px",
  });

  return el("footer", {
    style: {
      display: "flex",
      justifyContent: "space-between",
      alignItems: "center",
      flexWrap: "wrap",
      gap: "12px",
      paddingTop: "8px",
      borderTop: "1px solid #e2e8f0",
      fontSize: "12px",
      color: "#64748b",
    },
  },
    el("span", null, t.pageSummary(start, end, total)),
    el("div", { style: { display: "flex", alignItems: "center", gap: "10px", flexWrap: "wrap" } },
      el("label", { style: { display: "inline-flex", alignItems: "center", gap: "6px" } },
        el("span", null, t.rowsPerPage),
        select,
      ),
      el("button", {
        type: "button",
        disabled: currentPage <= 1,
        style: btnStyle(currentPage <= 1),
        onClick: () => onPageChange(currentPage - 1),
      }, t.previous),
      el("span", null, t.pageNumber(currentPage, pages)),
      el("button", {
        type: "button",
        disabled: currentPage >= pages,
        style: btnStyle(currentPage >= pages),
        onClick: () => onPageChange(currentPage + 1),
      }, t.next),
    ),
  );
}

function renderCatalog(container, host) {
  const t = tOf(host);
  const root = el("div", { style: { fontFamily: "system-ui, sans-serif", padding: "20px", display: "grid", gap: "16px" } });
  const header = el("span", { class: "praxis-title" },
    el("h2", { style: { margin: "0", fontSize: "18px", fontWeight: "700" } }, t.catalogTitle),
    el("praxis-tip", { label: t.catalogTitle, text: t.catalogDesc }),
  );
  const list = el("div", { style: { display: "grid", gap: "10px" } });
  const pagerHost = el("div");
  root.append(header, list, pagerHost);
  container.replaceChildren(root);

  let items = [];
  let total = 0;
  let page = 1;
  let pageSize = 20;

  function draw() {
    list.replaceChildren();
    pagerHost.replaceChildren();
    if (total === 0) {
      list.append(el("p", { style: { fontSize: "13px", color: "#64748b" } }, t.emptyCatalog));
      return;
    }
    for (const item of items) {
      const nextStatus = item.status === "approved" ? "blocked" : "approved";
      const btn = el("button", {
        type: "button",
        style: { padding: "6px 12px", borderRadius: "8px", border: "1px solid #cbd5e1", background: "#fff", cursor: "pointer", fontSize: "12px" },
        onClick: async () => {
          await apiFetch(host, `/api/plugins-management/v1/catalog/${encodeURIComponent(item.plugin_key)}`, {
            method: "PUT",
            body: JSON.stringify({ ...item, status: nextStatus }),
          });
          await load();
        },
      }, item.status === "approved" ? t.block : t.approve);

      const toolsText = (item.allowed_tools || []).length > 0 ? `Tools: ${item.allowed_tools.join(", ")}` : "";
      list.append(el("div", {
        style: { display: "flex", justifyContent: "space-between", alignItems: "center", padding: "12px 16px", border: "1px solid #e2e8f0", borderRadius: "12px", background: "#fff" },
      },
        el("div", null,
          el("strong", { style: { fontSize: "14px" } }, `${item.name} (${item.kind.toUpperCase()})`),
          el("div", { style: { fontSize: "12px", color: "#64748b", marginTop: "2px" } }, `${item.status === "approved" ? t.approved : item.status === "blocked" ? t.blocked : t.pending} · ${item.description || ""} ${toolsText}`),
        ),
        btn,
      ));
    }
    const pager = renderPagination({
      total,
      page,
      pageSize,
      t,
      onPageChange: (next) => { page = next; void load(); },
      onPageSizeChange: (nextSize) => { page = 1; pageSize = nextSize; void load(); },
    });
    if (pager) pagerHost.append(pager);
  }

  async function load() {
    const data = await apiFetch(host, `/api/plugins-management/v1/catalog?page=${page}&page_size=${pageSize}`);
    items = data.items || [];
    total = Number.isFinite(data.total) ? data.total : items.length;
    draw();
  }
  void load();
  return { unmount() { container.replaceChildren(); } };
}

function renderApprovals(container, host) {
  const t = tOf(host);
  const root = el("div", { style: { fontFamily: "system-ui, sans-serif", padding: "20px", display: "grid", gap: "16px" } });
  root.append(
    el("span", { class: "praxis-title" },
      el("h2", { style: { margin: "0", fontSize: "18px", fontWeight: "700" } }, t.approvalsTitle),
      el("praxis-tip", { label: t.approvalsTitle, text: t.approvalsDesc }),
    ),
  );
  const list = el("div", { style: { display: "grid", gap: "10px" } });
  const pagerHost = el("div");
  root.append(list, pagerHost);
  container.replaceChildren(root);

  let items = [];
  let total = 0;
  let page = 1;
  let pageSize = 20;

  function draw() {
    list.replaceChildren();
    pagerHost.replaceChildren();
    if (total === 0) {
      list.append(el("p", { style: { fontSize: "13px", color: "#64748b" } }, t.emptyRequests));
      return;
    }
    for (const req of items) {
      const actions = req.status === "pending" ? el("div", { style: { display: "flex", gap: "8px" } },
        el("button", {
          type: "button",
          style: { padding: "6px 12px", borderRadius: "8px", border: "none", background: "#2563eb", color: "#fff", cursor: "pointer", fontSize: "12px" },
          onClick: async () => {
            await apiFetch(host, `/api/plugins-management/v1/requests/${encodeURIComponent(req.id)}/review`, {
              method: "POST",
              body: JSON.stringify({ decision: "approved", review_note: "Approved in Enterprise Console" }),
            });
            await load();
          },
        }, t.approve),
        el("button", {
          type: "button",
          style: { padding: "6px 12px", borderRadius: "8px", border: "1px solid #cbd5e1", background: "#fff", cursor: "pointer", fontSize: "12px" },
          onClick: async () => {
            await apiFetch(host, `/api/plugins-management/v1/requests/${encodeURIComponent(req.id)}/review`, {
              method: "POST",
              body: JSON.stringify({ decision: "rejected", review_note: "Rejected by security policy" }),
            });
            await load();
          },
        }, t.reject),
      ) : el("span", { style: { fontSize: "12px", color: "#64748b" } }, req.status);

      list.append(el("div", {
        style: { display: "flex", justifyContent: "space-between", alignItems: "center", padding: "12px 16px", border: "1px solid #e2e8f0", borderRadius: "12px", background: "#fff" },
      },
        el("div", null,
          el("strong", { style: { fontSize: "14px" } }, `${req.name} (${req.plugin_key})`),
          el("div", { style: { fontSize: "12px", color: "#64748b", marginTop: "2px" } }, `${req.requested_by} · ${req.justification || ""}`),
        ),
        actions,
      ));
    }
    const pager = renderPagination({
      total,
      page,
      pageSize,
      t,
      onPageChange: (next) => { page = next; void load(); },
      onPageSizeChange: (nextSize) => { page = 1; pageSize = nextSize; void load(); },
    });
    if (pager) pagerHost.append(pager);
  }

  async function load() {
    const data = await apiFetch(host, `/api/plugins-management/v1/requests?page=${page}&page_size=${pageSize}`);
    items = data.items || [];
    total = Number.isFinite(data.total) ? data.total : items.length;
    draw();
  }
  void load();
  return { unmount() { container.replaceChildren(); } };
}

function renderPolicy(container, host) {
  const t = tOf(host);
  const root = el("div", { style: { fontFamily: "system-ui, sans-serif", padding: "20px", display: "grid", gap: "14px", maxWidth: "640px" } });
  root.append(
    el("span", { class: "praxis-title" },
      el("h2", { style: { margin: "0", fontSize: "18px", fontWeight: "700" } }, t.policyTitle),
      el("praxis-tip", { label: t.policyTitle, text: t.policyDesc }),
    ),
  );
  const strictBox = el("input", { type: "checkbox" });
  const customBox = el("input", { type: "checkbox" });
  const oauthBox = el("input", { type: "checkbox" });
  const statusEl = el("span", { style: { fontSize: "12px", color: "#059669" } });

  root.append(
    el("label", { style: { display: "flex", gap: "8px", fontSize: "13px", alignItems: "center" } }, strictBox, t.strictLabel),
    el("label", { style: { display: "flex", gap: "8px", fontSize: "13px", alignItems: "center" } }, customBox, t.customMCPLabel),
    el("label", { style: { display: "flex", gap: "8px", fontSize: "13px", alignItems: "center" } }, oauthBox, t.oauthLabel),
    el("div", { style: { display: "flex", gap: "12px", alignItems: "center" } },
      el("button", {
        type: "button",
        style: { padding: "8px 16px", borderRadius: "8px", border: "none", background: "#2563eb", color: "#fff", cursor: "pointer", fontSize: "13px" },
        onClick: async () => {
          await apiFetch(host, "/api/plugins-management/v1/policy", {
            method: "PUT",
            body: JSON.stringify({
              strict_allowlist: strictBox.checked,
              allow_member_custom_mcp: customBox.checked,
              require_oauth_for_saas: oauthBox.checked,
              default_tool_mode: "approved_list",
            }),
          });
          statusEl.textContent = "OK";
        },
      }, t.savePolicy),
      statusEl,
    ),
  );
  container.replaceChildren(root);

  void apiFetch(host, "/api/plugins-management/v1/policy").then((p) => {
    strictBox.checked = Boolean(p.strict_allowlist);
    customBox.checked = Boolean(p.allow_member_custom_mcp);
    oauthBox.checked = Boolean(p.require_oauth_for_saas);
  });
  return { unmount() { container.replaceChildren(); } };
}

export function mountPraxisPluginsCatalogModule(container, host) {
  return renderCatalog(container, host);
}
export function mountPraxisPluginsApprovalsModule(container, host) {
  return renderApprovals(container, host);
}
export function mountPraxisPluginsPolicyModule(container, host) {
  return renderPolicy(container, host);
}

if (typeof window !== "undefined" && window.__PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__) {
  window.__PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__.register({
    moduleKey: "praxis-plugins",
    ownerService: "praxis-plugins",
    version: "0.1.0",
    exports: {
      mountPraxisPluginsCatalogModule,
      mountPraxisPluginsApprovalsModule,
      mountPraxisPluginsPolicyModule,
    },
  });
}
