import { useEffect, useState } from 'react';

const reduced = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Counts from 0 to `target` once `start` is true. */
export function useCountUp(target: number, start: boolean, ms = 1200) {
  const [value, setValue] = useState(0);

  useEffect(() => {
    if (!start) return;
    if (reduced()) return;
    let raf = 0;
    const t0 = performance.now();
    const tick = (now: number) => {
      const p = Math.min((now - t0) / ms, 1);
      setValue(Math.round(target * (1 - Math.pow(1 - p, 3))));
      if (p < 1) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [target, start, ms]);

  if (reduced()) return start ? target : 0;
  return value;
}
