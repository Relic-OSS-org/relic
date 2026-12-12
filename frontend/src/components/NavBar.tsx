import { LogoMark } from './Logo';
import './NavBar.css';

function NavBar() {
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
          <button type="button" className="nav-menu" aria-label="Open menu">
            <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
              <path d="M4 7h16M4 12h16M4 17h16" />
            </svg>
          </button>
        </div>
      </nav>
    </header>
  );
}

export default NavBar;
