import { Tag } from 'antd';

interface DomainTagProps {
  domain: string;
}

/**
 * 展示 Agent 所属业务域，保留长部门名称的换行能力。
 */
export function DomainTag({ domain }: DomainTagProps) {
  return (
    <Tag className="domain-tag" color="geekblue">
      {domain}
    </Tag>
  );
}
