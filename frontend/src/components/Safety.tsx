import { Fragment } from 'react';
import { Check } from './Logo';
import { photos } from '../assets/photos';
import { useVerify } from '../hooks/useVerify';
import './Safety.css';

const BADGES = [
  { label: 'Lossless only', blue: false },
  { label: 'Checked before saving', blue: false },
  { label: 'Checked on every download', blue: false },
  { label: 'Runs on your own computer', blue: true },
];

function Safety() {
  const { state, run, reset } = useVerify(1300);
  const ok = state === 'ok';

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
                  <span className={`safe-tick${ok ? ' is-ok' : ''}`}>
                    {state === 'checking' ? <i className="spin spin-light" aria-hidden="true" /> : <Check size={22} color="#FFFFFF" width={3} />}
                  </span>
                )}
                <div className="safe-shot">
                  <img src={photos[1]} alt="" loading="lazy" />
                  <p>{l}</p>
                  <code className={i === 1 && state === 'idle' ? 'is-hidden' : undefined}>9f2c…6a0e</code>
                </div>
              </Fragment>
            ))}
          </div>
          <div className="safe-verify" aria-live="polite">
            {ok ? (
              <>
                <span><b>Perfect match.</b> Both fingerprints are identical.</span>
                <button type="button" onClick={reset}>Reset</button>
              </>
            ) : (
              <>
                <span>{state === 'checking' ? 'Comparing fingerprints…' : 'Restore the photo and compare it with the original.'}</span>
                <button type="button" onClick={run} disabled={state === 'checking'}>Verify</button>
              </>
            )}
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
