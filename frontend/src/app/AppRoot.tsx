import { useEffect, type MouseEvent } from 'react';
import { navigate, useLocation } from './router';
import { SCREENS } from './routes';
import './app.css';

/**
 * Renders one web-app screen. Any element with data-go="/path" navigates there,
 * so the screens stay plain markup and the flow is wired in one place.
 */
function AppRoot() {
  const { pathname, hash } = useLocation();
  const path = pathname.replace(/\/+$/, '') || '/app';
  const screen = SCREENS.find((s) => s.path === path);

  useEffect(() => {
    const prev = document.body.style.background;
    document.body.style.background = '#F5F7FB';
    return () => { document.body.style.background = prev; };
  }, []);

  useEffect(() => {
    if (!screen) navigate(SCREENS[0].path);
    else document.title = `${screen.title} · Relic`;
  }, [screen]);

  useEffect(() => {
    if (!screen || !hash) return;
    document.getElementById(hash.slice(1))?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, [screen, hash]);

  if (!screen) return null;

  const onClick = (e: MouseEvent) => {
    const el = (e.target as HTMLElement).closest<HTMLElement>('[data-go]');
    if (!el) return;
    const to = el.dataset.go;
    if (to) {
      e.preventDefault();
      navigate(to);
    }
  };

  return (
    <div className="relic-app" onClick={onClick}>
      <screen.Component />
    </div>
  );
}

export default AppRoot;
