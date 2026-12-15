import { createHash } from "node:crypto";
import { copyFile, readFile, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const src = resolve(root, "src/index.js");
const outputDir = resolve(root, "../backend/internal/governance/assets");
const entry = "praxis-plugins-module.v0.1.0.js";
const moduleBasePath = "/praxis/modules/praxis-plugins/0.1.0";

await copyFile(src, resolve(outputDir, entry));
const bytes = await readFile(resolve(outputDir, entry));
const digest = createHash("sha256").update(bytes).digest("hex");
const integrity = `sha256-${createHash("sha256").update(bytes).digest("base64")}`;

const descriptor = {
  schema: "praxis-console-source-module-v1",
  module_key: "praxis-plugins",
  owner_service: "praxis-plugins",
  version: "0.1.0",
  shell_contract_version: "praxis-console-shell-v1",
  frontend_entry: `${moduleBasePath}/${entry}`,
  content_digest_sha256: digest,
  integrity,
  routes: [
    {
      path: "/plugins/catalog",
      export: "mountPraxisPluginsCatalogModule",
      required_capabilities: ["identity.roles.search"],
    },
    {
      path: "/plugins/approvals",
      export: "mountPraxisPluginsApprovalsModule",
      required_capabilities: ["identity.roles.search"],
    },
    {
      path: "/plugins/policies",
      export: "mountPraxisPluginsPolicyModule",
      required_capabilities: ["identity.roles.search"],
    },
  ],
  navigation: [
    {
      group: "security",
      key: "plugins-catalog",
      route: "/plugins/catalog",
      icon: "boxes",
      labels: {
        "en-US": "Skills and MCP Allowlist",
        "zh-CN": "Skill 与 MCP 白名单",
        "ja-JP": "Skill・MCP 許可リスト",
      },
      required_capabilities: ["identity.roles.search"],
    },
    {
      group: "security",
      key: "plugins-approvals",
      route: "/plugins/approvals",
      icon: "shield-check",
      labels: {
        "en-US": "Skills and MCP Approvals",
        "zh-CN": "Skill 与 MCP 审批",
        "ja-JP": "Skill・MCP 承認",
      },
      required_capabilities: ["identity.roles.search"],
    },
    {
      group: "security",
      key: "plugins-policies",
      route: "/plugins/policies",
      icon: "lock-keyhole",
      labels: {
        "en-US": "Skills and MCP Policies",
        "zh-CN": "Skill 与 MCP 策略",
        "ja-JP": "Skill・MCP ポリシー",
      },
      required_capabilities: ["identity.roles.search"],
    },
  ],
  api_bindings: [
    {
      audience: "praxis-plugins",
      path_prefixes: ["/api/plugins-management/v1/"],
      methods: ["GET", "POST", "PUT", "DELETE"],
      browser_session_path: "/api/plugins/v1/auth",
    },
  ],
  locales: ["en-US", "zh-CN", "ja-JP"],
  minimum_console_version: "0.1.0",
};

await writeFile(resolve(outputDir, "module.json"), `${JSON.stringify(descriptor, null, 2)}\n`, { mode: 0o644 });
console.log(`Built ${entry} (sha256=${digest.slice(0, 16)}...)`);
