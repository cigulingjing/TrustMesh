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
| 身份认证中心 | 维护本地 CA、Agent 身份注册信息、证书签发记录和证书状态 |
| 授权中心 | 根据 AgentID、目标 Agent、目标能力、action 和数据范围签发短期授权凭证 |
| Agent1 | Python ADK 风格研发部门智能体，代表研发人员发起跨部门 A2A 请求，并可向授权中心申请凭证 |
| Agent2 | Python ADK 风格财务部门智能体，封装工资查询能力，并可在工具执行前验证授权凭证 |
| 工资查询工具 | Agent2 内部工具，只能在数据级规则通过后访问工资数据 |
| 财务数据域 | 保存工资原始数据，数据不离开财务部门边界 |

## 三、核心授权逻辑

本场景采用分层授权机制：

1. 身份层：证书用于证明 Agent 身份，证书不承载业务权限。
2. 网关层：Go 网关判断 Agent1 是否可以访问 Agent2 的 `query_salary` 能力。
3. 授权凭证层：Agent1 使用自身证书向授权中心申请短期凭证，Agent2 使用授权中心公钥验签。
4. 数据级：Agent2 判断 `source_employee_id` 是否等于 `target_employee_id`，只允许查询本人数据。

允许条件如下：

1. `source_agent_id == agent1`；
2. `target_agent_id == agent2`；
3. Agent1 和 Agent2 状态正常；
4. 授权中心存在 `agent1 -> agent2 -> query_salary` 的 allow 权限；
5. 启用授权凭证模式时，`authorization_credential` 签名、有效期、subject、target、tool、action 和数据范围均合法；
6. `source_employee_id == target_employee_id`。

任一条件不满足时，请求失败并记录审计日志。

## 四、身份入网与证书签发

身份认证中心采用本地演示 PKI：

1. 初始化本地 CA，生成 `ca.key.pem` 和 `ca.cert.pem`；
2. Agent 通过身份中心 A2A JSON-RPC 入口 `/agents/identity-center` 发起入网申请；
3. 身份中心注册 Agent 身份记录，保存 AgentID、AgentName、Department、EmployeeID 和 Status；
4. 为 active Agent 生成 ECDSA P-256 密钥对；
5. 使用本地 CA 签发 X.509 Agent 证书；
6. 在证书 Subject 和自定义 Extension 中绑定 AgentID；
7. 将 Agent 私钥、Agent 证书、身份记录和签发记录保存到 `certs/development/`；
8. A2A 入网 RPC 将新生成的 `private_key_pem` 和 `certificate_pem` 返回给申请 Agent；
9. 证书状态保存在本地签发记录中，可标记为 revoked。

证书内容只用于身份认证，不包含 `query_salary`、目标 Agent、工资数据范围或策略决策。权限变更不需要重新签发证书，仍由授权中心集中控制。

当前实现同时提供身份中心 A2A RPC、`cmd/identity-center` CLI 和 `/identity/*` 本地 HTTP 管理接口。A2A RPC 用于体现 Agent 主动入网申请过程；CLI 和 HTTP 管理接口用于初始化 CA、调试和查看摘要。HTTP 管理接口只用于本地路径验证，仅允许 loopback 请求；进入生产环境前必须增加操作员认证、审计和访问控制。入网 RPC 返回私钥是当前原型为了验证路径的设计，生产化应改为 Agent 本地生成私钥并提交 CSR。

```mermaid
flowchart TD
    OP[平台操作员] --> CA[identity-center init-ca<br/>初始化本地 CA]
    CA --> CAF[certs/development/ca<br/>ca.key.pem<br/>ca.cert.pem]

    AG[新 Agent] --> RPC[A2A SendMessage<br/>/agents/identity-center<br/>operation=enroll_agent]
    RPC --> REG[身份中心注册 Agent 身份]
    REG --> IDR[identity.json<br/>AgentID/Name/Department/EmployeeID/Status]
    REG --> KP[生成 Agent 密钥对]
    KP --> SIGN[本地 CA 签发 Agent 证书]
    SIGN --> EXT[证书绑定 AgentID<br/>Subject CN + 自定义 Extension]
    EXT --> STORE[certs/development/agents/agent_id<br/>agent.key.pem<br/>agent.cert.pem]
    SIGN --> ISSUED[issued-certs.json<br/>serial/fingerprint/status]
    STORE --> RET[RPC 响应返回<br/>private_key_pem<br/>certificate_pem]
    RET --> AG
```

### Agent 入网时序

