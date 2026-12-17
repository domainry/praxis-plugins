import { icons } from "./plugin-icons.mjs";
import { createHash } from "node:crypto";
import { readFile, rm, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const src = resolve(root, "src/index.js");
const outputDir = resolve(root, "../backend/internal/governance/assets");
const version = "0.3.4";
const entry = `praxis-plugins-module.v${version}.js`;
const moduleBasePath = `/praxis/modules/praxis-plugins/${version}`;

await rm(resolve(outputDir, "praxis-plugins-module.v0.3.2.js"), {
  force: true,
});
const source = await readFile(src, "utf8");
const css = await readFile(resolve(root, "src/catalog.css"), "utf8");
await writeFile(
  resolve(outputDir, entry),
  source
    .replace(
      'import { icons } from "../scripts/plugin-icons.mjs";',
      () => "const icons = " + JSON.stringify(icons) + ";",
    )
    .replace("/* catalog.css */", () => css),
);
const bytes = await readFile(resolve(outputDir, entry));
const digest = createHash("sha256").update(bytes).digest("hex");
const integrity = `sha256-${createHash("sha256").update(bytes).digest("base64")}`;

const descriptor = {
  schema: "praxis-console-source-module-v1",
  module_key: "praxis-plugins",
  owner_service: "praxis-plugins",
  version,
  shell_contract_version: "praxis-console-shell-v1",
  frontend_entry: `${moduleBasePath}/${entry}`,
  content_digest_sha256: digest,
  integrity,
  routes: [
    {
      path: "/plugins/mine",
      export: "mountEmployeePlugins",
      required_capabilities: ["code.workspaces.read"],
    },
    {
      path: "/plugins",
      export: "mountPraxisPluginsModule",
      required_capabilities: ["identity.roles.search"],
    },
  ],
  navigation: [
    {
      group: "development",
      key: "employee-plugins",
      route: "/plugins/mine",
      icon: "boxes",
      labels: {
        "en-US": "My plugins",
        "zh-CN": "我的插件",
        "ja-JP": "マイプラグイン",
      },
      required_capabilities: ["code.workspaces.read"],
    },
    {
      group: "security",
      key: "plugins-management",
      route: "/plugins",
      icon: "boxes",
      labels: {
        "en-US": "Plugin Management",
        "zh-CN": "插件管理",
        "ja-JP": "プラグイン管理",
      },
      required_capabilities: ["identity.roles.search"],
    },
  ],
  api_bindings: [
    {
      audience: "praxis-control",
      path_prefixes: ["/api/code/v1/workspaces/"],
      methods: ["POST"],
      browser_session_path: "/api/code/v1/auth",
    },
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

await writeFile(
  resolve(outputDir, "module.json"),
  `${JSON.stringify(descriptor, null, 2)}\n`,
  { mode: 0o644 },
);
console.log(`Built ${entry} (sha256=${digest.slice(0, 16)}...)`);
