import { Button, ConfigProvider, Tooltip } from 'antd';
import { ClipboardList, Network, RefreshCw, ShieldCheck, Users } from 'lucide-react';
import type { ReactNode } from 'react';

export type ConsoleView = 'agents' | 'topology' | 'traces';

interface NavItem {
  key: ConsoleView;
  label: string;
  icon: ReactNode;
}

interface AppShellProps {
  activeView: ConsoleView;
  children: ReactNode;
  onRefresh: () => void;
  onViewChange: (view: ConsoleView) => void;
}

const navItems: NavItem[] = [
  { key: 'agents', label: 'Agent Management', icon: <Users size={18} /> },
  { key: 'topology', label: 'Agent Network Topology', icon: <Network size={18} /> },
  { key: 'traces', label: 'Request Trace Detail', icon: <ClipboardList size={18} /> },
];

/**
 * 提供控制台整体导航框架和统一主题配置。
 */
export function AppShell({ activeView, children, onRefresh, onViewChange }: AppShellProps) {
  const activeLabel = navItems.find((item) => item.key === activeView)?.label ?? 'TrustMesh Console';

  return (
    <ConfigProvider
      theme={{
        token: {
          borderRadius: 8,
          colorPrimary: '#147d75',
          colorInfo: '#2563eb',
          fontFamily: 'Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
        },
      }}
    >
      <div className="app-shell">
        <aside className="sidebar">
          <div className="brand-block">
            <div className="brand-mark">
              <ShieldCheck size={20} />
            </div>
            <div className="brand-copy">
              <strong>TrustMesh</strong>
              <span>Collaboration Console</span>
            </div>
          </div>
          <nav className="nav-list" aria-label="Console navigation">
            {navItems.map((item) => (
              <button
                key={item.key}
                className={activeView === item.key ? 'nav-item nav-item-active' : 'nav-item'}
                type="button"
                onClick={() => onViewChange(item.key)}
              >
                {item.icon}
                <span>{item.label}</span>
              </button>
            ))}
          </nav>
        </aside>
        <main className="main-area">
          <header className="topbar">
            <div className="topbar-title">
              <span className="eyebrow">Enterprise Data Isolation Demo</span>
              <h1>{activeLabel}</h1>
            </div>
            <Tooltip title="Reload Gateway data">
              <Button icon={<RefreshCw size={16} />} onClick={onRefresh}>
                Refresh
              </Button>
            </Tooltip>
          </header>
          <section className="content-area">{children}</section>
        </main>
      </div>
    </ConfigProvider>
  );
}
