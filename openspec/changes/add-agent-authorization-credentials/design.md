## Context

TrustMesh 当前已经具备 Agent 身份证书、Go Gateway 授权判断和跨 Agent A2A 调用链路。现有授权中心在网关内根据 AgentID、目标 Agent 和 action 做一次中心化判断，但下游 Agent 仍依赖转发 metadata 来判断业务范围，不能证明“这次工具调用确实获得授权中心批准”。

本次设计引入授权凭证：授权中心使用私钥签发短期凭证，凭证描述某个 Agent 在指定时间内可访问的目标 Agent、工具、action 和数据范围。调用方在 A2A 请求中附带凭证，被调用方 Agent 用授权中心公钥验签并校验范围，只有验证通过后才执行工具。

需要保持的约束：

- 证书只证明 Agent 身份，授权凭证证明当前调用权限，两者职责分离。
- 一周内以路径验证为目标，不引入完整 IAM、OAuth Server、复杂策略语言或分布式密钥管理。
- 授权中心私钥、Agent 私钥和 `configs/config.yaml` 中的 API key 都不得进入日志、Agent Card、审计日志、模型提示词或测试输出。
- 被调用方 Agent 不能只信任请求正文声明的权限，必须验证授权中心签名。

## Goals / Non-Goals

**Goals:**

- 为授权中心增加本地签名密钥对初始化和公钥发布能力。
- 定义可携带的 Agent 授权凭证格式，包含主体、目标、工具、action、数据范围、有效期和凭证 ID。
- 提供凭证签发接口：Agent 可基于已认证身份向授权中心申请凭证。
- Agent1 在调用 Agent2 前申请授权凭证，并为下游 A2A 请求附加授权凭证。
- Python 被调用方 Agent 在执行工资查询工具前验证凭证签名、有效期、目标 Agent、工具、action 和数据范围。
- 增加单元测试和 e2e smoke，证明合法凭证允许调用，伪造、过期、工具不匹配或数据越权凭证被拒绝。

**Non-Goals:**

- 不实现生产级 OAuth2、OIDC、UMA、SPIFFE/SPIRE、HSM、KMS 或集中式 IAM。
- 不把业务权限写入 X.509 Agent 证书。
- 不实现复杂 ABAC 策略语言、策略热加载、多租户策略管理或图形化管理后台。
- 不在凭证中携带工资明细、原始财务数据或模型上下文。
- 不实现跨集群公钥轮换协议；本地原型使用文件和静态 endpoint 暴露公钥。

## Decisions

### Decision 1: Use a TrustMesh signed credential envelope

授权凭证采用轻量 compact 格式：

```text
tm-authz-v1.<base64url(payload-json)>.<base64url(signature)>
```

`payload-json` 是 UTF-8 JSON bytes，`signature` 是授权中心私钥对 payload bytes 的签名。该格式不依赖 JSON canonicalization，因为验签直接使用 compact token 中的 payload bytes。

Payload 建议字段：

```json
{
  "version": "tm-authz-v1",
  "issuer": "trustmesh-authorization-center",
  "subject_agent_id": "agent1",
  "target_agent_id": "agent2",
  "allowed_tools": ["salary_query"],
  "allowed_actions": ["query_salary"],
  "data_scopes": [
    {
      "resource": "employee_salary",
      "employee_ids": ["E1001"]
    }
  ],
  "issued_at": "2026-07-24T16:00:00Z",
  "expires_at": "2026-07-24T16:05:00Z",
  "jti": "authz-..."
}
```

Alternative considered: 直接使用 JWT/JWS。JWT 更标准，但引入完整 JWT 库和 claim 约束会扩大实现范围。当前原型只需要证明签发、携带、验签和范围检查闭环，轻量 envelope 更直接。后续生产化可替换为 JWS/JWT。

### Decision 2: Use ECDSA P-256 with SHA-256

授权中心签名密钥使用 ECDSA P-256，公钥以 PEM 文件发布，Go 侧使用标准库 `crypto/ecdsa`、`crypto/x509` 签名和验签。Python 被调用 Agent 使用 `cryptography` 验证 ECDSA 签名。

Alternative considered: HMAC。HMAC 需要调用方和被调用方共享同一密钥，无法表达“授权中心私钥签名、Agent 公钥验证”的信任模型。Alternative considered: RSA。RSA 可行但密钥和签名体积更大，当前已有 PKI 模块使用 ECDSA，保持一致更简单。

### Decision 3: Expose authorization-center as an A2A credential issuer

授权中心在 Go Gateway 中作为平台内置 Agent 暴露，例如：

```text
GET  /agents/authorization-center/.well-known/agent-card.json
POST /agents/authorization-center
```

