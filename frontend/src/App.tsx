import { useState } from 'react';
import { AppShell, type ConsoleView } from './components/AppShell';
import { DataStateBanner } from './components/DataStateBanner';
import { useTrustMeshData } from './hooks/useTrustMeshData';
import { AgentManagementPage } from './pages/AgentManagementPage';
import { NetworkTopologyPage } from './pages/NetworkTopologyPage';
import { RequestTracePage } from './pages/RequestTracePage';

/**
 * 从 URL 查询参数中读取初始视图，便于演示和截图直达页面。
 */
function initialView(): ConsoleView {
  const view = new URLSearchParams(window.location.search).get('view');
  if (view === 'topology' || view === 'traces' || view === 'agents') {
    return view;
  }
  return 'agents';
}

/**
 * 根据当前导航状态渲染控制台主视图。
 */
function renderView(view: ConsoleView, data: ReturnType<typeof useTrustMeshData>) {
  if (view === 'agents') {
    return <AgentManagementPage agents={data.agents} authorizationKey={data.authorizationKey} />;
  }
  if (view === 'topology') {
    return <NetworkTopologyPage nodes={data.topologyNodes} />;
  }
  return <RequestTracePage traces={data.traces} />;
}

/**
 * 组合 TrustMesh 前端控制台的数据加载、导航和页面渲染。
 */
export default function App() {
  const [activeView, setActiveView] = useState<ConsoleView>(initialView);
  const [reloadKey, setReloadKey] = useState(0);
  const data = useTrustMeshData(reloadKey);

  return (
    <AppShell activeView={activeView} onRefresh={() => setReloadKey((value) => value + 1)} onViewChange={setActiveView}>
      <DataStateBanner loading={data.loading} source={data.source} error={data.error} />
      {renderView(activeView, data)}
    </AppShell>
  );
}
