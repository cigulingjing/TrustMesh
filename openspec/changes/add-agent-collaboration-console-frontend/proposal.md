## Why

当前后端已经完成 A2A Gateway、Identity Center、Authorization Center、Agent1 和 Agent2 的路径验证，但缺少适合汇报演示的可视化入口。需要建设一个前端 Demo Console，将 Agent 入网、可信身份、授权凭证、跨域调用和审计结果以清晰流程展示出来。

## What Changes

- 新增 `Agent Collaboration Console` 前端应用，用于展示企业智能体协作平台的核心链路。
- 新增 Agent Management 页面，展示 Agent 身份、部门、状态、能力和证书摘要。
- 新增 Agent Network Topology 页面，展示 Research Agent、Finance Agent、A2A Gateway、Identity Center 和 Authorization Center 的关系。
- 新增 Request Trace Detail 页面，展示一次工资查询协作中的身份认证、权限检查、授权凭证、Agent 调用和审计结果。
- 前端优先使用当前 Go Gateway 已有接口读取注册表和审计日志；后端接口不足处使用清晰的 Mock 数据兜底。
- 不实现用户登录、复杂策略配置后台、真实证书生成、真实 Agent 执行编排或大模型聊天窗口。

## Capabilities

### New Capabilities

- `agent-collaboration-console`: 面向科研 Demo 的前端可视化控制台，展示 Agent 网络、可信身份、授权控制和请求链路。

### Modified Capabilities

- 无。

## Impact

- 新增前端工程目录，包含 React、TypeScript、Ant Design、React Flow 和 Tailwind CSS 配置。
- 新增前端数据模型、API client、Mock 数据、页面组件和展示组件。
- 可能需要 README 增补前端启动和 Demo 使用说明。
- 不修改当前 A2A Gateway、Identity Center、Authorization Center 和 Agent 后端业务逻辑。
