import { Check } from './Logo';
import { groups } from '../assets/photos';
import Thumb from './Thumb';
import { useInView } from '../hooks/useInView';
import { useCountUp } from '../hooks/useCountUp';
import { useVerify } from '../hooks/useVerify';
import './HowItWorks.css';

function HowItWorks() {
  const [ref, seen] = useInView<HTMLDivElement>(0.3);
  const dupes = useCountUp(2611, seen, 1500);
  const restore = useVerify();

  return (
    <section id="how" className="how">
      <div className="container how-inner">
        <div className="section-head how-head">
          <p className="eyebrow">How it works</p>
          <h2 className="section-title">Three taps to a lighter phone.</h2>
        </div>
        <div className="how-grid" ref={ref}>
          <div className="how-card lift">
            <span className="how-num">1</span>
            <h3>Pick what to move</h3>
            <p>Choose a whole camera roll, an album or a shoot, from the phone app or your browser.</p>
            <div className="how-demo">
              <div className="how-bars">
                <div>
                  <div className="how-row"><span>IMG_2291.HEIC</span><span>done</span></div>
                  <div className="how-track"><div style={{ width: seen ? '100%' : '0%' }} /></div>
                </div>
                <div>
                  <div className="how-row"><span>VID_0418.MP4</span><span>64%</span></div>
                  <div className="how-track"><div style={{ width: seen ? '64%' : '0%' }} /></div>
                </div>
              </div>
            </div>
          </div>

          <div className="how-card lift">
            <span className="how-num">2</span>
            <h3>Relic makes room</h3>
            <p>Duplicates are stored once and photos are packed smarter. Then it’s safe to clear them off your phone.</p>
            <div className="how-demo">
              <div className="how-dupes">
                <div className="how-thumbs">
                  {groups.dupes.map((p) => <Thumb key={p} index={p} radius={6} />)}
                </div>
                <div className="how-dupes-text">
                  <b>{dupes.toLocaleString('en-US')} duplicates</b>
                  <span>stored just once</span>
                </div>
              </div>
            </div>
          </div>

          <div className="how-card lift">
            <span className="how-num">3</span>
            <h3>Get any photo back</h3>
            <p>Open your library, tap a photo, download it. It comes back exactly as it went in, checked first.</p>
            <div className="how-demo">
              <div className="how-match" aria-live="polite">
                <span className={restore.state === 'ok' ? 'is-ok' : undefined}>
                  {restore.state === 'checking' ? <i className="spin" aria-hidden="true" /> : <Check color={restore.state === 'ok' ? '#12A877' : '#8A93A6'} />}
                </span>
                {restore.state === 'ok' ? (
                  <span><b>Perfect match.</b> Identical to the original.</span>
                ) : restore.state === 'checking' ? (
                  <span><b>Checking the fingerprint…</b></span>
                ) : (
                  <button type="button" onClick={restore.run}>Try a restore</button>
                )}
                {restore.state === 'ok' && <button type="button" className="how-again" onClick={restore.reset}>Again</button>}
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

export default HowItWorks;
