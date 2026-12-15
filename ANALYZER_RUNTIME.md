# 企业插件安全分析的运行身份

每个租户使用独立的分析任务身份，仅授予目标工作区和模型路由的调用权限。部署方需提供 Identity 签发的运行时令牌与对应密钥。插件服务不负责签发或自动续期。

Compose 默认将部署仓库的 `.local/analyzer-runtime` 只读挂载至 `/run/secrets/praxis-plugins/analyzer`。宿主机目录可用 `PRAXIS_ANALYZER_RUNTIME_DIR` 指定。直接启动插件进程时，该变量指向进程可读的目录。

每个租户提供一个 `<tenant_id>.json` 文件，以下字段均为字符串。

| 字段 | 取值 |
| --- | --- |
| tenant_id | 与文件名、任务和身份所属租户一致 |
| workspace_id | 运行身份获授权的工作区 |
| route_key | 可选，缺省使用 PRAXIS_LLM_GATEWAY_ROUTE，未配置时使用 primary |
| route_revision | 与授权路由当前修订号一致 |
| access_token | Identity 签发的短期令牌，不加 DPoP 前缀 |
| private_key_pem | 绑定该令牌的 Ed25519 私钥，使用 PKCS#8 PEM 格式，按 JSON 规则转义换行 |

仅允许受信任的凭据提供方和服务账号访问文件。令牌到期或路由修订前，由凭据提供方原子替换整个文件。每次分析重新读取，禁止将文件提交到仓库或写入日志。

`PRAXIS_LLM_GATEWAY_URL` 指定实际请求地址。`PRAXIS_LLM_GATEWAY_PUBLIC_ORIGIN` 必须与网关验签使用的协议、主机和端口一致，默认取请求地址。两者都不带路径。每次请求独立签名，缺少凭据时分析失败。

联调时用测试租户上传无敏感内容的包，核对分析报告、网关请求和用量记录，再验证管理员审批前无法发布。使用过期凭据复测，确认分析失败且无法发布。
