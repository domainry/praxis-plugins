# 企业包导入、安装与调用

管理员在企业控制台「插件管理 → 添加插件」选择内置市场、公开 GitHub 仓库、单个 mcpServers JSON 或 ZIP 文件。Git 导入读取根目录的 SKILL.md 或 mcp.json，单文件不超过 128 KiB。分支、标签或提交名只接受字母、数字、点、下划线及连字符。提交固定后再获取文件。市场当前提供决策纪要和发布说明。独立 Skill 为文本指令，运行时不执行包内脚本。

导入后自动执行安全分析。上传者以外的审批人在「待审批」核对来源、配置和报告，批准发布或驳回。分析失败可在原条目重试。管理员在「插件列表 → 管理 → 使用权限」选择员工、部门或角色，授予使用权限。发布和授权分开生效。

员工在编程工作台「插件市场」查看本人获准使用的插件。已发布且有可安装版本的 Skill 和 MCP 支持安装。安装后，可输入文本运行 Skill，或选择 MCP 工具并填写 JSON 参数发起调用。「已安装」显示本人的当前版本。安装记录与租户、本人、版本摘要绑定，每次调用重新读取发布状态、检查授权和摘要。变更工具定义后需重新核对安装，撤回授权后安装记录不再授予调用能力。

## 运行环境

Compose 通过 `PRAXIS_PLUGINS_DATABASE_DSN` 向插件服务传入 PostgreSQL 连接串 `DATABASE_DSN`。包文件仍存放在 `PRAXIS_PLUGINS_BLOB_DIR`。运行治理集成测试时，将 `PRAXIS_TEST_POSTGRES_DSN` 指向独立的 PostgreSQL 测试库。测试账号需要创建 schema 的权限，每个测试结束后删除自己的 schema。

Compose 将宿主机的 PRAXIS_PLUGIN_RUNTIME_DIR 只读挂载到容器的 /run/secrets/praxis-plugins/runtime，默认使用 .local/plugin-runtime。以下路径均相对此目录。只允许部署管理员维护，文件仅供服务账号读取。不要将凭据提交到 Git。

- Skill 在 skills/租户标识.json 读取独立的企业模型运行凭据，格式见 [分析运行配置](ANALYZER_RUNTIME.md)。请为执行 Skill 单独分配工作区、额度和路由。试用时发送 Skill 指令和用户输入，不传递其他业务上下文。
- MCP 在 租户标识/插件标识/包完整SHA256.json 读取部署绑定。tools 是允许的工具名，与企业授权及包声明取交集。秘密值按 secret:// 引用在运行时注入，引用指向该绑定文件的 secrets 映射。此处不连接组织密钥服务。HTTP 端点必须与审核地址一致，不跟随重定向，仅接受 Authorization、X-Api-Key、X-Auth-Token 三种密钥请求头。
- stdio 要求 executable 为管理员预装且与 command 同名的绝对路径，使用审批过的参数，仅传入引用的环境变量。基础镜像没有 Node 或 npx。部署方需提供经过审查、可在该环境运行的程序。程序以插件服务身份运行，服务不提供进程沙箱，请优先使用隔离部署的 HTTPS 服务。不要绑定解释器或通用命令执行器。

示例 HTTP 候选配置

```json
{"mcpServers":{"docs":{"url":"https://docs.example.org/mcp","headers":{"Authorization":"secret://docs"},"tools":["lookup"]}}}
```

对应的只读部署绑定示例，secrets 由部署环境填入完整请求头值

```json
{"endpoint":"https://docs.example.org/mcp","tools":["lookup"],"secrets":{"secret://docs":"<由部署环境注入>"}}
```
