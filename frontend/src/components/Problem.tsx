import './Problem.css';

const STATS = [
  { value: '65%', text: 'have regretted deleting a photo or video to free up space.', source: 'SanDisk consumer study, India' },
  { value: '29%', text: 'run out of phone storage at least once a week.', source: 'SanDisk consumer study, India' },
  { value: '42%', text: 'say photos and videos are what fills their phone.', source: 'Tom’s Guide reader poll, 2026' },
  { value: '~50%', text: 'jump in hard drive prices since late 2025.', source: 'Fstoppers, Nov 2026' },
];

function Problem() {
  return (
    <section className="problem">
      <div className="container problem-inner">
        <div className="section-head problem-head">
          <p className="eyebrow">Sound familiar?</p>
          <h2 className="section-title">“Storage full.” Then you start deleting memories.</h2>
        </div>
        <div className="problem-grid">
          {STATS.map((s) => (
            <div className="stat-card" key={s.value}>
              <p className="stat-value">{s.value}</p>
              <p className="stat-text">{s.text}</p>
              <p className="stat-source">{s.source}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

export default Problem;
