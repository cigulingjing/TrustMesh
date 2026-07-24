## Context

TrustMesh 当前已经完成三服务 A2A 路径验证：Go Gateway 作为统一入口，Python Agent1 和 Agent2 通过 A2A 协作完成工资查询场景。现有身份上下文主要来自请求 metadata 中的 `source_agent_id`，这能验证授权逻辑，但还不能证明 Agent 入网时具备可验证的密码学身份。

本次变更补足演示级身份认证中心，核心是一个简单 PKI：平台维护本地 CA，为新加入网关的 Agent 生成密钥对，并签发绑定 AgentID 的 X.509 数字证书。证书只表达身份，不表达业务权限；权限仍由授权中心基于 AgentID、目标 Agent、目标能力和 action 判定。

需要保持的约束：

- 一周内完成路径验证，避免引入复杂基础设施。
- 使用 Go 标准库优先，不引入外部 CA 服务。
- 私钥、CA key、Agent key 和 DeepSeek key 都是敏感材料。Agent 入网 RPC 为了验证入网链路会返回 Agent 私钥和证书；除此之外，不得进入日志、Agent Card、OpenSpec 示例、普通管理接口响应或模型提示词。
- 当前 `configs/config.yaml` 仍是本地密钥配置，不读取到设计或实现输出中。

## Goals / Non-Goals

**Goals:**

- 提供本地 CA 初始化能力，生成 CA 私钥和 CA 证书。
- 提供 Agent 注册能力，记录 AgentID、名称、部门、员工绑定、状态等身份信息。
- 为新 Agent 生成密钥对并签发 X.509 证书。
- 暴露身份中心 A2A JSON-RPC 入网接口，让 Agent 可以主动申请私钥和签名证书。
- 在证书 Subject 或 Extension 中绑定 AgentID，使网关可以校验证书身份。
- 提供证书验证能力，包括 CA 链、有效期、AgentID 绑定和证书状态。
- 将证书校验接入 Go 网关，在权限授权前先完成身份认证。
- 为路径验证提供最小命令或接口：初始化 CA、注册并签发 Agent、查看证书摘要、验证证书。
- 保持权限管理与证书身份分离。

**Non-Goals:**

- 生产级 PKI、HSM、硬件密钥保护、OCSP、CRL 发布服务或外部 CA 集成。
- 完整 mTLS 双向握手改造。
- 浏览器/公网可信证书链。
- 证书承载业务权限、工资数据权限或策略表达。
- 私钥安全分发的生产级流程。当前允许身份中心为 demo Agent 生成密钥对并写入本地文件，后续生产化应改为 CSR 模式。

## Decisions

### Decision 1: Use Go standard library X.509 for the demo PKI

身份认证中心使用 Go 标准库 `crypto/x509`、`crypto/ecdsa`、`crypto/rand`、`encoding/pem` 实现 CA 和 Agent 证书签发。默认算法使用 ECDSA P-256，证书类型为 X.509。

Alternative considered: 使用 OpenSSL 命令或第三方 CA 库。OpenSSL 会让 Go 网关测试依赖外部命令，第三方库对当前验证目标收益不高。Go 标准库足够完成本地 CA、签发和验证闭环。

### Decision 2: Keep certificate content identity-only

Agent 证书只包含身份信息：

```text
CommonName: AgentID
Organization: TrustMesh
OrganizationalUnit: Agent department
DNSNames / URIs: optional local service identity
Custom Extension: AgentID, AgentName, Department, EmployeeID
```

证书不包含 `query_salary`、目标 Agent、工资数据范围等权限声明。网关从证书验证出 AgentID 后，再调用授权中心判定权限。

Alternative considered: 把权限写入证书扩展。这样会导致权限变更必须重新签发证书，且容易把身份和授权耦合。当前课题已经确定证书只做身份，授权由中心化服务管理。

### Decision 3: Use local file storage for path verification

本地 PKI 材料和签发记录使用文件目录保存，默认建议：

```text
certs/development/
  ca/
    ca.key.pem
    ca.cert.pem
  agents/
    agent1/
      agent.key.pem
      agent.cert.pem
      identity.json
    agent2/
      agent.key.pem
      agent.cert.pem
      identity.json
  issued-certs.json
```

`certs/development/` 应加入 `.gitignore`。普通 HTTP 管理接口和审计日志只返回证书摘要、序列号、有效期、指纹和 AgentID，不返回私钥内容。Agent 入网 A2A RPC 是当前原型的明确例外，它会把新签发的 Agent 私钥和证书返回给调用方。

Alternative considered: 直接使用数据库存储。数据库更接近后续生产形态，但本次路径验证更需要可检查、可删除、可脚本化的本地文件。

### Decision 4: Provide an A2A enrollment RPC for Agent join

身份中心在 Go Gateway 中作为平台内置 Agent 暴露，例如：

