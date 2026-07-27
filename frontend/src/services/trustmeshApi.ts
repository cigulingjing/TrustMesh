import { mockAgents, mockAuthorizationKey, mockConsoleData, mockTopologyNodes, mockTraces } from '../data/mockData';
import type {
  AgentStatus,
  AuditEntry,
  AuthorizationKeySummary,
  Capability,
  ConsoleData,
  Trace,
  TraceStep,
  TrustMeshAgent,
} from '../types/trustmesh';
import { redactSensitiveFields } from './sensitiveData';

const API_BASE = import.meta.env.VITE_TRUSTMESH_API_BASE ?? '/trustmesh-api';

const agentCardPaths = [
  '/agents/agent1/.well-known/agent-card.json',
  '/agents/agent2/.well-known/agent-card.json',
  '/agents/identity-center/.well-known/agent-card.json',
  '/agents/authorization-center/.well-known/agent-card.json',
];

/**
 * 读取 JSON 接口，并在进入 normalize 前进行敏感字段过滤。
 */
async function fetchJson<T>(path: string): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    headers: { Accept: 'application/json' },
  });
  if (!response.ok) {
    throw new Error(`GET ${path} failed: ${response.status}`);
  }
  return redactSensitiveFields(await response.json()) as T;
}

/**
 * 将任意值转换为字符串，避免后端字段缺失造成 UI 崩溃。
 */
function stringValue(value: unknown, fallback = ''): string {
  if (value === null || value === undefined) {
    return fallback;
  }
  return String(value);
}

/**
 * 将 Go Gateway registry 中的状态归一化为前端状态。
 */
function normalizeStatus(value: unknown, platform = false): AgentStatus {
  if (platform) {
    return 'PLATFORM';
  }
  const text = stringValue(value, 'ONLINE').toUpperCase();
  if (text === 'ACTIVE') {
    return 'ACTIVE';
  }
  if (text === 'ONLINE') {
    return 'ONLINE';
  }
  return 'UNKNOWN';
}

/**
 * 从 Agent Card 的 skills 字段生成前端 capability 列表。
 */
function normalizeCapabilities(card: Record<string, unknown> | undefined, fallback: Capability[]): Capability[] {
  const skills = Array.isArray(card?.skills) ? card.skills : [];
  if (skills.length === 0) {
    return fallback;
  }
  return skills.map((skill, index) => {
    const data = skill as Record<string, unknown>;
    return {
      id: stringValue(data.id, `capability-${index}`),
      name: stringValue(data.name, stringValue(data.id, 'Capability')),
      description: stringValue(data.description, 'A2A exposed capability'),
      tags: Array.isArray(data.tags) ? data.tags.map((tag) => stringValue(tag)) : [],
    };
  });
}

/**
 * 基于 AgentID 生成非敏感证书摘要兜底数据。
 */
function fallbackCertificate(agentId: string, domain: string) {
  const base = mockAgents.find((agent) => agent.id === agentId)?.certificate;
  if (base) {
    return base;
  }
  return {
    subject: `CN=${agentId}`,
    issuer: 'TrustMesh Demo Root CA',
    organization: domain,
    capabilityScope: 'platform.service',
    validFrom: '2026-07-01',
    validTo: '2027-07-01',
    status: 'VALID',
    fingerprint: `sha256:${agentId.slice(0, 12).padEnd(12, '0')}`,
  };
}

/**
 * 将 registry 中的单个 Agent 项转换为稳定的前端 Agent view model。
 */
function normalizeRegistryAgent(raw: Record<string, unknown>): TrustMeshAgent {
  const identity = (raw.identity ?? {}) as Record<string, unknown>;
  const card = (raw.card ?? {}) as Record<string, unknown>;
  const id = stringValue(raw.agent_id, stringValue(identity.agent_id, 'unknown-agent'));
  const platform = id.includes('center');
  const fallback = mockAgents.find((agent) => agent.id === id);
  const domain = stringValue(identity.department, fallback?.domain ?? 'Unknown Domain');

  return {
    id,
    name: stringValue(card.name, fallback?.name ?? id),
    domain,
    status: normalizeStatus(identity.status, platform),
    createdAt: fallback?.createdAt ?? '2026-07-26',
    capabilities: normalizeCapabilities(card, fallback?.capabilities ?? []),
    certificate: fallbackCertificate(id, domain),
    gatewayUrl: stringValue(raw.gateway_a2a_url, fallback?.gatewayUrl ?? ''),
    remoteUrl: stringValue(raw.remote_a2a_url, fallback?.remoteUrl),
    responsibilities: fallback?.responsibilities ?? ['TrustMesh platform service'],
  };
}