```mermaid
sequenceDiagram
    autonumber
    participant OP as 平台操作员
    participant AG as 新 Agent
    participant GW as Go Gateway
    participant IC as 身份认证中心
    participant CA as 本地 CA
    participant FS as certs/development

    OP->>IC: init-ca 初始化本地 CA
    AG->>GW: A2A SendMessage /agents/identity-center<br/>operation=enroll_agent<br/>AgentID/Name/Department/EmployeeID
    GW->>IC: 路由到 identity-center executor
    IC->>FS: 保存 Agent 身份记录
    IC->>IC: 生成 Agent ECDSA 私钥
    IC->>CA: 使用 CA 私钥签发 X.509 证书
    CA-->>IC: 返回签名证书
    IC->>FS: 保存 agent.key.pem、agent.cert.pem、issued-certs.json
    IC-->>GW: A2A TASK_STATE_COMPLETED<br/>private_key_pem + certificate_pem
    GW-->>AG: 返回入网材料
```

## 五、授权凭证签发与验签

授权凭证是 `tm-authz-v1.<payload>.<signature>` 形式的短期 compact token。payload 中只包含授权上下文和数据范围，不包含工资金额、原始工资记录、API key 或私钥。授权中心使用本地 ECDSA P-256 私钥签名，Agent2 只需要授权中心公钥即可验证。

当前原型保留兼容开关：Agent2 未开启 `--require-authorization-credential` 时，仍按原有 deterministic metadata 和本人数据规则执行；开启后，缺失、伪造、过期、工具不匹配、action 不匹配和数据范围不匹配都会在工具执行前被拒绝。

```mermaid
flowchart TD
    A1[Agent1 研发 Agent] --> REQ[A2A SendMessage<br/>/agents/authorization-center<br/>subject_agent_id=agent1<br/>target_agent_id=agent2<br/>target_tool=salary_query<br/>action=query_salary<br/>target_employee_id=E1001]
    REQ --> CERT[附带 Agent1 证书<br/>agent_certificate]
    CERT --> GW[Go Gateway]
    GW --> AC[Authorization Center]
    AC --> PKI{校验 Agent1 证书<br/>AgentID 是否匹配}
    PKI -- 否 --> DENY1[拒绝签发<br/>authorization_credential_unauthenticated]
    PKI -- 是 --> POLICY{校验权限和数据范围<br/>agent1 -> agent2/salary_query<br/>employee_id=E1001}
    POLICY -- 否 --> DENY2[拒绝签发<br/>authorization_data_scope_required<br/>或 authorization_credential_data_scope_denied]
    POLICY -- 是 --> SIGN[授权中心私钥签名<br/>生成短期 credential]
    SIGN --> TOKEN[返回 authorization_credential<br/>和非敏感 credential summary]
    TOKEN --> A1
    A1 --> A2[Agent1 调用 Agent2<br/>metadata 附带 authorization_credential]
    A2 --> VERIFY{Agent2 使用授权中心公钥验签<br/>检查 expiry/tool/action/data_scope}
    VERIFY -- 否 --> DENY3[Agent2 拒绝<br/>不调用工资工具]
    VERIFY -- 是 --> TOOL[调用 salary_query 工具]
```

### 授权凭证时序

```mermaid
sequenceDiagram
    autonumber
    participant C as 客户端
    participant GW as Go Gateway
    participant A1 as Python Agent1
    participant AC as 授权中心
    participant PKI as 身份认证中心
    participant A2 as Python Agent2
    participant TOOL as 工资查询工具

    C->>GW: A2A SendMessage /agents/agent1<br/>source_employee_id=E1001<br/>target_employee_id=E1001
    GW->>A1: 路由到 Agent1
    A1->>GW: A2A SendMessage /agents/authorization-center<br/>附带 Agent1 证书和授权申请 metadata
    GW->>AC: 调用 authorization-center executor
    AC->>PKI: 校验 Agent1 证书和 AgentID 绑定
    PKI-->>AC: certificate_valid
    AC->>AC: 校验 Agent 权限、目标工具、action 和员工数据范围
    AC-->>A1: TASK_STATE_COMPLETED<br/>authorization_credential
    A1->>A2: A2A SendMessage<br/>附带 authorization_credential
    A2->>A2: 使用授权中心公钥验签并检查声明
    alt 凭证无效或范围不匹配
        A2-->>A1: TASK_STATE_FAILED<br/>authorization_credential_* reason
        A1-->>GW: 传播拒绝结果
        GW-->>C: TASK_STATE_FAILED
    else 凭证合法
        A2->>TOOL: 执行 salary_query
        TOOL-->>A2: 返回授权范围内工资汇总
        A2-->>A1: TASK_STATE_COMPLETED
        A1-->>GW: 返回跨部门协作结果
        GW-->>C: TASK_STATE_COMPLETED
    end
```

