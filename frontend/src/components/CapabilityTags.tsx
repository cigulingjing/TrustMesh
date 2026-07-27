import { Space, Tag } from 'antd';
import type { Capability } from '../types/trustmesh';

interface CapabilityTagsProps {
  capabilities: Capability[];
}

/**
 * 渲染 Agent 暴露的能力列表，并使用稳定标签避免布局跳动。
 */
export function CapabilityTags({ capabilities }: CapabilityTagsProps) {
  if (capabilities.length === 0) {
    return <span className="muted-text">No capability advertised</span>;
  }
  return (
    <Space className="capability-tags" size={[6, 6]} wrap>
      {capabilities.map((capability) => (
        <Tag key={capability.id} color="processing">
          {capability.name}
        </Tag>
      ))}
    </Space>
  );
}