Agent1 在调用 Agent2 前，先向授权中心 A2A/RPC 入口申请凭证。请求必须携带已认证身份上下文，优先使用 Agent 证书；授权中心验证申请方身份后，根据权限表判断是否签发凭证。

签发成功后，Agent1 把凭证写入下游 A2A metadata，例如：

```text
authorization_credential=<compact token>
```

被调用方 Agent2 不再只依赖 `source_agent_id`、`target_employee_id` 等可伪造字段，而是在执行 `salary_query` 前验证凭证并确认：

- `subject_agent_id == source_agent_id`
- `target_agent_id == agent2`
- `allowed_tools` 包含 `salary_query`
- `allowed_actions` 包含 `query_salary`
- `data_scopes` 允许访问 `target_employee_id`
- 当前时间在凭证有效期内

Go Gateway 可以保留代申请兼容模式：当旧 Agent 尚未实现主动申请时，Gateway 在通过证书认证和权限策略判断后代 Agent 申请并附加凭证。但主路径应是 Agent 主动申请凭证、调用时主动携带凭证。

Alternative considered: 只由 Gateway 代 Agent 签发凭证。这个方式实现更快，但不能体现“Agent 首先向授权中心申请凭证”的协作过程，因此只能作为兼容路径。

### Decision 4: Data scope uses explicit resource and employee id list

工资查询场景的数据范围使用结构化 scope：

```json
{"resource":"employee_salary","employee_ids":["E1001"]}
```

Agent2 工具执行前检查 `target_employee_id` 必须在 `employee_ids` 内。当前不引入复杂表达式，例如部门全量、标签匹配或 SQL 条件。

Alternative considered: 只在凭证中记录 `self=true`。这种表达简洁，但被调用方仍需要额外查主体 Agent 的员工绑定。显式 employee id list 更容易在当前场景中测试和演示。

### Decision 5: Keep credential lifetime short and auditable

授权凭证默认有效期建议 5 分钟，并包含 `jti`。授权中心记录签发审计，Gateway 和 Agent2 记录凭证验证结果，但日志只记录 `jti`、主体、目标、工具、action、数据范围摘要和失败原因，不记录私钥。

Alternative considered: 长期凭证。长期凭证减少签发次数，但一旦泄漏风险更高，也不利于演示授权变更后重新签发的效果。

## Risks / Trade-offs

- [Risk] 自定义 token 格式不如 JWT 生态成熟。→ Mitigation: 格式保持极小，签名输入明确，后续可平滑迁移到 JWS/JWT。
- [Risk] Python 需要额外 `cryptography` 依赖才能验签。→ Mitigation: 仅在 Agent 侧新增一个小范围验签工具，并用单元测试固定输入输出；若依赖安装不稳定，可将验签逻辑暂时移到 Go sidecar 或 Gateway 进行路径验证。
- [Risk] Agent 主动申请凭证需要 Python Agent1 增加一次 A2A 调用，链路更长。→ Mitigation: 保留 Gateway 代申请兼容模式，但 e2e 主测试必须覆盖 Agent 主动申请凭证。
- [Risk] 凭证通过 A2A metadata 传递，泄漏后在有效期内可重放。→ Mitigation: 设置短有效期，记录 `jti`，后续可增加 nonce、任务 ID 绑定或一次性凭证状态表。
- [Risk] 数据 scope 表达过窄。→ Mitigation: 当前只覆盖工资本人查询；后续如扩展部门级数据，可新增 scope 类型而不改变签名机制。

## Migration Plan

1. 新增授权中心签名密钥存储目录，默认放在本地开发路径并加入 `.gitignore`。
2. 新增授权凭证数据模型、签名、验签和摘要输出。
3. 新增凭证签发方法，将现有 `Permission` 决策转换为 `AuthorizationCredential`。
4. 在 Go Gateway 暴露 authorization-center A2A/RPC 入口。
5. 更新 Python Agent1，使其在调用 Agent2 前向授权中心申请短期凭证并附带到下游 A2A metadata。
6. 可选实现 Gateway 代申请兼容模式，方便旧 demo-client 继续验证。
7. 在 Python Agent2 执行 `salary_query` 前验证凭证和数据范围。
8. 增加 Go/Python 单元测试和 A2A smoke，覆盖允许、缺失、伪造、过期、工具不匹配和数据越权。
9. 更新 README 和系统分析文档。

Rollback strategy: 保留现有 deterministic metadata 授权路径。若凭证验签阻塞演示，可通过配置关闭目标 Agent 强制凭证校验，回退到现有 `source_employee_id == target_employee_id` 规则。

## Open Questions

- 授权中心公钥由文件分发即可，还是需要在 Gateway 暴露 `GET /authorization/public-key`？
- 是否需要把凭证绑定到 A2A `context_id` 或 `task_id`，减少凭证重放窗口？
