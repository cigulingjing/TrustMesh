import { useEffect, useState } from 'react';
import { mockConsoleData } from '../data/mockData';
import { loadConsoleData } from '../services/trustmeshApi';
import type { ConsoleLoadState } from '../types/trustmesh';

const initialState: ConsoleLoadState = {
  ...mockConsoleData,
  source: 'mock',
  loading: true,
};

/**
 * 加载 TrustMesh Console 数据，后端不可用时自动降级到 Mock 数据。
 */
export function useTrustMeshData(reloadKey = 0): ConsoleLoadState {
  const [state, setState] = useState<ConsoleLoadState>(initialState);

  useEffect(() => {
    let active = true;

    /**
     * 执行一次控制台数据加载，并处理 Mock fallback。
     */
    async function loadData() {
      setState((current) => ({ ...current, loading: true }));
      try {
        const data = await loadConsoleData();
        if (!active) {
          return;
        }
        setState({ ...data, source: 'backend', loading: false });
      } catch (error) {
        if (!active) {
          return;
        }
        const message = error instanceof Error ? error.message : 'Gateway unavailable';
        setState({ ...mockConsoleData, source: 'mock', loading: false, error: message });
      }
    }

    void loadData();
    return () => {
      active = false;
    };
  }, [reloadKey]);

  return state;
}
