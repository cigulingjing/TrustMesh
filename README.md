# TrustMesh

TrustMesh 是一个面向企业数据隔离智能体协作平台的路径验证原型。当前实现围绕“研发人员查询本人工资，不能查询他人工资”的场景，验证 Agent 身份、授权中心、A2A 协作、Go Gateway 和审计日志的逻辑闭环。

## 当前拓扑

当前实现由三个本地服务组成，并在 Go Gateway 内置两个平台级 A2A 能力：

- Python Agent2：运行在 `127.0.0.1:9002`，财务部门 Agent，封装工资查询工具和本人数据访问规则。
- Python Agent1：运行在 `127.0.0.1:9001`，研发部门 Agent，通过 A2A 调用授权中心和 Agent2。
- Go Gateway：运行在 `127.0.0.1:8080`，统一外部入口，负责 Agent 注册表、网关层授权、A2A 路由、身份中心、授权中心和审计日志。
- Identity Center：由 Go Gateway 内置暴露在 `/agents/identity-center`，作为 A2A JSON-RPC Agent 处理 Agent 入网、密钥生成和证书签发。
- Authorization Center：由 Go Gateway 内置暴露在 `/agents/authorization-center`，为 Agent 签发短期授权凭证，目标 Agent 使用授权中心公钥验签。

Python 服务使用 Python 3.14 和当前根目录 `.venv`。Go Gateway 使用 `github.com/a2aproject/a2a-go/v2` 提供 A2A JSON-RPC client/server 能力。

## 目录说明

```text
cmd/
  trustmesh/              Go Gateway 启动入口
  demo-client/            最小 A2A smoke 客户端
  identity-center/        本地 PKI 身份中心 CLI
  authorization-center/   本地授权中心签名密钥 CLI
src/trustmesh/
  gateway/                Go Gateway 请求入口、路由、授权编排和远端 A2A 转发
  registry/               Agent Card 和 Agent 注册发现输出
  authorization/          权限模型、授权中心、授权凭证签发验签和审计记录
  identity/               本地 CA、Agent 注册、证书签发、证书验证和撤销
  a2a/                    Go 侧 A2A client adapter
  config/                 Go Gateway 配置模型
  models/                 Go 公共数据模型和常量
agents/
  research_agent/         Python Agent1，研发部门实验 Agent
  finance_agent/          Python Agent2，财务部门实验 Agent
  requester_agent/        Python ADK 请求端 Agent，用于替代 demo-client 发起 A2A 测试
  common/                 Python Agent 共享 A2A、ADK、配置和工具逻辑
frontend/
  src/                    Agent Collaboration Console 前端源码
  README.md               前端本地启动、构建和数据 fallback 说明
tests/
  unit/python/            Python Agent 单元测试
  e2e/                    A2A 端到端 smoke 脚本
deploy/scripts/           本地启动脚本
docs/
  architecture/           系统分析和目录规划文档
  experiments/            课题研究和实验说明
configs/                  本地运行配置目录，`configs/config.yaml` 存放密钥并已被 gitignore 忽略
certs/development/        本地实验用证书目录，禁止提交私钥
certs/development/authorization/
                           本地授权中心签名密钥目录，禁止提交私钥
openspec/                 OpenSpec 提案、规格、任务和本地工作流配置
```

根目录关键文件：

```text
AGENTS.md                 项目开发和目录规范
go.mod / go.sum           Go 模块和依赖锁定
pyproject.toml            Python 依赖声明，要求 Python >= 3.14
uv.lock                   Python 依赖锁定
.python-version           当前项目 Python 版本
.gitignore                忽略本地密钥、虚拟环境、缓存和构建产物
```

## 前端控制台

`frontend/` 是科研 Demo 使用的 Agent Collaboration Console，用于展示 Agent Management、Agent Network Topology 和 Request Trace Detail 三个视图。前端优先读取 Go Gateway 的 `/registry/agents`、Agent Card、`/audit/logs` 和 `/authorization/public-key`；网关未启动或接口数据不完整时自动使用 Mock fallback。

安装并启动：

```bash
cd frontend
npm install
npm run dev
```

默认 Vite 代理会把 `/trustmesh-api/*` 转发到 `http://127.0.0.1:8080`。构建检查：

