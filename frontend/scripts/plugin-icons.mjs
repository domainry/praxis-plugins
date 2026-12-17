// Resolve only the icons we ship. No remote image requests from the console.
import { icons as logos } from "@iconify-json/logos";
import { icons as lucide } from "@iconify-json/lucide";
import { icons as remix } from "@iconify-json/ri";

function svg(set, name, color = "#50617a") {
  const icon = set.icons[name];
  const width = icon.width ?? set.width;
  const height = icon.height ?? set.height;
  const markup = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" color="${color}">${icon.body}</svg>`;
  return "data:image/svg+xml;base64," + Buffer.from(markup).toString("base64");
}

export const icons = {
  collapse: svg(lucide, "panel-right-close"),
  refresh: svg(lucide, "refresh-cw"),
  settings: svg(lucide, "settings"),
  plus: svg(lucide, "plus", "#fff"),
  search: svg(lucide, "search"),
  people: svg(lucide, "users-round"),
  down: svg(lucide, "chevron-down"),
  next: svg(lucide, "chevron-right", "#2554ce"),
  mcp: svg(lucide, "cable", "#126a79"),
  skill: svg(lucide, "sparkles", "#7753bc"),
  plugin_bundle: svg(lucide, "blocks", "#2554ce"),
  mcp_enterprise_kb: svg(lucide, "book-open", "#2554ce"),
  skill_meeting_summary: svg(lucide, "notebook-pen", "#7753bc"),
  skill_weekly_report: svg(lucide, "chart-no-axes-combined", "#126a79"),
  dingtalk: svg(remix, "dingding-fill", "#1089ff"),
  wecom: svg(remix, "wechat-2-fill", "#1a85e6"),
  feishu: svg(lucide, "messages-square", "#087ead"),
  github: svg(logos, "github-icon"),
  jira: svg(logos, "jira"),
  google_drive: svg(logos, "google-drive-2020"),
  gmail: svg(logos, "google-gmail-2020"),
  linear: svg(logos, "linear-icon"),
  slack: svg(logos, "slack-icon"),
  notion: svg(logos, "notion-icon"),
};
