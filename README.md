# TrustMesh

TrustMesh 是一个面向企业数据隔离智能体协作平台的路径验证原型。当前实现围绕“研发人员查询本人工资，不能查询他人工资”的场景，验证 Agent 身份、授权中心、A2A 协作、Go Gateway 和审计日志的逻辑闭环。

## 当前拓扑

当前实现由三个本地服务组成：

- Python Agent2：运行在 `127.0.0.1:9002`，财务部门 Agent，封装工资查询工具和本人数据访问规则。
- Python Agent1：运行在 `127.0.0.1:9001`，研发部门 Agent，通过 A2A 调用 Agent2。
- Go Gateway：运行在 `127.0.0.1:8080`，统一外部入口，负责 Agent 注册表、网关层授权、A2A 路由和审计日志。

Python 服务使用 Python 3.14 和当前根目录 `.venv`。Go Gateway 使用 `github.com/a2aproject/a2a-go/v2` 提供 A2A JSON-RPC client/server 能力。

## 目录说明

```text
cmd/
  trustmesh/              Go Gateway 启动入口
  demo-client/            最小 A2A smoke 客户端
src/trustmesh/
  gateway/                Go Gateway 请求入口、路由、授权编排和远端 A2A 转发
  registry/               Agent Card 和 Agent 注册发现输出
  authorization/          权限模型、授权中心和审计记录
  a2a/                    Go 侧 A2A client adapter
  config/                 Go Gateway 配置模型
  models/                 Go 公共数据模型和常量
agents/
  research_agent/         Python Agent1，研发部门实验 Agent
  finance_agent/          Python Agent2，财务部门实验 Agent
  requester_agent/        Python ADK 请求端 Agent，用于替代 demo-client 发起 A2A 测试
  common/                 Python Agent 共享 A2A、ADK、配置和工具逻辑
tests/
  unit/python/            Python Agent 单元测试
  e2e/                    A2A 端到端 smoke 脚本
deploy/scripts/           本地启动脚本
docs/
  architecture/           系统分析和目录规划文档
  experiments/            课题研究和实验说明
configs/                  本地运行配置目录，`configs/config.yaml` 存放密钥并已被 gitignore 忽略
certs/development/        本地实验用证书目录，禁止提交私钥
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
POST /agents/agent1
POST /agents/agent2
GET  /audit/logs
```

## Secret-Safe 检查

检查注册表、Agent Card 和审计日志是否暴露常见敏感字段名或本地配置路径：

```bash
tests/e2e/check-secret-safe.sh
```

## 单元测试

```bash
go test ./...
.venv/bin/python -m unittest discover -s tests/unit/python
```

## 本地密钥规则

`configs/config.yaml` 只用于本地运行时读取，不能提交到仓库，也不能复制到大模型提示词、Agent Card、审计日志、OpenSpec 文档或 HTTP 响应中。

私钥、API key、token、password、credential 等敏感值只应留在本地配置文件中。
