import { groups } from '../assets/photos';
import Thumb from './Thumb';
import './Cta.css';

function Cta() {
  return (
    <section id="start" className="cta">
      <div className="container cta-wrap">
        <div className="cta-card">
          <div className="cta-copy">
            <h2>Stop choosing which memory to delete.</h2>
            <p>Set Relic up once on a laptop or home computer, then free up every phone in the house.</p>
            <div className="cta-actions">
              <a href="/app/setup" className="btn cta-primary">Get started free</a>
              <a href="https://github.com/Relic-OSS-org/relic" className="btn cta-ghost">View on GitHub</a>
            </div>
          </div>
          <div className="cta-photos">
            <div>
              <div>
                {groups.cta.map((p) => <Thumb key={p} index={p} radius={10} />)}
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

export default Cta;