/**
 * 读取并归一化 Go Gateway registry。
 */
async function loadAgents(): Promise<TrustMeshAgent[]> {
  const registry = await fetchJson<{ agents?: Record<string, unknown>[] }>('/registry/agents');
  if (!Array.isArray(registry.agents) || registry.agents.length === 0) {
    throw new Error('registry response missing agents');
  }
  return registry.agents.map(normalizeRegistryAgent);
}

/**
 * 读取 Agent Card，用于预热后端连接和补充能力信息。
 */
async function loadAgentCards(): Promise<Record<string, unknown>[]> {
  const results = await Promise.allSettled(agentCardPaths.map((path) => fetchJson<Record<string, unknown>>(path)));
  return results.flatMap((result) => (result.status === 'fulfilled' ? [result.value] : []));
}

/**
 * 将后端审计日志转换为前端 AuditEntry。
 */
function normalizeAuditEntry(raw: Record<string, unknown>): AuditEntry {
  return {
    auditId: stringValue(raw.audit_id, 'audit-unknown'),
    sourceAgentId: stringValue(raw.source_agent_id),
    targetAgentId: stringValue(raw.target_agent_id),
    targetTool: stringValue(raw.target_tool),
    action: stringValue(raw.action),
    decision: stringValue(raw.decision),
    reason: stringValue(raw.reason),
    contextId: stringValue(raw.context_id),
    taskId: stringValue(raw.task_id),
  };
}

/**
 * 读取并归一化审计日志。
 */
async function loadAuditEntries(): Promise<AuditEntry[]> {
  const response = await fetchJson<{ audit_logs?: Record<string, unknown>[] }>('/audit/logs');
  return Array.isArray(response.audit_logs) ? response.audit_logs.map(normalizeAuditEntry) : [];
}

/**
 * 读取授权中心公钥摘要，不暴露 PEM 正文。
 */
async function loadAuthorizationKey(): Promise<AuthorizationKeySummary | undefined> {
  const response = await fetchJson<{ key?: Record<string, unknown> }>('/authorization/public-key');
  if (!response.key) {
    return undefined;
  }
  return {
    keyId: stringValue(response.key.key_id),
    algorithm: stringValue(response.key.algorithm),
    fingerprint: stringValue(response.key.fingerprint_sha256),
    publicKeyPath: stringValue(response.key.public_key_path),
    createdAt: stringValue(response.key.created_at),
  };
}

/**
 * 将后端审计日志映射为可展示的 Trace；无审计时返回 Mock trace。
 */
function tracesFromAudits(audits: AuditEntry[]): Trace[] {
  if (audits.length === 0) {
    return mockTraces;
  }
  const auditSteps: TraceStep[] = audits.slice(-6).map((audit, index) => ({
    id: audit.auditId || `audit-${index}`,
    title: index === 0 ? 'Gateway Audit' : 'Audit Event',
    actor: 'A2A Gateway',
    description: `${audit.sourceAgentId} -> ${audit.targetAgentId} / ${audit.targetTool || audit.action}`,
    status: audit.decision === 'allow' ? 'success' : 'failed',
    decision: audit.decision,
    reason: audit.reason,
    durationMs: 3 + index,
    evidence: audit.contextId || audit.taskId || audit.auditId,
  }));
  const last = audits[audits.length - 1];
  return [
    {
      ...mockTraces[0],
      id: 'backend-audit-trace',
      name: 'Gateway 审计日志映射链路',
      decision: last.decision,
      reason: last.reason,
      status: last.decision === 'allow' ? 'success' : 'failed',
      resultSummary: `已从 Gateway 审计日志读取 ${audits.length} 条记录。`,
      steps: auditSteps,
    },
    ...mockTraces,
  ];
}

/**
 * 加载控制台数据；任一关键接口失败时由调用方使用 Mock fallback。
 */
export async function loadConsoleData(): Promise<ConsoleData> {
  const [agents, audits, authorizationKey] = await Promise.all([
    loadAgents(),
    loadAuditEntries().catch(() => []),
    loadAuthorizationKey().catch(() => mockAuthorizationKey),
  ]);
  await loadAgentCards().catch(() => []);

  return {
    agents,
    topologyNodes: mockTopologyNodes,
    traces: tracesFromAudits(audits),
    auditEntries: audits,
    authorizationKey,
  };
}

export { mockConsoleData };