## 六、流程图

```mermaid
flowchart TD
    U[研发人员] --> C[客户端构造 A2A SendMessage<br/>source_agent_id=agent1<br/>source_employee_id=E1001<br/>target_employee_id=E1001 或 E1002<br/>action=query_salary]
    C --> GW[Go 平台网关<br/>/agents/agent1]

    GW --> CERT{证书认证是否开启}
    CERT -- 是 --> PKI[身份认证中心<br/>校验证书链/有效期/AgentID/状态]
    PKI --> CERTOK{证书是否有效}
    CERTOK -- 否 --> X0[网关返回失败<br/>记录认证失败审计]
    CERT -- 否 --> AC
    CERTOK -- 是 --> AC[授权中心<br/>校验 agent1 是否可访问 agent2/query_salary]
    AC --> GWD{网关层是否允许}
    GWD -- 否 --> X1[网关返回失败<br/>记录 deny 审计]

    GWD -- 是 --> A1[Python Agent1<br/>研发部门 Agent]
    A1 --> A1C[保留授权上下文<br/>补全 target_agent_id=agent2]
    A1C --> AUTHZ{是否启用授权凭证}
    AUTHZ -- 是 --> AR[Agent1 向授权中心申请<br/>authorization_credential]
    AR --> ARC{凭证是否签发成功}
    ARC -- 否 --> X3[Agent1 返回失败<br/>记录授权凭证申请失败]
    ARC -- 是 --> A2C[Agent1 携带 authorization_credential<br/>调用 Agent2]
    AUTHZ -- 否 --> A2[Python Agent2<br/>财务部门 Agent]
    A2C --> A2

    A2 --> VC{Agent2 是否要求凭证}
    VC -- 是 --> VK{验签/有效期/工具/action/数据范围是否通过}
    VK -- 否 --> X4[Agent2 返回拒绝<br/>authorization_credential_*]
    VC -- 否 --> D
    VK -- 是 --> D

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

## 七、时序图

```mermaid
sequenceDiagram
    autonumber
    participant U as 研发人员
    participant C as 客户端
    participant GW as Go 平台网关
    participant PKI as 身份认证中心
    participant AC as 授权中心
    participant A1 as Python Agent1
    participant A2 as Python Agent2
    participant DB as 财务数据域
    participant LOG as 审计日志

    U->>C: 发起工资查询
    C->>GW: A2A SendMessage 到 /agents/agent1<br/>可附带 Agent 证书
    GW->>GW: 提取 source_agent_id、source_employee_id、target_employee_id、action

    opt 开启证书认证
        GW->>PKI: 校验证书链、有效期、AgentID 绑定和证书状态
        alt 证书无效
            PKI-->>GW: deny
            GW->>LOG: 记录认证失败原因
            GW-->>C: TASK_STATE_FAILED
            C-->>U: 返回身份认证失败
        else 证书有效
            PKI-->>GW: authenticated_agent=agent1
        end
    end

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

## 八、验证目标

通过该场景需要验证以下能力：

1. Agent 可以基于身份信息进入统一网关；
2. 身份认证中心可以初始化本地 CA、注册 Agent、签发证书和验证证书；
3. 证书只携带身份，不携带业务权限；
4. 权限由授权中心集中管理，而不是写入证书；
5. Go 网关可以在远程 A2A 路由前完成证书认证和确定性授权；
6. Agent1 可以通过 A2A 调用授权中心申请短期授权凭证；
7. Agent1 可以将授权凭证作为 A2A metadata 传递给 Agent2；
8. Agent2 可以使用授权中心公钥验证凭证签名、有效期、目标工具、action 和数据范围；
9. Agent2 可以执行本人数据访问规则；
10. 财务原始数据不进入 Go 网关；
11. 成功访问、身份认证失败、凭证验证失败、业务拒绝和下游失败均可被审计追踪；
12. `configs/config.yaml` 中的私钥、API key、token 等敏感信息只在本地运行时读取，不进入提示词、Agent Card、审计日志或 HTTP 响应。
13. Agent 入网 RPC 可以返回新生成的 Agent 私钥和证书，用于验证“Agent 主动申请身份材料”的路径。
14. 除入网 RPC 外，`certs/development/` 中的 CA 私钥、Agent 私钥和授权中心签名私钥不进入普通 HTTP 管理响应、Agent Card、审计日志或模型可见上下文。
