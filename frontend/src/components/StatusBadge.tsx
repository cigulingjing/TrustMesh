import { Badge, Tag } from 'antd';
import type { AgentStatus, TraceStatus, TraceStepStatus } from '../types/trustmesh';

interface StatusBadgeProps {
  status: AgentStatus | TraceStatus | TraceStepStatus | string;
}

const statusColorMap: Record<string, string> = {
  ONLINE: 'green',
  ACTIVE: 'blue',
  PLATFORM: 'cyan',
  UNKNOWN: 'default',
  success: 'green',
  failed: 'red',
  pending: 'gold',
};

const statusTextMap: Record<string, string> = {
  ONLINE: 'Online',
  ACTIVE: 'Active',
  PLATFORM: 'Platform',
  UNKNOWN: 'Unknown',
  success: 'Success',
  failed: 'Failed',
  pending: 'Pending',
};

/**
 * 以统一颜色展示 Agent 状态和 Trace 状态。
 */
export function StatusBadge({ status }: StatusBadgeProps) {
  const key = String(status);
  return (
    <Tag className="status-tag" color={statusColorMap[key] ?? 'default'}>
      <Badge color={statusColorMap[key] ?? 'default'} text={statusTextMap[key] ?? key} />
    </Tag>
  );
}
