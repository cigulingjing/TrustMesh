import { Descriptions, Table, Tag } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { useMemo, useState } from 'react';
import { CapabilityTags } from '../components/CapabilityTags';
import { CertificatePanel } from '../components/CertificatePanel';
import { DomainTag } from '../components/DomainTag';
import { StatusBadge } from '../components/StatusBadge';
import type { AuthorizationKeySummary, TrustMeshAgent } from '../types/trustmesh';

interface AgentManagementPageProps {
  agents: TrustMeshAgent[];
  authorizationKey?: AuthorizationKeySummary;
}

/**
 * 展示 Agent 注册、身份、部门、能力和证书摘要。
 */
export function AgentManagementPage({ agents, authorizationKey }: AgentManagementPageProps) {
  const [selectedAgentId, setSelectedAgentId] = useState(agents[0]?.id ?? '');
  const selectedAgent = useMemo(
    () => agents.find((agent) => agent.id === selectedAgentId) ?? agents[0],
    [agents, selectedAgentId],
  );

  const columns: ColumnsType<TrustMeshAgent> = [
    {
      title: 'Agent',
      dataIndex: 'name',
      key: 'name',
      render: (_, agent) => (
        <div>
          <strong>{agent.name}</strong>
          <div className="mono-text">{agent.id}</div>
        </div>
      ),
    },
    {
      title: 'Domain',
      dataIndex: 'domain',
      key: 'domain',
      render: (domain: string) => <DomainTag domain={domain} />,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 132,
      render: (status: string) => <StatusBadge status={status} />,
    },
    {
      title: 'Created',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 128,
    },
    {
      title: 'Capabilities',
      dataIndex: 'capabilities',
      key: 'capabilities',
      render: (_, agent) => <CapabilityTags capabilities={agent.capabilities} />,
    },
  ];

  if (!selectedAgent) {
    return <section className="panel">No Agent data available.</section>;
  }

  return (
    <div className="section-grid">
      <section className="panel">
        <div className="panel-header">
          <div>
            <h2 className="panel-title">Agent Registry</h2>
            <p className="panel-subtitle">Gateway registry and platform service identities.</p>
          </div>
          <Tag color="cyan">{agents.length} entries</Tag>
        </div>
        <Table
          className="agent-table"
          columns={columns}
          dataSource={agents}
          pagination={false}
          rowKey="id"
          scroll={{ x: 840 }}
          size="middle"
          rowClassName={(agent) => (agent.id === selectedAgent.id ? 'ant-table-row-selected' : '')}
          onRow={(agent) => ({
            onClick: () => setSelectedAgentId(agent.id),
          })}
        />
      </section>

      <div className="two-column-grid">
        <section className="panel">
          <div className="panel-header">
            <div>
              <h2 className="panel-title">{selectedAgent.name}</h2>
              <p className="panel-subtitle">{selectedAgent.responsibilities.join(' / ')}</p>
            </div>
            <StatusBadge status={selectedAgent.status} />
          </div>
          <Descriptions className="summary-descriptions" column={1} bordered size="small">
            <Descriptions.Item label="AgentID">
              <span className="mono-text">{selectedAgent.id}</span>
            </Descriptions.Item>
            <Descriptions.Item label="Department">{selectedAgent.domain}</Descriptions.Item>
            <Descriptions.Item label="Gateway A2A">
              <span className="mono-text">{selectedAgent.gatewayUrl}</span>
            </Descriptions.Item>
            <Descriptions.Item label="Remote A2A">
              <span className="mono-text">{selectedAgent.remoteUrl ?? 'Platform-local service'}</span>
            </Descriptions.Item>
          </Descriptions>
        </section>

        <section className="panel">
          <div className="panel-header">
            <div>
              <h2 className="panel-title">Capabilities</h2>
              <p className="panel-subtitle">A2A callable skills advertised by the selected Agent.</p>
            </div>
          </div>
          <ul className="capability-list">
            {selectedAgent.capabilities.map((capability) => (
              <li className="capability-item" key={capability.id}>
                <strong>{capability.name}</strong>
                <p>{capability.description}</p>
                <CapabilityTags capabilities={[capability]} />
              </li>
            ))}
          </ul>
        </section>

        <section className="panel">
          <div className="panel-header">
            <div>
              <h2 className="panel-title">Certificate Summary</h2>
              <p className="panel-subtitle">Only subject, issuer, validity and fingerprint are shown.</p>
            </div>
          </div>
          <CertificatePanel certificate={selectedAgent.certificate} />
        </section>

        {selectedAgent.id === 'authorization-center' && authorizationKey ? (
          <section className="panel">
            <div className="panel-header">
              <div>
                <h2 className="panel-title">Authorization Public Key</h2>
                <p className="panel-subtitle">Public metadata used by called Agents for credential verification.</p>
              </div>
            </div>
            <Descriptions className="summary-descriptions" column={1} bordered size="small">
              <Descriptions.Item label="KeyID">
                <span className="mono-text">{authorizationKey.keyId}</span>
              </Descriptions.Item>
              <Descriptions.Item label="Algorithm">{authorizationKey.algorithm}</Descriptions.Item>
              <Descriptions.Item label="Fingerprint">
                <span className="mono-text">{authorizationKey.fingerprint}</span>
              </Descriptions.Item>
              <Descriptions.Item label="Path">
                <span className="mono-text">{authorizationKey.publicKeyPath}</span>
              </Descriptions.Item>
              <Descriptions.Item label="Created">{authorizationKey.createdAt}</Descriptions.Item>
            </Descriptions>
          </section>
        ) : null}
      </div>
    </div>
  );
}
