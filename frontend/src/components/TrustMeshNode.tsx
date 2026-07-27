import { Handle, Position, type Node, type NodeProps } from '@xyflow/react';
import { Badge } from 'antd';
import { Building2, KeyRound, Network, ShieldCheck } from 'lucide-react';
import type { ReactNode } from 'react';
import type { NodeType, TopologyNodeModel } from '../types/trustmesh';

export type TrustMeshNodeData = TopologyNodeModel & {
  highlighted?: boolean;
  [key: string]: unknown;
};

export type TrustMeshFlowNode = Node<TrustMeshNodeData>;

const nodeIconMap: Record<NodeType, ReactNode> = {
  agent: <Building2 size={16} />,
  gateway: <Network size={16} />,
  identity: <ShieldCheck size={16} />,
  authorization: <KeyRound size={16} />,
};

/**
 * 渲染 React Flow 中的 TrustMesh 业务节点。
 */
export function TrustMeshNode({ data, selected }: NodeProps<TrustMeshFlowNode>) {
  const classes = [
    'trustmesh-node',
    `trustmesh-node-${data.type}`,
    data.highlighted ? 'trustmesh-node-highlighted' : '',
    selected ? 'trustmesh-node-highlighted' : '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div className={classes}>
      <Handle type="target" position={Position.Left} />
      <div className="trace-step-title">
        {nodeIconMap[data.type]}
        <strong>{data.label}</strong>
      </div>
      <span>{data.domain}</span>
      <Badge color={data.status === 'PLATFORM' ? 'cyan' : 'green'} text={data.status} />
      <Handle type="source" position={Position.Right} />
    </div>
  );
}