```text
GET  /agents/identity-center/.well-known/agent-card.json
POST /agents/identity-center
```

新 Agent 通过 A2A `SendMessage` 调用该 JSON-RPC 入口，metadata 携带 `operation=enroll_agent`、AgentID、名称、部门、员工绑定等申请信息。身份中心注册 Agent 身份、生成 ECDSA P-256 私钥、使用本地 CA 签发证书，并在 A2A 响应 metadata 中返回：

```text
private_key_pem
certificate_pem
certificate summary
```

Alternative considered: 只由平台操作员通过 CLI 预置 Agent 证书。这个方式可以生成材料，但没有体现“Agent 入网时主动向身份认证中心申请”的协作过程，因此不能完整验证当前课题链路。

### Decision 5: Keep CLI and local HTTP admin as operator/debug surfaces

保留 Go CLI 入口，例如 `cmd/identity-center`，支持：

```text
init-ca
issue-agent --agent-id agent3 --agent-name ... --department ... --employee-id ...
verify-agent --agent-id agent3 --cert certs/development/agents/agent3/agent.cert.pem
show-agent --agent-id agent3
```

同时在 Go Gateway 保留本地管理接口，例如：

```text
POST /identity/agents
POST /identity/agents/{agent_id}/certificate
GET  /identity/agents/{agent_id}/certificate
POST /identity/verify
```

CLI 和 `/identity/*` 管理接口仍不返回私钥 PEM，只用于初始化 CA、查看摘要、验证证书和本地调试。

### Decision 6: Gateway certificate verification is a pre-authorization step

Go Gateway 在处理 Agent 请求时增加身份认证步骤：

1. 从请求 header 或 A2A metadata 获取证书引用或证书 PEM。
2. 使用本地 CA 证书验证证书链和有效期。
3. 从证书中解析 AgentID。
4. 确认证书 AgentID 与请求中的 `source_agent_id` 一致。
5. 确认证书未被标记为 revoked 或 disabled。
6. 通过后再进入授权中心权限判定。

为了保持演示兼容，可以先将证书校验设为可配置开关，默认在 smoke 阶段可开启；旧 demo client 可通过新增参数加载 Agent 证书并发送。

Alternative considered: 直接切换到 mTLS。mTLS 是更完整的传输层方案，但涉及 Python Agent、Go client、网关和本地证书配置全链路改造，超出本次一周路径验证核心。

## Risks / Trade-offs

- [Risk] 身份中心生成 Agent 私钥不符合生产安全最佳实践。→ Mitigation: 明确这是 demo 模式；设计保留后续 CSR 签发扩展点，生产化时 Agent 本地生成私钥并提交 CSR。
- [Risk] 通过 HTTP metadata/header 传证书不等同于 mTLS。→ Mitigation: 当前目标是验证证书身份与网关授权闭环；后续再切换为 mTLS。
- [Risk] 本地文件存储可能被误提交。→ Mitigation: 将 `certs/development/`、`*.key.pem` 加入 `.gitignore`，测试和文档只展示路径不展示密钥内容。
- [Risk] 证书撤销实现过重会拖慢路径验证。→ Mitigation: 使用本地 `issued-certs.json` 中的 `status` 字段支持 active/revoked，暂不实现 CRL/OCSP。
- [Risk] 证书与现有 AgentID metadata 不一致时会破坏当前 smoke。→ Mitigation: 新增证书 smoke 脚本，旧脚本保留；网关通过配置逐步启用证书必需模式。

## Migration Plan

1. 新增 PKI/身份认证中心模块和本地存储结构。
2. 新增 CA 初始化逻辑和单元测试。
3. 新增 Agent 注册、密钥对生成和证书签发逻辑。
4. 新增证书解析和验证逻辑。
5. 新增 CLI 命令和最小 smoke 脚本。
6. 在 Go Gateway 暴露身份中心 A2A JSON-RPC 入网接口。
7. 将证书校验接入 Go Gateway 请求处理路径，初期通过配置开关启用。
8. 更新 demo client 支持调用入网 RPC、保存返回的 key/cert，并随业务请求发送证书材料。
9. 更新 README 和系统分析文档。

Rollback strategy: 保留当前 AgentID metadata 授权路径和旧 smoke 脚本。若证书验证阻塞演示，可关闭网关证书必需开关，回退到现有 A2A 授权链路。

## Open Questions

- Agent 入网材料返回后，业务请求中的证书应通过 A2A metadata 传递，还是通过 HTTP header 传递？建议初期业务请求使用 header，避免污染业务 metadata。
- 默认证书有效期采用多久？建议 demo 默认为 30 天，便于验证过期逻辑。
- 证书中的 AgentID 使用 CommonName 还是自定义 Extension 作为权威来源？建议自定义 Extension 为权威来源，CommonName 用于可读展示。
- 是否在本次实现 HTTP 管理接口？建议先完成 CLI 和网关验证，HTTP 管理接口作为可选任务。
