import { Descriptions, Tag } from 'antd';
import type { CertificateSummary } from '../types/trustmesh';

interface CertificatePanelProps {
  certificate: CertificateSummary;
}

/**
 * 展示证书摘要字段，不渲染 PEM 正文或任何私钥材料。
 */
export function CertificatePanel({ certificate }: CertificatePanelProps) {
  return (
    <Descriptions className="summary-descriptions" column={1} bordered size="small">
      <Descriptions.Item label="Subject">
        <span className="mono-text">{certificate.subject}</span>
      </Descriptions.Item>
      <Descriptions.Item label="Issuer">{certificate.issuer}</Descriptions.Item>
      <Descriptions.Item label="Organization">{certificate.organization}</Descriptions.Item>
      <Descriptions.Item label="Validity">
        {certificate.validFrom} 至 {certificate.validTo}
      </Descriptions.Item>
      <Descriptions.Item label="Fingerprint">
        <span className="mono-text">{certificate.fingerprint}</span>
      </Descriptions.Item>
      <Descriptions.Item label="Scope">
        <Tag color="purple">{certificate.capabilityScope}</Tag>
      </Descriptions.Item>
      <Descriptions.Item label="Status">
        <Tag color={certificate.status === 'VALID' ? 'green' : 'red'}>{certificate.status}</Tag>
      </Descriptions.Item>
    </Descriptions>
  );
}
