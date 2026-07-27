import { Alert, Statistic } from 'antd';
import { ShieldCheck, ShieldX } from 'lucide-react';

interface DecisionIndicatorProps {
  decision: string;
  reason: string;
  latencyMs: number;
  resultSummary: string;
}

/**
 * 汇总一次协作请求的最终授权决策和业务结果。
 */
export function DecisionIndicator({ decision, reason, latencyMs, resultSummary }: DecisionIndicatorProps) {
  const allowed = decision.toLowerCase() === 'allow';
  return (
    <div className="decision-indicator">
      <Alert
        type={allowed ? 'success' : 'error'}
        showIcon
        icon={allowed ? <ShieldCheck size={18} /> : <ShieldX size={18} />}
        message={allowed ? '授权通过' : '授权拒绝'}
        description={
          <div className="decision-detail">
            <span className="mono-text">{reason}</span>
            <span>{resultSummary}</span>
          </div>
        }
      />
      <Statistic className="latency-stat" title="Latency" value={latencyMs} suffix="ms" />
    </div>
  );
}
