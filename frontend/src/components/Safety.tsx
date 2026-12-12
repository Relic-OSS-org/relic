import { Fragment } from 'react';
import { Check } from './Logo';
import { photos } from '../assets/photos';
import './Safety.css';

const BADGES = [
  { label: 'Lossless only', blue: false },
  { label: 'Checked before saving', blue: false },
  { label: 'Checked on every download', blue: false },
  { label: 'Runs on your own computer', blue: true },
];

function Safety() {
  return (
    <section id="safe" className="safe">
      <div className="container safe-inner">
        <div className="safe-copy">
          <p className="eyebrow safe-eyebrow">Safety</p>
          <h2 className="section-title">
            Full quality. Checked twice. <span>Or you get an error, not a broken photo.</span>
          </h2>
          <p className="safe-lede">
            Some apps quietly swap your originals for smaller “optimized” copies. Relic never does. Every file gets a fingerprint when it arrives, and that fingerprint is checked again every time you download it.
          </p>
          <div className="safe-badges">
            {BADGES.map((b) => (
              <span key={b.label} className={b.blue ? 'is-blue' : undefined}>{b.label}</span>
            ))}
          </div>
        </div>

        <div className="safe-panel">
          <div className="safe-compare">
            {['Original', 'Restored'].map((l, i) => (
              <Fragment key={l}>
                {i === 1 && (
                  <span className="safe-tick"><Check size={22} color="#FFFFFF" width={3} /></span>
                )}
                <div className="safe-shot">
                  <img src={photos[1]} alt="" loading="lazy" />
                  <p>{l}</p>
                  <code>9f2c…6a0e</code>
                </div>
              </Fragment>
            ))}
          </div>
          <div className="safe-note">
            <b>Good to know:</b> Relic is one safe copy, not a backup. Keep a second copy somewhere else too.
          </div>
        </div>
      </div>
    </section>
  );
}

export default Safety;
