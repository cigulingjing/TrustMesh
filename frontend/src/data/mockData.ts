import type {
  AuditEntry,
  AuthorizationKeySummary,
  CertificateSummary,
  ConsoleData,
  TopologyNodeModel,
  Trace,
  TraceStep,
  TrustMeshAgent,
} from '../types/trustmesh';

const demoDate = '2026-07-26';

/**
 * 构造 Demo 使用的证书摘要，不包含 PEM 正文或私钥。
 */
function certificateSummary(agentId: string, organization: string, capabilityScope: string): CertificateSummary {
  return {
    subject: `CN=${agentId}`,
    issuer: 'TrustMesh Demo Root CA',
    organization,
    capabilityScope,
    validFrom: '2026-07-01',
    validTo: '2027-07-01',
    status: 'VALID',
    fingerprint: `sha256:${agentId.replaceAll('-', '').slice(0, 12).padEnd(12, '0')}`,
  };
}

/**
 * 生成固定演示链路中的 Trace step。
 */
function traceStep(
  id: string,
  title: string,
  actor: string,
  status: 'success' | 'failed' | 'pending',
  decision: string,
  reason: string,
  description: string,
  durationMs: number,
): TraceStep {
  return {
    id,
    title,
    actor,
    description,
    status,
    decision,
    reason,
    durationMs,
    evidence: `${actor} / ${reason}`,
  };
}

export const mockAgents: TrustMeshAgent[] = [
  {
    id: 'agent1',
    name: 'Research Agent',
    domain: 'Research Department',
    status: 'ONLINE',
    createdAt: demoDate,
    capabilities: [
      {
        id: 'query_own_salary',
        name: '查询本人工资',
        description: '通过财务 Agent 查询研发人员本人薪资汇总。',
        tags: ['A2A', 'research', 'salary'],
      },
    ],
    certificate: certificateSummary('agent1', '研发部', 'salary.query.request'),
    gatewayUrl: 'http://127.0.0.1:8080/agents/agent1',
    remoteUrl: 'http://127.0.0.1:9001',
    responsibilities: ['代表研发人员发起跨域请求', '申请授权凭证', '转发 A2A 请求到财务 Agent'],
  },
  {
    id: 'agent2',
    name: 'Finance Agent',
    domain: 'Finance Department',
    status: 'ONLINE',
    createdAt: demoDate,
    capabilities: [
      {
        id: 'salary_query',
        name: '工资查询',
        description: '在财务域内执行本人薪资汇总查询。',
        tags: ['finance', 'salary', 'protected-tool'],
      },
    ],
    certificate: certificateSummary('agent2', '财务部', 'salary.query.execute'),
    gatewayUrl: 'http://127.0.0.1:8080/agents/agent2',
    remoteUrl: 'http://127.0.0.1:9002',
    responsibilities: ['封装工资查询工具', '验证授权中心签发的凭证', '执行本人数据访问规则'],
  },
  {
    id: 'identity-center',
    name: 'Identity Center',
    domain: 'Platform Identity Domain',
    status: 'PLATFORM',
    createdAt: demoDate,
    capabilities: [
      {
        id: 'enroll_agent',
        name: 'Agent 入网签发',
        description: '注册 Agent 身份并签发本地演示证书。',
        tags: ['PKI', 'certificate', 'identity'],
      },
    ],
    certificate: certificateSummary('identity-center', '平台身份域', 'certificate.issue'),
    gatewayUrl: 'http://127.0.0.1:8080/agents/identity-center',
    responsibilities: ['维护本地 CA', '签发 Agent 证书', '校验证书链和 AgentID 绑定'],
  },
  {
    id: 'authorization-center',
    name: 'Authorization Center',
    domain: 'Platform Authorization Domain',
    status: 'PLATFORM',
    createdAt: demoDate,
    capabilities: [
      {
        id: 'authorization_credential_issue',
        name: '授权凭证签发',
        description: '基于 Agent 身份、工具和数据范围签发短期凭证。',
        tags: ['policy', 'credential', 'ES256'],
      },
    ],
    certificate: certificateSummary('authorization-center', '平台授权域', 'authorization.credential.issue'),
    gatewayUrl: 'http://127.0.0.1:8080/agents/authorization-center',
    responsibilities: ['维护演示权限表', '签发短期授权凭证', '提供验签公钥摘要'],
  },
];

export const mockTopologyNodes: TopologyNodeModel[] = [
  {
    id: 'research',
    label: 'Research Agent',
    type: 'agent',
    domain: 'Research Department',
    status: 'ONLINE',
    endpoint: 'http://127.0.0.1:9001',
    responsibilities: ['A2A requester', 'Credential request', 'Metadata forwarding'],
  },
  {
    id: 'gateway',
    label: 'A2A Gateway',
    type: 'gateway',
    domain: 'TrustMesh Gateway',
    status: 'ONLINE',
    endpoint: 'http://127.0.0.1:8080',
    responsibilities: ['Request routing', 'Identity verify', 'Permission check', 'Audit logging'],
  },
  {
    id: 'identity',
    label: 'Identity Center',
    type: 'identity',
    domain: 'Platform Identity Domain',
    status: 'PLATFORM',
    endpoint: '/agents/identity-center',
    responsibilities: ['Certificate service', 'CA management', 'Agent enrollment'],
  },
  {
    id: 'authorization',
    label: 'Authorization Center',
    type: 'authorization',
    domain: 'Platform Authorization Domain',
    status: 'PLATFORM',
    endpoint: '/agents/authorization-center',
    responsibilities: ['Policy engine', 'Credential signing', 'Public key export'],
  },
  {
    id: 'finance',
    label: 'Finance Agent',
    type: 'agent',
    domain: 'Finance Department',
    status: 'ONLINE',
    endpoint: 'http://127.0.0.1:9002',
    responsibilities: ['Salary tool', 'Credential verification', 'Data-level guard'],
  },
];

