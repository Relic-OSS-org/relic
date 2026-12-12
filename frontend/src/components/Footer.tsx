import { LogoMark } from './Logo';
import './Footer.css';

const GITHUB = 'https://github.com/Relic-OSS-org/relic';

const COLUMNS = [
  { title: 'Product', links: [['How it works', '#how'], ['Safety', '#safe'], ['FAQ', '#faq']] },
  { title: 'For you', links: [['Everyday phones', '#who'], ['Gig workers', '#who'], ['Photographers', '#who']] },
  { title: 'Get started', links: [['Setup guide', '#start'], ['Phone app', '#'], ['Docs', '#']] },
  { title: 'Open source', links: [['GitHub', GITHUB], ['Contributing', '#'], ['Security', '#']] },
];

function Footer() {
  return (
    <footer className="footer">
      <div className="footer-top">
        <div className="footer-brand">
          <a href="#" aria-label="Relic home" className="footer-logo">
            <LogoMark size={36} />
            <span>relic</span>
          </a>
          <p>Free up your phone. Keep every photo. Free and open source.</p>
        </div>
        <div className="footer-cols">
          {COLUMNS.map((c) => (
            <nav key={c.title} aria-label={c.title}>
              <p>{c.title}</p>
              {c.links.map(([label, href]) => <a key={label} href={href}>{label}</a>)}
            </nav>
          ))}
        </div>
      </div>
      <div className="footer-bottom">
        <span>© 2026 Relic. Built by Koded and D’anonymousCoder for Hack Club Third Space.</span>
        <span>MIT licence</span>
      </div>
      <div className="footer-credit">
        Photos: nature pictures from Wikimedia Commons, licensed CC BY-SA. Individual credits to be added before launch.
      </div>
    </footer>
  );
}

export default Footer;