```bash
cd frontend
npm run build
```

最小 Demo 流程：

```text
1. 可选：启动 Agent1、Agent2 和 Go Gateway。
2. 打开前端页面。
3. 在 Agent Management 查看 agent1、agent2、identity-center、authorization-center。
4. 在 Agent Network Topology 查看 A2A Gateway、身份中心、授权中心和财务 Agent 的调用路径。
5. 在 Request Trace Detail 切换 E1001 -> E1001 允许路径和 E1001 -> E1002 拒绝路径。
```

## 最简单 A2A 测试

打开三个终端，按顺序启动服务：

```bash
deploy/scripts/run-agent2.sh
```

```bash
deploy/scripts/run-agent1.sh
```

```bash
deploy/scripts/run-gateway.sh
```

然后在第四个终端执行最小成功路径测试：

```bash
tests/e2e/smoke-self.sh
```

预期结果：

- 返回 `TASK_STATE_COMPLETED`
- metadata 中包含 `"decision": "allow"`
- 文本中包含 `工资汇总` 和 `合计`

这条链路实际验证：

```text
Go demo-client -> Go Gateway /agents/agent1 -> Python Agent1 -> Python Agent2 -> 工资查询工具
```

使用真实 ADK 请求端 Agent 发起同一条 A2A 链路：

```bash
RUN_ADK_AGENT_A2A=1 tests/test_trustmesh_flow.sh
```

该模式会验证 `E1001 -> E1001` 允许路径和 `E1001 -> E1002` 拒绝路径。脚本会从 `configs/config.yaml` 读取 `deepseekApiKey` 注入本地模型环境变量，但测试输出不会打印密钥或原始配置。

## 身份中心和证书

初始化本地演示 CA：

```bash
deploy/scripts/init-demo-ca.sh
```

为 Agent1 和 Agent2 注册身份并签发本地证书：

```bash
deploy/scripts/issue-demo-agent-certs.sh
```

Agent 也可以通过身份中心 A2A RPC 主动申请入网材料。先启动网关：

```bash
PKI_STORE=certs/development deploy/scripts/run-gateway.sh
```

然后调用入网 RPC，并把返回的私钥和证书保存到本地文件：

```bash
go run ./cmd/demo-client \
  --mode enroll-agent \
  --agent-id agent9 \
  --agent-name "测试 Agent9" \
  --department "测试部" \
  --employee-id E9009 \
  --key-out /tmp/trustmesh-agent9/agent.key.pem \
  --cert-out /tmp/trustmesh-agent9/agent.cert.pem
```

这条路径实际调用：

```text
demo-client -> Go Gateway /agents/identity-center -> identity-center A2A executor -> 本地 CA 签发 -> 返回 private_key_pem + certificate_pem
```

查看 Agent1 的证书摘要：

```bash
go run ./cmd/identity-center show-agent --agent-id agent1
```

校验证书：

```bash
go run ./cmd/identity-center verify-agent \
  --agent-id agent1 \
  --cert certs/development/agents/agent1/agent.cert.pem
```

证书只绑定 Agent 身份，不携带 `query_salary`、目标 Agent、工资数据范围或策略结果。业务权限仍由 Go Gateway 中的授权中心基于 AgentID 和权限表判定。

开启证书认证的 A2A smoke 流程：

```bash
deploy/scripts/run-agent2.sh
deploy/scripts/run-agent1.sh
REQUIRE_AGENT_CERT=1 deploy/scripts/run-gateway.sh
```

然后执行：

```bash
tests/e2e/smoke-cert-self.sh
```

这条链路会把 Agent1 证书附加到 demo-client 请求中，网关先验证证书身份，再执行授权中心判断和 A2A 路由。

## 授权中心和授权凭证

授权凭证用于把授权中心的判断结果可信传递到目标 Agent。证书仍只证明 Agent 身份；凭证由授权中心私钥签名，包含 `subject_agent_id`、`target_agent_id`、允许工具、允许 action、数据范围和过期时间。Agent2 在开启验签模式后，会在执行 `salary_query` 前验证 `authorization_credential`。

初始化授权中心签名密钥：

```bash
deploy/scripts/init-authorization-keys.sh
```

导出授权中心公钥：

