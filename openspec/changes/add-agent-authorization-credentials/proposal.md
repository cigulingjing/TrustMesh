## Why

当前授权中心只在 Go Gateway 内部做一次访问判断，下游 Agent 仍主要信任转发 metadata。为了体现“授权决策可被携带、可被被调用方独立验证”的闭环，需要让授权中心签发带签名的授权凭证，目标 Agent 在执行工具前验证凭证合法性和权限范围。

## What Changes

- 增加授权中心密钥对初始化能力，用于签发和验证授权凭证。
- 增加 Agent 授权凭证申请流程：Agent 向授权中心申请可访问的数据范围和可使用工具，授权中心按权限策略签发凭证。
- 授权凭证包含主体 Agent、目标 Agent、允许工具、允许 action、数据范围、有效期、凭证 ID 和签名。
- Agent 调用下游 Agent 时随 A2A 请求附带授权凭证。
- 被调用方 Agent 在执行工具前使用授权中心公钥验证凭证签名、有效期、目标 Agent、工具和数据范围。
- 保持身份认证和授权凭证分离：证书证明 Agent 身份，授权凭证证明该身份当前被允许访问什么工具和数据。

## Capabilities

### New Capabilities

- `agent-authorization`: 覆盖授权中心密钥管理、授权凭证签发、凭证验证、工具权限约束、数据范围约束和 A2A 调用携带凭证。

### Modified Capabilities

None. 当前主规格目录尚未归档已有能力；本次先以新能力描述授权凭证闭环。

## Impact

- Affected Go code:
  - `src/trustmesh/authorization` 增加授权凭证模型、签名、验签和签发逻辑。
  - Go Gateway 暴露 authorization-center A2A JSON-RPC 入口，并复用现有身份认证和权限策略。
  - `cmd/trustmesh` 和本地脚本增加授权中心密钥路径配置。
- Affected Python code:
  - `agents/finance_agent` 在调用工资查询工具前验证授权凭证。
  - `agents/common` 增加授权凭证解析和验签工具。
- Affected tests:
  - 增加凭证签发、验签、过期、目标 Agent 不匹配、工具不匹配、数据范围不匹配的单元测试。
  - 增加 A2A e2e 测试，验证凭证合法时允许调用，伪造或越权凭证被目标 Agent 拒绝。
- Dependencies:
  - Go 优先使用标准库 `crypto/ecdsa`、`crypto/x509`、`crypto/sha256`。
  - Python 目标 Agent 需要具备验签能力；如标准库不足，可引入小范围 `cryptography` 依赖用于 ECDSA 验签。
- Security boundary:
  - 授权中心私钥只保存在本地开发目录，不进入 Agent Card、审计日志、A2A metadata、OpenSpec 文档、模型提示词或测试输出。
  - 授权凭证不包含工资明细等业务数据，只包含访问范围和签名。
