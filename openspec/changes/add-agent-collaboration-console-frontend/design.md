## Context

当前 TrustMesh 后端已具备 A2A Gateway、Identity Center、Authorization Center、Research Agent 和 Finance Agent 的本地路径验证能力。汇报 Demo 需要一个独立前端，将这些后端能力以“Agent 注册、身份认证、网络接入、权限控制、安全协作”的顺序展示出来。

现有后端接口可提供注册表、Agent Card、审计日志、Identity/Authorization 管理接口和 A2A JSON-RPC 入口，但没有专门为前端聚合 Demo 数据的 API。前端需要优先读取已有接口，并在接口未启动或数据不完整时使用 Mock 数据保持演示可用。

## Goals / Non-Goals

**Goals:**

- 建设 `Agent Collaboration Console`，作为科研汇报使用的前端 Demo。
- 提供三个核心页面：Agent Management、Agent Network Topology、Request Trace Detail。
- 展示 Agent 身份、证书摘要、能力列表、A2A Gateway、Identity Center、Authorization Center、授权凭证和审计结果。
- 支持从 Go Gateway 读取 `/registry/agents`、`/audit/logs`、Agent Card 和授权/身份中心公开信息。
- 后端未启动或接口缺字段时，前端必须使用结构化 Mock 数据降级展示。
- 代码结构清晰，函数和关键组件具备简短注释。

**Non-Goals:**

- 不实现用户登录、租户体系、复杂权限配置后台。
- 不在前端生成真实证书、私钥或授权凭证。
- 不新增大模型聊天窗口。
- 不要求前端直接驱动真实 Agent 执行流程；Request Trace 以可视化展示和已有测试链路结果为主。
- 不修改现有 Go Gateway、Identity Center、Authorization Center 和 Python Agent 的核心后端逻辑。

## Decisions

### 1. 前端目录采用 `frontend/`

选择在仓库根目录新增 `frontend/`，集中放置 React 应用、依赖声明、构建配置、源码和样式。该目录与 `src/trustmesh/`、`agents/`、`tests/` 保持边界清晰，避免把前端代码混入后端模块。

替代方案是放入 `src/trustmesh/frontend`，但这会模糊 Go 后端源代码边界，不符合当前目录规范。

### 2. 技术栈采用 React + TypeScript + Vite

使用 React 和 TypeScript 满足提示词要求，使用 Vite 降低原型启动成本。页面状态以本地 React state 和轻量 hooks 管理，不引入复杂状态管理库。

替代方案是 Next.js，但当前 Demo 不需要服务端渲染、路由约定和部署框架，Vite 更适合一周路径验证。

### 3. UI 使用 Ant Design，拓扑使用 React Flow

Ant Design 提供表格、Tabs、Timeline、Descriptions、Badge、Card、Segmented 等组件，适合做信息密集但清晰的演示控制台。React Flow 用于 Agent Network Topology，展示 Agent、Gateway、Identity Center 和 Authorization Center 的关系。

替代方案是纯 Tailwind 自绘全部组件，但会增加实现成本，并降低表格、Timeline 和交互状态的一致性。

### 4. 数据访问采用 API client + Mock fallback

前端数据层封装为 `services/trustmeshApi.ts` 和 `data/mockData.ts`：

- Gateway 在线时读取 `/registry/agents`、`/audit/logs`、`/agents/*/.well-known/agent-card.json`、`/authorization/public-key`。
- 请求失败、接口缺失或字段不足时返回 Mock 数据。
- Mock 数据必须贴合当前后端场景：`agent1` 研发 Agent、`agent2` 财务 Agent、`identity-center`、`authorization-center`、`query_salary`、`authorization_credential`。

该设计保证演示现场即使后端没有全部启动，也能完整展示核心链路。

### 5. 前端只展示非敏感摘要

前端不得展示私钥、API key、完整授权凭证、完整证书 PEM 或 `configs/config.yaml` 内容。证书、授权凭证和审计信息只展示摘要字段，例如 subject、issuer、validity、fingerprint、credential status、policy decision 和 reason。

### 6. Request Trace 使用固定场景驱动

Request Trace Detail 页面围绕当前已实现工资查询链路：

```text
Research Agent -> A2A Gateway -> Identity Center -> Authorization Center -> Finance Agent -> salary_query
```

页面展示两个结果：`E1001 -> E1001` 允许路径和 `E1001 -> E1002` 拒绝路径。若后端审计日志存在，则优先映射真实 audit logs；否则使用 Mock trace。

## Risks / Trade-offs

- [Risk] 后端缺少面向前端的聚合 API，直接读取多个接口可能字段不稳定。→ Mitigation：前端定义稳定 View Model，并对后端响应做 normalize，失败时使用 Mock fallback。
- [Risk] React Flow 和 Ant Design 依赖会增加前端依赖体积。→ Mitigation：仅用于 Demo 控制台，不影响后端路径验证；构建产物不提交到后端运行路径。
- [Risk] 前端容易被误解为管理后台。→ Mitigation：页面文案和布局聚焦协作流程展示，不实现复杂 CRUD 和策略编辑。
- [Risk] 展示凭证和证书时误泄露敏感数据。→ Mitigation：前端数据模型不保存私钥字段，API normalize 层过滤 PEM、private key、API key 和 credential 原文。

## Migration Plan

1. 新增 `frontend/` 工程，不影响现有后端启动和测试。
2. 实现前端 Mock 数据和 API fallback。
3. 增加 README 前端启动说明。
4. 本地验证 `npm run build` 和页面主要流程。
5. 回滚时删除 `src/frontend/` 和 README 前端说明即可，不影响后端。

## Open Questions

- 是否需要前端按钮触发真实 `demo-client` 或 A2A 请求。当前提案不实现，保留为后续增强。
- 是否需要 Go Gateway 提供专门的 `/demo/trace` 聚合接口。当前提案不修改后端，前端先自行 normalize。
