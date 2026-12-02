import { useCallback, useEffect, useState } from 'react';

import { listAnalyses } from '@/api/analyses';
import type { AnalysisSummary } from '@/types/api';

export type AnalysesListState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; items: AnalysisSummary[] };

export function useAnalyses(): AnalysesListState & { reload: () => void } {
  const [state, setState] = useState<AnalysesListState>({ status: 'loading' });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;

    listAnalyses(10)
      .then((response) => {
        if (!cancelled) setState({ status: 'ready', items: response.items });
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        const message = error instanceof Error ? error.message : 'Unexpected error';
        setState({ status: 'error', message });
      });

    return () => {
      cancelled = true;
    };
  }, [attempt]);

  const reload = useCallback(() => setAttempt((value) => value + 1), []);

  return { ...state, reload };
}
