import { Alert, Spin } from 'antd';
import type { DataSourceKind } from '../types/trustmesh';

interface DataStateBannerProps {
  loading: boolean;
  source: DataSourceKind;
  error?: string;
}

/**
 * 展示数据来源和 Mock fallback 状态，便于现场演示时判断后端是否在线。
 */
export function DataStateBanner({ loading, source, error }: DataStateBannerProps) {
  if (loading) {
    return (
      <Alert
        className="data-banner"
        type="info"
        showIcon
        icon={<Spin size="small" />}
        message="正在读取 TrustMesh Gateway 数据"
      />
    );
  }

  if (source === 'mock') {
    return (
      <Alert
        className="data-banner"
        type="warning"
        showIcon
        message="当前展示 Mock fallback 数据"
        description={error ? `Gateway 未返回完整数据：${error}` : undefined}
      />
    );
  }

  return <Alert className="data-banner" type="success" showIcon message="已连接 TrustMesh Gateway" />;
}
