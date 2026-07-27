export type DataSourceKind = 'backend' | 'mock';

export type AgentStatus = 'ONLINE' | 'ACTIVE' | 'PLATFORM' | 'UNKNOWN';

export type NodeType = 'agent' | 'gateway' | 'identity' | 'authorization';

export type TraceStatus = 'success' | 'failed' | 'pending';

export type TraceStepStatus = 'success' | 'failed' | 'pending';

export interface Capability {
  id: string;
  name: string;
  description: string;
  tags: string[];
}

export interface CertificateSummary {
  subject: string;
  issuer: string;
  organization: string;
  capabilityScope: string;
  validFrom: string;
  validTo: string;
  status: string;
  fingerprint: string;
}

export interface TrustMeshAgent {
  id: string;
  name: string;
  domain: string;
  status: AgentStatus;
  createdAt: string;
  capabilities: Capability[];
  certificate: CertificateSummary;
  gatewayUrl: string;
  remoteUrl?: string;
  responsibilities: string[];
}

export interface TopologyNodeModel {
  id: string;
  label: string;
  type: NodeType;
  domain: string;
  status: AgentStatus;
  endpoint: string;
  responsibilities: string[];
}

export interface TraceStep {
  id: string;
  title: string;
  actor: string;
  description: string;
  status: TraceStepStatus;
  decision: string;
  reason: string;
  durationMs: number;
  evidence: string;
}

export interface Trace {
  id: string;
  name: string;
  source: string;
  target: string;
  action: string;
  sourceEmployeeId: string;
  targetEmployeeId: string;
  status: TraceStatus;
  decision: string;
  reason: string;
  latencyMs: number;
  resultSummary: string;
  credentialSummary: string;
  steps: TraceStep[];
}

export interface AuditEntry {
  auditId: string;
  sourceAgentId: string;
  targetAgentId: string;
  targetTool: string;
  action: string;
  decision: string;
  reason: string;
  contextId: string;
  taskId: string;
}

export interface AuthorizationKeySummary {
  keyId: string;
  algorithm: string;
  fingerprint: string;
  publicKeyPath: string;
  createdAt: string;
}

export interface ConsoleData {
  agents: TrustMeshAgent[];
  topologyNodes: TopologyNodeModel[];
  traces: Trace[];
  auditEntries: AuditEntry[];
  authorizationKey?: AuthorizationKeySummary;
}

export interface ConsoleLoadState extends ConsoleData {
  source: DataSourceKind;
  loading: boolean;
  error?: string;
}
