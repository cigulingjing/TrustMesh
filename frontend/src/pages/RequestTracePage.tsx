import { Timeline, Tag } from 'antd';
import { CheckCircle2, CircleDot, XCircle } from 'lucide-react';
import { useMemo, useState } from 'react';
import { DecisionIndicator } from '../components/DecisionIndicator';
import { StatusBadge } from '../components/StatusBadge';
import type { Trace, TraceStep } from '../types/trustmesh';

interface RequestTracePageProps {
  traces: Trace[];
}

/**
 * 返回 Trace step 对应的状态图标。
 */
function traceStepIcon(step: TraceStep) {
  if (step.status === 'success') {
    return <CheckCircle2 size={16} color="#15803d" />;
  }
  if (step.status === 'failed') {
    return <XCircle size={16} color="#b91c1c" />;
  }
  return <CircleDot size={16} color="#b7791f" />;
}

/**
 * 识别被拒绝请求发生在哪一个权限控制阶段。
 */
function deniedStage(trace: Trace): string {
  const failed = trace.steps.find((step) => step.status === 'failed');
  if (!failed) {
    return 'No denial stage';
  }
  if (failed.id.includes('authorization') || failed.reason.includes('credential')) {
    return 'Authorization credential / data-scope rule';
  }
  if (failed.id.includes('verify')) {
    return 'Credential verification';
  }
  if (failed.id.includes('tool')) {
    return 'Target tool data-level rule';
  }
  return failed.title;
}

/**
 * 展示工资查询协作请求的身份、授权、工具执行和审计链路。
 */
export function RequestTracePage({ traces }: RequestTracePageProps) {
  const [selectedTraceId, setSelectedTraceId] = useState(traces[0]?.id ?? '');
  const selectedTrace = useMemo(
    () => traces.find((trace) => trace.id === selectedTraceId) ?? traces[0],
    [traces, selectedTraceId],
  );

  if (!selectedTrace) {
    return <section className="panel">No trace data available.</section>;
  }

  const timelineItems = selectedTrace.steps.map((step) => ({
    dot: traceStepIcon(step),
    color: step.status === 'success' ? 'green' : step.status === 'failed' ? 'red' : 'gold',
    children: (
      <div className="trace-step-description">
        <div className="trace-step-title">
          <strong>{step.title}</strong>
          <StatusBadge status={step.status} />
          <Tag color={step.decision === 'deny' ? 'red' : 'blue'}>{step.decision}</Tag>
          <span className="mono-text">{step.durationMs}ms</span>
        </div>
        <span>{step.actor}</span>
        <span>{step.description}</span>
        <span className="mono-text">{step.reason}</span>
      </div>
    ),
  }));

  return (
    <div className="trace-layout">
      <section className="panel">
        <div className="panel-header">
          <div>
            <h2 className="panel-title">Trace Selector</h2>
            <p className="panel-subtitle">允许路径和拒绝路径展示同一工资查询工具在不同数据范围下的结果。</p>
          </div>
        </div>
        <div className="trace-card-list">
          {traces.map((trace) => (
            <button
              key={trace.id}
              className={trace.id === selectedTrace.id ? 'trace-card trace-card-active' : 'trace-card'}
              type="button"
              onClick={() => setSelectedTraceId(trace.id)}
            >
              <div className="trace-step-title">
                <strong>{trace.name}</strong>
                <StatusBadge status={trace.status} />
              </div>
              <span>
                {trace.source} → {trace.target} / {trace.action}
              </span>
              <span className="mono-text">
                {trace.sourceEmployeeId} → {trace.targetEmployeeId}
              </span>
            </button>
          ))}
        </div>
      </section>

      <div className="section-grid">
        <section className="panel">
          <DecisionIndicator
            decision={selectedTrace.decision}
            latencyMs={selectedTrace.latencyMs}
            reason={selectedTrace.reason}
            resultSummary={selectedTrace.resultSummary}
          />
        </section>

        <section className="panel">
          <div className="trace-meta-grid">
            <div className="trace-meta-item">
              <span>Source Agent</span>
              <strong>{selectedTrace.source}</strong>
            </div>
            <div className="trace-meta-item">
              <span>Target Agent</span>
              <strong>{selectedTrace.target}</strong>
            </div>
            <div className="trace-meta-item">
              <span>Employee Scope</span>
              <strong>
                {selectedTrace.sourceEmployeeId} → {selectedTrace.targetEmployeeId}
              </strong>
            </div>
            <div className="trace-meta-item">
              <span>Denied Stage</span>
              <strong>{selectedTrace.status === 'failed' ? deniedStage(selectedTrace) : 'Not denied'}</strong>
            </div>
          </div>
        </section>

        <section className="panel">
          <div className="panel-header">
            <div>
              <h2 className="panel-title">Request Timeline</h2>
              <p className="panel-subtitle">
                Credential summary: <span className="mono-text">{selectedTrace.credentialSummary}</span>
              </p>
            </div>
          </div>
          <Timeline items={timelineItems} />
        </section>
      </div>
    </div>
  );
}
