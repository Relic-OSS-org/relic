import { useState } from 'react';
import { Check, LogoMark } from './Logo';
import { photos } from '../assets/photos';
import './Hero.css';

type AudienceKey = 'everyday' | 'gig' | 'photographers';

type Audience = {
  label: string;
  sub: string;
  cta: string;
  phoneTitle: string;
  freeGB: string;
  moved: string;
  dupes: string;
  shoot: string;
  shoot2: string;
  shoot3: string;
  saved: string;
  day1: string;
  day2: string;
};

const AUDIENCES: Record<AudienceKey, Audience> = {
  everyday: {
    label: 'My phone is always full',
    sub: 'Relic moves your photos and videos to a computer you own, keeps forwarded duplicates just once, and gives back every original exactly as it was. No monthly bill. No blurry “optimized” copies.',
    cta: 'Free up my phone',
    phoneTitle: 'Your phone has room again',
    freeGB: '30.9', moved: '28.3 GB', dupes: '2,611',
    shoot: 'Family 2026', shoot2: 'Baby’s first year', shoot3: 'WhatsApp media',
    saved: '14.2 GB', day1: 'Sunday, 7 Dec', day2: 'Saturday, 6 Dec',
  },
  gig: {
    label: 'My phone is my workplace',
    sub: 'Move delivery photos, receipts and chat media off your phone so your work apps keep running. Need proof for a customer? Pull back any single photo in seconds.',
    cta: 'Make room for work',
    phoneTitle: 'Work apps running again',
    freeGB: '30.9', moved: '28.3 GB', dupes: '3,918',
    shoot: 'Deliveries, Nov', shoot2: 'Receipts & IDs', shoot3: 'Chat media',
    saved: '9.6 GB', day1: 'Thursday, 27 Nov', day2: 'Wednesday, 26 Nov',
  },
  photographers: {
    label: 'I shoot for clients',
    sub: 'Archive finished shoots into less space on your own drive, drop duplicate card dumps, and send any client their original RAW years later, byte for byte.',
    cta: 'Archive a shoot',
    phoneTitle: 'Shoot archived',
    freeGB: '58.2', moved: '58.2 GB', dupes: '1,204',
    shoot: 'Adeola & Tunde', shoot2: 'Studio portraits', shoot3: 'Brand shoot, Oct',
    saved: '8.1 GB', day1: 'Ceremony', day2: 'Reception',
  },
};

const KEYS: AudienceKey[] = ['everyday', 'gig', 'photographers'];

const DAY1 = photos.slice(0, 10);
const DAY2 = photos.slice(3, 8);

function Hero() {
  const [current, setCurrent] = useState<AudienceKey>('everyday');
  const a = AUDIENCES[current];

  return (
    <section className="hero">
      <div className="hero-inner">
        <div className="hero-copy">
          <div role="group" aria-label="What sounds like you?" className="hero-tabs">
            {KEYS.map((k) => (
              <button
                key={k}
                type="button"
                aria-pressed={current === k}
                className={`hero-tab${current === k ? ' is-on' : ''}`}
                onClick={() => setCurrent(k)}
              >
                {AUDIENCES[k].label}
              </button>
            ))}
          </div>

          <h1 className="hero-title">
            Free up your phone. <span>Keep every photo.</span>
          </h1>
          <p className="hero-sub">{a.sub}</p>

          <div className="hero-actions">
            <a href="#start" className="btn hero-primary">
              {a.cta}
              <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M5 12h14M13 6l6 6-6 6" />
              </svg>
            </a>
            <a href="#how" className="btn hero-secondary">See how it works</a>
          </div>

          <div className="hero-trust">
            {['Free and open source', 'Full quality, always', 'Every file double-checked'].map((t) => (
              <span key={t}><Check />{t}</span>
            ))}
          </div>
        </div>

        <div className="hero-vis">
          <div className="laptop">
            <div className="laptop-shell">
              <div className="laptop-screen">
                <div className="laptop-bar">
                  <i style={{ background: '#FF5F57' }} />
                  <i style={{ background: '#FEBC2E' }} />
                  <i style={{ background: '#28C840' }} />
                  <span className="laptop-url">relic.home/library</span>
                </div>
                <div className="laptop-body">
                  <div className="lp-side">
                    <div className="lp-brand"><LogoMark size={16} /><span>relic</span></div>
                    <p className="lp-item is-active">{a.shoot}</p>
                    <p className="lp-item">{a.shoot2}</p>
                    <p className="lp-item">{a.shoot3}</p>
                    <div className="lp-saved"><span>Space saved</span><b>{a.saved}</b></div>
                  </div>
                  <div className="lp-main">
                    <div className="lp-head">
                      <p>{a.shoot}</p>
                      <span>✓ All safe</span>
                    </div>
                    <p className="lp-day">{a.day1}</p>
                    <div className="lp-grid">
                      {DAY1.map((src, i) => <img key={i} src={src} alt="" loading="lazy" />)}
                    </div>
                    <p className="lp-day lp-day2">{a.day2}</p>
                    <div className="lp-grid">
                      {DAY2.map((src, i) => <img key={i} src={src} alt="" loading="lazy" />)}
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div className="laptop-base"><div /></div>
          </div>

          <div className="phone">
            <p className="phone-title">{a.phoneTitle}</p>
            <svg aria-hidden="true" width="100%" viewBox="0 0 120 120" className="phone-ring">
              <circle cx="60" cy="60" r="48" fill="none" stroke="#E6E8EF" strokeWidth="12" />
              <circle cx="60" cy="60" r="48" fill="none" stroke="#2B59FF" strokeWidth="12" strokeLinecap="round" strokeDasharray="155 302" transform="rotate(-90 60 60)" />
              <text x="60" y="58" textAnchor="middle" fontFamily="Plus Jakarta Sans, sans-serif" fontWeight="800" fontSize="22" fill="#0B1220">{a.freeGB}</text>
              <text x="60" y="76" textAnchor="middle" fontFamily="Inter, sans-serif" fontSize="11" fill="#4B5468">GB free</text>
            </svg>
            <div className="phone-stats">
              <div><span>Moved</span><b>{a.moved}</b></div>
              <div><span>Duplicates</span><b>{a.dupes}</b></div>
            </div>
            <div className="phone-done">Done, all safe ✓</div>
          </div>

          <p className="hero-note">Illustration. Numbers are examples.</p>
        </div>
      </div>
    </section>
  );
}

export default Hero;
