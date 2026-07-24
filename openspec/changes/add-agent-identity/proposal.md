## Why

TrustMesh 当前已经验证了 Go 网关、Python Agents 和 A2A 调用链路，但 Agent 身份仍主要依赖静态 `AgentID` metadata。下一步需要补足身份认证中心能力，让新 Agent 加入平台时可以获得可验证的密钥对和数字证书，为后续请求签名、证书校验和网关接入控制提供基础。

## What Changes

- 增加一个简单的身份认证中心，用于维护本地演示 CA、Agent 身份注册信息、证书签发记录和证书状态。
- 为新加入网关的 Agent 提供注册/签发流程：输入 Agent 基本身份信息，生成 Agent 密钥对，并签发绑定 AgentID 的 X.509 数字证书。
- 在 Go Gateway 中暴露身份中心 A2A JSON-RPC 入网接口，让 Agent 能够主动申请入网并获得私钥和签名证书。
- 在证书中只放身份相关声明，不放业务权限；业务访问控制继续由授权中心基于 AgentID 和权限表处理。
- 提供本地开发用的文件保存方式，用于保存 CA 证书、Agent 私钥、公钥证书和签发记录。
- 提供证书验证能力，让 Go 网关能够校验证书链、有效期、AgentID 绑定关系和证书状态。
- 增加最小 CLI 或 HTTP 管理接口，用于一周路径验证中的 Agent 入网、证书查看和证书验证。

## Capabilities

### New Capabilities

- `agent-identity`: 覆盖 Agent 身份注册、本地 CA 初始化、密钥对生成、数字证书签发、证书状态管理、证书验证和网关接入集成。

### Modified Capabilities

None. The gateway integration requirement is covered by the new `agent-identity` capability because the gateway capability has not yet been archived into the main OpenSpec spec set.

## Impact

- Affected Go code:
  - `src/trustmesh` 中的身份、授权和网关请求入口逻辑
  - `cmd/trustmesh` 启动配置
  - 新增身份认证中心相关 package 或模块
- Affected CLI/scripts:
  - 增加本地 CA 初始化、Agent 注册/签发、证书验证的最小命令或脚本
- Affected docs:
  - README 增加 Agent 入网和证书签发说明
  - `docs/architecture/system-analysis.md` 增加身份认证中心流程
- Dependencies:
  - 优先使用 Go 标准库 `crypto/x509`、`crypto/rsa` 或 `crypto/ecdsa`、`encoding/pem`
  - 不引入生产级 PKI 服务、HSM、OCSP 或外部 CA 依赖
- Security boundary:
  - 生成的 Agent 私钥属于本地敏感材料。Agent 入网 RPC 会按原型验证要求返回私钥和证书；除此之外，不得写入 Agent Card、审计日志、普通管理接口响应、OpenSpec 示例或模型提示词
