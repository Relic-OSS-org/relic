import './Faq.css';

const ITEMS = [
  { q: 'Will my photos look worse?', a: 'No. Relic only uses lossless methods. What comes out is exactly what went in, and every download is checked.' },
  { q: 'Do I need my own computer or server?', a: 'Today, yes. Set Relic up once on a laptop or home computer, and everyone in the family or studio can use the phone app.' },
  { q: 'How much space will I get back?', a: 'On your phone, everything you move. In the archive, it depends on your duplicates and file types. Relic shows you the savings for every album.' },
  { q: 'Is this a backup?', a: 'No. It’s one safe, checked copy. Keep another copy somewhere else.' },
  { q: 'What does it cost?', a: 'Nothing. Relic is free and open source. You only pay for the disk you run it on.' },
];

function Faq() {
  return (
    <section id="faq" className="faq">
      <div className="faq-inner">
        <div className="faq-head">
          <p className="eyebrow">FAQ</p>
          <h2 className="section-title">Questions people ask</h2>
        </div>
        <div className="faq-list">
          {ITEMS.map((it, i) => (
            <details key={it.q} open={i === 0}>
              <summary>
                {it.q}
                <span aria-hidden="true">+</span>
              </summary>
              <p>{it.a}</p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}

export default Faq;
