import { useEffect, useState } from 'react';
import { LogoMark } from './Logo';
import './NavBar.css';

function NavBar() {
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [open]);

  return (
    <header className="nav">
      <nav aria-label="Main" className="nav-inner">
        <a href="#" aria-label="Relic home" className="nav-brand">
          <LogoMark size={34} />
          <span className="nav-wordmark">relic</span>
        </a>
        <div className="nav-links">
          <a className="nav-link" href="#who">Who it’s for</a>
          <a className="nav-link" href="#how">How it works</a>
          <a className="nav-link" href="#safe">Safety</a>
          <a className="nav-link" href="#faq">FAQ</a>
          <a href="#start" className="btn nav-cta">Get Relic</a>
          <button type="button" className="nav-menu" aria-label={open ? 'Close menu' : 'Open menu'} aria-expanded={open} aria-controls="mobile-menu" onClick={() => setOpen((o) => !o)}>
            <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <path d={open ? 'M6 6l12 12M18 6 6 18' : 'M4 7h16M4 12h16M4 17h16'} />
            </svg>
          </button>
        </div>
      </nav>
      {open && (
        <div id="mobile-menu" className="nav-sheet">
          {[['Who it’s for', '#who'], ['How it works', '#how'], ['Safety', '#safe'], ['FAQ', '#faq']].map(([l, h]) => (
            <a key={h} href={h} onClick={() => setOpen(false)}>{l}</a>
          ))}
        </div>
      )}
    </header>
  );
}

export default NavBar;
