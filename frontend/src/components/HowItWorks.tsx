import { Check } from './Logo';
import { photos } from '../assets/photos';
import './HowItWorks.css';

function HowItWorks() {
  return (
    <section id="how" className="how">
      <div className="container how-inner">
        <div className="section-head how-head">
          <p className="eyebrow">How it works</p>
          <h2 className="section-title">Three taps to a lighter phone.</h2>
        </div>
        <div className="how-grid">
          <div className="how-card lift">
            <span className="how-num">1</span>
            <h3>Pick what to move</h3>
            <p>Choose a whole camera roll, an album or a shoot, from the phone app or your browser.</p>
            <div className="how-demo">
              <div className="how-bars">
                <div>
                  <div className="how-row"><span>IMG_2291.HEIC</span><span>done</span></div>
                  <div className="how-track"><div style={{ width: '100%' }} /></div>
                </div>
                <div>
                  <div className="how-row"><span>VID_0418.MP4</span><span>64%</span></div>
                  <div className="how-track"><div style={{ width: '64%' }} /></div>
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
                  {[1, 2, 3, 4].map((i) => <img key={i} src={photos[i]} alt="" loading="lazy" />)}
                </div>
                <div className="how-dupes-text">
                  <b>2,611 duplicates</b>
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
              <div className="how-match">
                <span><Check /></span>
                <span><b>Perfect match.</b> Identical to the original.</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

export default HowItWorks;