export const mockTraces: Trace[] = [
  {
    id: 'salary-self-allowed',
    name: '本人薪资查询允许路径',
    source: 'agent1',
    target: 'agent2',
    action: 'query_salary',
    sourceEmployeeId: 'E1001',
    targetEmployeeId: 'E1001',
    status: 'success',
    decision: 'allow',
    reason: 'salary_query_allowed',
    latencyMs: 23,
    resultSummary: 'Agent2 返回 E1001 的授权范围内薪资汇总。',
    credentialSummary: 'tm-authz-v1 / ES256 / employee_salary:E1001 / 5 min',
    steps: [
      traceStep('request', 'A2A Request', 'Research Agent', 'success', 'accepted', 'metadata_complete', '构造工资查询 metadata 并发送到 Gateway。', 3),
      traceStep('gateway', 'Gateway Route', 'A2A Gateway', 'success', 'allow', 'agent_access_allowed', '网关确认 agent1 可访问 agent2/query_salary。', 4),
      traceStep('identity', 'Identity Check', 'Identity Center', 'success', 'allow', 'agent_certificate_allowed', '授权中心申请凭证前校验 Agent1 证书。', 5),
      traceStep('authorization', 'Authorization Credential', 'Authorization Center', 'success', 'allow', 'authorization_credential_issued', '签发覆盖 salary_query 和 E1001 数据范围的短期凭证。', 6),
      traceStep('verify', 'Credential Verify', 'Finance Agent', 'success', 'allow', 'authorization_credential_allowed', 'Agent2 使用授权中心公钥验证凭证。', 2),
      traceStep('tool', 'Tool Execution', 'salary_query', 'success', 'allow', 'salary_query_allowed', 'source_employee_id 与 target_employee_id 一致，执行工资查询。', 3),
    ],
  },
  {
    id: 'salary-other-denied',
    name: '他人薪资查询拒绝路径',
    source: 'agent1',
    target: 'agent2',
    action: 'query_salary',
    sourceEmployeeId: 'E1001',
    targetEmployeeId: 'E1002',
    status: 'failed',
    decision: 'deny',
    reason: 'authorization_credential_data_scope_denied',
    latencyMs: 18,
    resultSummary: '请求被拒绝，研发人员不能查询 E1002 工资。',
    credentialSummary: 'no credential issued for employee_salary:E1002',
    steps: [
      traceStep('request', 'A2A Request', 'Research Agent', 'success', 'accepted', 'metadata_complete', '构造查询 E1002 的工资请求。', 3),
      traceStep('gateway', 'Gateway Route', 'A2A Gateway', 'success', 'allow', 'agent_access_allowed', '网关层允许 agent1 访问 agent2/query_salary。', 4),
      traceStep('identity', 'Identity Check', 'Identity Center', 'success', 'allow', 'agent_certificate_allowed', 'Agent1 身份有效。', 4),
      traceStep('authorization', 'Authorization Credential', 'Authorization Center', 'failed', 'deny', 'authorization_credential_data_scope_denied', '授权中心拒绝为 E1002 数据范围签发凭证。', 5),
      traceStep('audit', 'Audit Result', 'A2A Gateway', 'failed', 'deny', 'authorization_credential_issue_failed', '拒绝结果进入审计摘要。', 2),
    ],
  },
];

export const mockAuditEntries: AuditEntry[] = [
  {
    auditId: 'audit-0001',
    sourceAgentId: 'agent1',
    targetAgentId: 'agent2',
    targetTool: 'salary_query',
    action: 'query_salary',
    decision: 'allow',
    reason: 'salary_query_allowed',
    contextId: 'ctx-demo-allow',
    taskId: 'task-demo-allow',
  },
  {
    auditId: 'audit-0002',
    sourceAgentId: 'agent1',
    targetAgentId: 'agent2',
    targetTool: 'salary_query',
    action: 'query_salary',
    decision: 'deny',
    reason: 'authorization_credential_data_scope_denied',
    contextId: 'ctx-demo-deny',
    taskId: 'task-demo-deny',
  },
];

export const mockAuthorizationKey: AuthorizationKeySummary = {
  keyId: 'authz-demo-key',
  algorithm: 'ES256',
  fingerprint: 'sha256:demo-authz-public-key',
  publicKeyPath: 'certs/development/authorization/authorization.pub.pem',
  createdAt: demoDate,
};

export const mockConsoleData: ConsoleData = {
  agents: mockAgents,
  topologyNodes: mockTopologyNodes,
  traces: mockTraces,
  auditEntries: mockAuditEntries,
  authorizationKey: mockAuthorizationKey,
};
