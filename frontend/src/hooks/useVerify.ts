import { useCallback, useEffect, useRef, useState } from 'react';

export type VerifyState = 'idle' | 'checking' | 'ok';

/** Fake "checking fingerprint" flow used by the demo cards. */
export function useVerify(ms = 1100) {
  const [state, setState] = useState<VerifyState>('idle');
  const timer = useRef<number | undefined>(undefined);

  useEffect(() => () => window.clearTimeout(timer.current), []);

  const run = useCallback(() => {
    window.clearTimeout(timer.current);
    setState('checking');
    timer.current = window.setTimeout(() => setState('ok'), ms);
  }, [ms]);

  const reset = useCallback(() => {
    window.clearTimeout(timer.current);
    setState('idle');
  }, []);

  return { state, run, reset };
}
