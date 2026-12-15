import { useEffect, useState } from 'react';

const EVENT = 'relic:navigate';

/** Go to a path, optionally with a #hash that the app scrolls to. */
export function navigate(to: string) {
  const here = window.location.pathname + window.location.hash;
  if (to === here) return;
  window.history.pushState({}, '', to);
  window.dispatchEvent(new Event(EVENT));
  if (!to.includes('#')) window.scrollTo(0, 0);
}

export type Location = { pathname: string; hash: string };

/** Current location, kept in sync with back/forward and navigate(). */
export function useLocation(): Location {
  const read = () => ({ pathname: window.location.pathname, hash: window.location.hash });
  const [loc, setLoc] = useState(read);
  useEffect(() => {
    const sync = () => setLoc(read());
    window.addEventListener('popstate', sync);
    window.addEventListener(EVENT, sync);
    return () => {
      window.removeEventListener('popstate', sync);
      window.removeEventListener(EVENT, sync);
    };
  }, []);
  return loc;
}

export const usePath = () => useLocation().pathname;
