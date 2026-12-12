import { Check } from './Logo';
import { groups } from '../assets/photos';
import Thumb from './Thumb';
import './Audiences.css';

const CARDS = [
  {
    tint: '#EAF0FF', title: 'Everyday phones', shots: groups.everyday,
    body: 'Baby photos, family videos, the same forwarded picture saved fifteen times. Keep them all without the “storage full” popup.',
    points: ['Forwarded duplicates kept just once', 'Full quality, never “optimized”', 'No monthly bill'],
  },
  {
    tint: '#FFF4D6', title: 'Gig workers', shots: groups.gig,
    body: 'Your phone is your office. Clear space so your work apps keep running, and still find that delivery photo when a customer asks.',
    points: ['Proof photos sorted by day', 'Pull back one photo in seconds', 'Works on budget phones'],
  },
  {
    tint: '#E6F7F0', title: 'Photographers', shots: groups.photographers,
    body: 'Every shoot is another 60 GB, and drives keep getting pricier. Archive smaller and send any original back to a client, byte for byte.',
    points: ['Smart about RAW and JPEG', 'Shoots by date and burst', 'Verified re-delivery'],
  },
];

function Audiences() {
  return (
    <section id="who" className="who">
      <div className="container who-inner">
        <div className="section-head who-head">
          <p className="eyebrow">Who it’s for</p>
          <h2 className="section-title">Made for anyone who’s run out of room.</h2>
        </div>
        <div className="who-grid">
          {CARDS.map((c) => (
            <article className="who-card lift" key={c.title} style={{ background: c.tint }}>
              <div className="who-photos">
                <div>
                  {c.shots.map((i) => <Thumb key={i} index={i} radius={10} />)}
                </div>
              </div>
              <h3>{c.title}</h3>
              <p>{c.body}</p>
              <ul>
                {c.points.map((p) => (
                  <li key={p}><Check /><span>{p}</span></li>
                ))}
              </ul>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}

export default Audiences;