```bash
deploy/scripts/export-authorization-public-key.sh
```

直接通过 A2A RPC 向授权中心申请一张工资查询凭证：

```text
前置条件：已执行 init-demo-ca、issue-demo-agent-certs、init-authorization-keys，并已启动 Go Gateway。
```

```bash
go run ./cmd/demo-client \
  --mode issue-credential \
  --agent-cert certs/development/agents/agent1/agent.cert.pem \
  --target-employee-id E1001 \
  --credential-out /tmp/trustmesh-authz.credential
```

启动启用授权凭证的完整链路：

```bash
deploy/scripts/init-demo-ca.sh
deploy/scripts/issue-demo-agent-certs.sh
deploy/scripts/init-authorization-keys.sh
```

```bash
REQUIRE_AUTHORIZATION_CREDENTIAL=1 deploy/scripts/run-agent2.sh
```

```bash
AUTHORIZATION_STORE=certs/development/authorization deploy/scripts/run-gateway.sh
```

```bash
REQUEST_AUTHORIZATION_CREDENTIAL=1 \
AGENT_CERT=certs/development/agents/agent1/agent.cert.pem \
deploy/scripts/run-agent1.sh
```

一键运行授权凭证端到端验证：

```bash
RUN_AUTHZ_CREDENTIAL_A2A=1 tests/test_trustmesh_flow.sh
```

该分支会验证：

- Agent1 真实调用 `/agents/authorization-center` 申请凭证；
- Agent1 将 `authorization_credential` 附加给 Agent2；
- Agent2 使用授权中心公钥验签后允许本人查询；
- 缺失凭证、伪造凭证、过期凭证、工具不匹配、action 不匹配和数据范围不匹配都会被拒绝。

## 拒绝路径测试

验证研发人员 `E1001` 查询他人 `E1002` 工资会被拒绝：

```bash
tests/e2e/smoke-denied.sh
```

预期结果：

- 返回 `TASK_STATE_FAILED`
- metadata 中包含 `"decision": "deny"`
- reason 为 `salary_query_limited_to_self`

## 常用端点

```text
GET  /healthz
GET  /registry/agents
GET  /agents/agent1/.well-known/agent-card.json
GET  /agents/agent2/.well-known/agent-card.json
GET  /agents/identity-center/.well-known/agent-card.json
GET  /agents/authorization-center/.well-known/agent-card.json
POST /agents/agent1
POST /agents/agent2
POST /agents/identity-center
POST /agents/authorization-center
GET  /audit/logs
POST /identity/ca/init
POST /identity/agents
POST /identity/agents/{agent_id}/certificate
GET  /identity/agents/{agent_id}/certificate
POST /identity/verify
POST /authorization/keys/init
GET  /authorization/public-key
```

`/identity/*` 和 `/authorization/*` 是本地路径验证管理接口，仅允许 loopback 本地访问；进入生产形态前必须增加操作员认证和访问控制。

## Secret-Safe 检查

检查注册表、Agent Card 和审计日志是否暴露常见敏感字段名或本地配置路径：

```bash
tests/e2e/check-secret-safe.sh
```

身份中心 CLI 输出和 smoke 测试只展示证书摘要，不打印 PEM 私钥：

```bash
tests/e2e/smoke-identity-center.sh
tests/e2e/smoke-identity-rpc-enrollment.sh
```

## 单元测试

```bash
go test ./...
.venv/bin/python -m unittest discover -s tests/unit/python
```

## 本地密钥规则

`configs/config.yaml` 只用于本地运行时读取，不能提交到仓库，也不能复制到大模型提示词、Agent Card、审计日志、OpenSpec 文档或 HTTP 响应中。

私钥、API key、token、password、credential 等敏感值只应留在本地配置文件中。

`certs/development/`、`certs/development/authorization/`、`*.key.pem`、`*.authz.key.pem` 和其他私钥文件已在 `.gitignore` 中忽略。Agent 入网 RPC 会按当前原型验证要求把新生成的 Agent 私钥和证书返回给调用方；授权凭证申请 RPC 只返回短期 signed credential 和非敏感摘要。除此之外，私钥不得进入普通 HTTP 管理响应、Agent Card、审计日志或模型可见上下文。
