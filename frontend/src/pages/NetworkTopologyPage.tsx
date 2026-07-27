import { Background, Controls, MarkerType, ReactFlow, type Edge } from '@xyflow/react';
import { Button, Switch, Tag } from 'antd';
import { Play, Square } from 'lucide-react';
import { useCallback, useMemo, useState } from 'react';
import { StatusBadge } from '../components/StatusBadge';
import { TrustMeshNode, type TrustMeshFlowNode } from '../components/TrustMeshNode';
import type { TopologyNodeModel } from '../types/trustmesh';

interface NetworkTopologyPageProps {
  nodes: TopologyNodeModel[];
}

const highlightedEdges = new Set(['research-gateway', 'gateway-identity', 'gateway-authorization', 'authorization-gateway', 'gateway-finance']);

const nodePositions: Record<string, { x: number; y: number }> = {
  research: { x: 40, y: 190 },
  gateway: { x: 330, y: 190 },
  identity: { x: 330, y: 30 },
  authorization: { x: 600, y: 30 },
  finance: { x: 700, y: 190 },
};

const flowEdges: Edge[] = [
  { id: 'research-gateway', source: 'research', target: 'gateway', label: 'A2A Request' },
  { id: 'gateway-identity', source: 'gateway', target: 'identity', label: 'Verify Certificate' },
  { id: 'gateway-authorization', source: 'gateway', target: 'authorization', label: 'Permission Check' },
  { id: 'authorization-gateway', source: 'authorization', target: 'gateway', label: 'Issue Credential' },
  { id: 'gateway-finance', source: 'gateway', target: 'finance', label: 'Tool Call' },
].map((edge) => ({
  ...edge,
  type: 'smoothstep',
  markerEnd: { type: MarkerType.ArrowClosed },
  style: { strokeWidth: 2 },
  labelStyle: { fill: '#334155', fontWeight: 600 },
  labelBgPadding: [6, 4],
  labelBgBorderRadius: 4,
}));

const nodeTypes = { trustmesh: TrustMeshNode };

/**
 * 将拓扑数据转换为 React Flow 节点并注入高亮状态。
 */
function buildFlowNodes(nodes: TopologyNodeModel[], highlight: boolean): TrustMeshFlowNode[] {
  return nodes.map((node) => ({
    id: node.id,
    type: 'trustmesh',
    position: nodePositions[node.id] ?? { x: 0, y: 0 },
    data: { ...node, highlighted: highlight && ['research', 'gateway', 'identity', 'authorization', 'finance'].includes(node.id) },
  }));
}

/**
 * 渲染 Agent 协作网络拓扑和选中节点的责任摘要。
 */
export function NetworkTopologyPage({ nodes }: NetworkTopologyPageProps) {
  const [selectedNodeId, setSelectedNodeId] = useState(nodes[0]?.id ?? 'research');
  const [highlightFlow, setHighlightFlow] = useState(true);
  const selectedNode = nodes.find((node) => node.id === selectedNodeId) ?? nodes[0];
  const flowNodes = useMemo(() => buildFlowNodes(nodes, highlightFlow), [nodes, highlightFlow]);
  const edges = useMemo(
    () =>
      flowEdges.map((edge) => ({
        ...edge,
        animated: highlightFlow && highlightedEdges.has(edge.id),
        style: {
          ...edge.style,
          stroke: highlightFlow && highlightedEdges.has(edge.id) ? '#147d75' : '#94a3b8',
        },
      })),
    [highlightFlow],
  );

  const handleNodeClick = useCallback((_: React.MouseEvent, node: TrustMeshFlowNode) => {
    setSelectedNodeId(node.id);
  }, []);

  return (
    <div className="topology-layout">
      <section className="panel">
        <div className="topology-toolbar">
          <div>
            <h2 className="panel-title">Collaboration Network</h2>
            <p className="panel-subtitle">Research Agent 通过网关、身份中心和授权中心访问 Finance Agent 工具。</p>
          </div>
          <div className="trace-step-title">
            <Button
              icon={highlightFlow ? <Square size={15} /> : <Play size={15} />}
              onClick={() => setHighlightFlow((value) => !value)}
            >
              {highlightFlow ? 'Stop Highlight' : 'Highlight Flow'}
            </Button>
            <Switch checked={highlightFlow} onChange={setHighlightFlow} />
          </div>
        </div>
        <div className="topology-canvas">
          <ReactFlow
            fitView
            fitViewOptions={{ padding: 0.22 }}
            minZoom={0.25}
            nodesDraggable={false}
            nodes={flowNodes}
            edges={edges}
            nodeTypes={nodeTypes}
            onNodeClick={handleNodeClick}
          >
            <Background color="#d7dee8" gap={20} />
            <Controls showInteractive={false} />
          </ReactFlow>
        </div>
      </section>

      <section className="panel">
        <div className="panel-header">
          <div>
            <h2 className="panel-title">{selectedNode?.label}</h2>
            <p className="panel-subtitle">{selectedNode?.endpoint}</p>
          </div>
          {selectedNode ? <StatusBadge status={selectedNode.status} /> : null}
        </div>
        {selectedNode ? (
          <ul className="detail-list topology-detail-list">
            <li>
              <span className="detail-label">Node Type</span>
              <Tag color="processing">{selectedNode.type}</Tag>
            </li>
            <li>
              <span className="detail-label">Domain</span>
              <strong>{selectedNode.domain}</strong>
            </li>
            <li>
              <span className="detail-label">Endpoint</span>
              <span className="mono-text">{selectedNode.endpoint}</span>
            </li>
            <li>
              <span className="detail-label">Responsibilities</span>
              <span>{selectedNode.responsibilities.join(' / ')}</span>
            </li>
          </ul>
        ) : null}
      </section>
    </div>
  );
}
