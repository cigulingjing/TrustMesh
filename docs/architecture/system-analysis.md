# 系统分析文档

## 一、场景说明

本场景用于验证“面向企业数据隔离的智能体协作平台”的核心逻辑闭环。

研发人员通过研发部门 Agent1 发起工资查询请求，财务部门 Agent2 封装工资查询能力。研发人员只允许查询自己的工资情况，不能查询其他人员的工资情况。工资原始数据始终保留在财务部门数据域内，Go 网关不保存工资表，也不做兜底数据查询。

本阶段是路径验证实现：证书用于建立 Agent 身份，权限不写入证书；授权中心以 AgentID 为主体维护 Agent 身份、状态和访问权限。当前代码中授权中心为演示用内存实现，后续可替换为数据库表。

## 二、参与角色

| 角色 | 说明 |
| --- | --- |
| 研发人员 | 原始业务用户，发起工资查询请求 |
| Go 平台网关 | 统一外部入口，负责 Agent 注册表、网关层授权、A2A 路由和审计日志 |
| 授权中心 | 根据 AgentID、目标 Agent、目标能力和 action 进行网关层授权判定 |
| Agent1 | Python ADK 风格研发部门智能体，代表研发人员发起跨部门 A2A 请求 |
| Agent2 | Python ADK 风格财务部门智能体，封装工资查询能力 |
| 工资查询工具 | Agent2 内部工具，只能在数据级规则通过后访问工资数据 |
| 财务数据域 | 保存工资原始数据，数据不离开财务部门边界 |

## 三、核心授权逻辑

本场景采用分层授权机制：

1. 身份层：证书用于证明 Agent 身份，证书不承载业务权限。
2. 网关层：Go 网关判断 Agent1 是否可以访问 Agent2 的 `query_salary` 能力。
3. 数据级：Agent2 判断 `source_employee_id` 是否等于 `target_employee_id`，只允许查询本人数据。

允许条件如下：

1. `source_agent_id == agent1`；
2. `target_agent_id == agent2`；
3. Agent1 和 Agent2 状态正常；
4. 授权中心存在 `agent1 -> agent2 -> query_salary` 的 allow 权限；
5. `source_employee_id == target_employee_id`。

任一条件不满足时，请求失败并记录审计日志。

## 四、流程图

```mermaid
flowchart TD
    U[研发人员] --> C[客户端构造 A2A SendMessage<br/>source_agent_id=agent1<br/>source_employee_id=E1001<br/>target_employee_id=E1001 或 E1002<br/>action=query_salary]
    C --> GW[Go 平台网关<br/>/agents/agent1]

    GW --> AC[授权中心<br/>校验 agent1 是否可访问 agent2/query_salary]
    AC --> GWD{网关层是否允许}
    GWD -- 否 --> X1[网关返回失败<br/>记录 deny 审计]

    GWD -- 是 --> A1[Python Agent1<br/>研发部门 Agent]
    A1 --> A1C[保留授权上下文<br/>补全 target_agent_id=agent2]
    A1C --> A2[Python Agent2<br/>财务部门 Agent]

    A2 --> D{数据级规则<br/>source_employee_id == target_employee_id}
    D -- 否 --> X2[Agent2 返回拒绝<br/>reason=salary_query_limited_to_self]
    X2 --> A1D[Agent1 传播下游拒绝]
    A1D --> GWDENY[Go 网关返回失败<br/>记录 deny 审计]

    D -- 是 --> T[Agent2 调用工资查询工具]
    T --> DB[财务数据域<br/>按 target_employee_id 查询]
    DB --> R[授权范围内工资汇总]
    R --> A2OK[Agent2 返回成功结果]
    A2OK --> A1OK[Agent1 返回跨部门协作结果]
    A1OK --> GWOK[Go 网关返回完成态<br/>记录 allow 审计]
    GWOK --> U
```

## 五、时序图

```mermaid
sequenceDiagram
    autonumber
    participant U as 研发人员
    participant C as 客户端
    participant GW as Go 平台网关
    participant AC as 授权中心
    participant A1 as Python Agent1
    participant A2 as Python Agent2
    participant DB as 财务数据域
    participant LOG as 审计日志

    U->>C: 发起工资查询
    C->>GW: A2A SendMessage 到 /agents/agent1
    GW->>GW: 提取 source_agent_id、source_employee_id、target_employee_id、action
    GW->>AC: 校验 agent1 -> agent2 -> query_salary

    alt 网关层无权限
        AC-->>GW: deny
        GW->>LOG: 记录 deny 和原因
        GW-->>C: TASK_STATE_FAILED
        C-->>U: 返回无权限
    else 网关层允许
        AC-->>GW: allow
        GW->>A1: A2A SendMessage 到 Python Agent1
        A1->>A1: 保留并补全授权 metadata
        A1->>A2: A2A SendMessage 到 Python Agent2
        A2->>A2: 判断 source_employee_id 是否等于 target_employee_id

        alt 查询他人工资
            A2-->>A1: TASK_STATE_FAILED<br/>salary_query_limited_to_self
            A1-->>GW: 传播下游拒绝
            GW->>LOG: 记录 deny 和下游原因
            GW-->>C: TASK_STATE_FAILED
            C-->>U: 返回拒绝原因
        else 查询本人工资
            A2->>DB: 查询本人薪资汇总
            DB-->>A2: 返回授权范围内数据
            A2-->>A1: TASK_STATE_COMPLETED
            A1-->>GW: 返回跨部门协作结果
            GW->>LOG: 记录 allow 和任务信息
            GW-->>C: TASK_STATE_COMPLETED
            C-->>U: 展示本人工资结果
        end
    end
```

## 六、验证目标

通过该场景需要验证以下能力：

1. Agent 可以基于身份信息进入统一网关；
2. 权限由授权中心集中管理，而不是写入证书；
3. Go 网关可以在远程 A2A 路由前完成确定性授权；
4. Agent1 可以通过 A2A 调用 Agent2；
5. Agent2 可以执行本人数据访问规则；
6. 财务原始数据不进入 Go 网关；
7. 成功访问、业务拒绝和下游失败均可被审计追踪；
8. `configs/config.yaml` 中的私钥、API key、token 等敏感信息只在本地运行时读取，不进入提示词、Agent Card、审计日志或 HTTP 响应。
