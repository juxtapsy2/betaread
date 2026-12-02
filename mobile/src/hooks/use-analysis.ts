import { useCallback, useEffect, useRef, useState } from 'react';

import {
  addHold as addHoldRequest,
  confirmBeta as confirmBetaRequest,
  deleteHold as deleteHoldRequest,
  generateBeta as generateBetaRequest,
  getAnalysis,
  updateHoldGroup as updateHoldGroupRequest,
} from '@/api/analyses';
import { ApiError } from '@/api/client';
import type { AnalysisDetail } from '@/types/api';

const POLL_INTERVAL_MS = 1500;

export type AnalysisState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'ready'; detail: AnalysisDetail };

export interface AnalysisActions {
  reload: () => void;
  generateBeta: (colorGroupId: string) => Promise<void>;
  confirmBeta: (confirmed: boolean) => Promise<void>;
  deleteHold: (holdId: string) => Promise<void>;
  moveHold: (holdId: string, colorGroupId: string) => Promise<void>;
  addHold: (input: {
    x: number;
    y: number;
    w: number;
    h: number;
    colorGroupId: string;
  }) => Promise<void>;
}

export type AnalysisResult = AnalysisState & AnalysisActions & { actionError: string | null };

function isActiveStatus(status: string | undefined): boolean {
  return status === 'pending' || status === 'processing';
}

export function useAnalysis(analysisId: string): AnalysisResult {
  const [state, setState] = useState<{ forId: string; value: AnalysisState }>({
    forId: '',
    value: { status: 'loading' },
  });
  const [actionError, setActionError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    let cancelled = false;
    let previousStatus: string | undefined;

    const tick = async () => {
      try {
        const detail = await getAnalysis(analysisId);
        if (cancelled) return;
        previousStatus = detail.status;
        setState({ forId: analysisId, value: { status: 'ready', detail } });
        if (isActiveStatus(detail.status)) {
          timerRef.current = setTimeout(tick, POLL_INTERVAL_MS);
        }
      } catch (error) {
        if (cancelled) return;
        if (error instanceof ApiError && error.status === 404) {
          setState({ forId: analysisId, value: { status: 'error', message: 'Analysis not found.' } });
          return;
        }
        if (isActiveStatus(previousStatus)) {
          // Transient failure while the job is still running: keep polling.
          timerRef.current = setTimeout(tick, POLL_INTERVAL_MS);
          return;
        }
        const message = error instanceof Error ? error.message : 'Unexpected error';
        setState({ forId: analysisId, value: { status: 'error', message } });
      }
    };

    void tick();

    return () => {
      cancelled = true;
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, [analysisId, attempt]);

  const refresh = useCallback(async () => {
    try {
      const detail = await getAnalysis(analysisId);
      setState({ forId: analysisId, value: { status: 'ready', detail } });
      setActionError(null);
    } catch (error) {
      setActionError(error instanceof Error ? error.message : 'Unexpected error');
    }
  }, [analysisId]);

  const runAction = useCallback(
    async (action: () => Promise<unknown>) => {
      setActionError(null);
      try {
        await action();
        await refresh();
      } catch (error) {
        setActionError(error instanceof Error ? error.message : 'Unexpected error');
      }
    },
    [refresh],
  );

  const generateBeta = useCallback(
    (colorGroupId: string) => runAction(() => generateBetaRequest(analysisId, colorGroupId)),
    [analysisId, runAction],
  );

  const confirmBeta = useCallback(
    (confirmed: boolean) => runAction(() => confirmBetaRequest(analysisId, confirmed)),
    [analysisId, runAction],
  );

  const removeHold = useCallback(
    (holdId: string) => runAction(() => deleteHoldRequest(analysisId, holdId)),
    [analysisId, runAction],
  );

  const moveHold = useCallback(
    (holdId: string, colorGroupId: string) =>
      runAction(() => updateHoldGroupRequest(analysisId, holdId, colorGroupId)),
    [analysisId, runAction],
  );

  const createHold = useCallback(
    (input: { x: number; y: number; w: number; h: number; colorGroupId: string }) =>
      runAction(() =>
        addHoldRequest(analysisId, {
          x: input.x,
          y: input.y,
          w: input.w,
          h: input.h,
          color_group_id: input.colorGroupId,
        }),
      ),
    [analysisId, runAction],
  );

  const reload = useCallback(() => setAttempt((value) => value + 1), []);

  // State from a previous analysis id is stale: show loading until the
  // fetch for the current id lands.
  const effectiveState: AnalysisState =
    state.forId === analysisId ? state.value : { status: 'loading' };

  return {
    ...effectiveState,
    actionError,
    reload,
    generateBeta,
    confirmBeta,
    deleteHold: removeHold,
    moveHold,
    addHold: createHold,
  };
}
