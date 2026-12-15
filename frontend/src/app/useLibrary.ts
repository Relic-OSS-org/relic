import { useEffect, useState } from 'react';
import { get, isNoServer, type Me, type ShootSummary, type Stats } from './api';

/**
 * What the library dashboard shows.
 * - demo: no Relic server answered (the public site) or nobody is signed in,
 *   so the screen keeps the design's example data.
 * - live: real numbers from this computer's library.
 */
export type Library =
  | { mode: 'loading' }
  | { mode: 'demo'; reason: 'no_server' | 'signed_out' }
  | { mode: 'live'; me: Me; stats: Stats; shoots: ShootSummary[] };

export function useLibrary(): Library {
  const [state, setState] = useState<Library>({ mode: 'loading' });

  useEffect(() => {
    const ac = new AbortController();
    (async () => {
      try {
        const me = await get<Me>('/me', ac.signal);
        const [stats, shoots] = await Promise.all([
          get<Stats>('/stats', ac.signal),
          get<ShootSummary[]>('/shoots', ac.signal),
        ]);
        setState({ mode: 'live', me, stats, shoots });
      } catch (e) {
        if ((e as Error).name === 'AbortError') return;
        setState({ mode: 'demo', reason: isNoServer(e) ? 'no_server' : 'signed_out' });
      }
    })();
    return () => ac.abort();
  }, []);

  return state;
}
