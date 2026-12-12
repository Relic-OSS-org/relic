import { useInView } from '../hooks/useInView';
import { useCountUp } from '../hooks/useCountUp';
import './Problem.css';

const STATS = [
  { n: 65, prefix: '', suffix: '%', text: 'have regretted deleting a photo or video to free up space.', source: 'SanDisk consumer study, India' },
  { n: 29, prefix: '', suffix: '%', text: 'run out of phone storage at least once a week.', source: 'SanDisk consumer study, India' },
  { n: 42, prefix: '', suffix: '%', text: 'say photos and videos are what fills their phone.', source: 'Tom’s Guide reader poll, 2026' },
  { n: 50, prefix: '~', suffix: '%', text: 'jump in hard drive prices since late 2025.', source: 'Fstoppers, Nov 2026' },
];

function StatCard({ s, go }: { s: (typeof STATS)[number]; go: boolean }) {
  const n = useCountUp(s.n, go);
  return (
    <div className="stat-card lift">
      <p className="stat-value" aria-label={`${s.prefix}${s.n}${s.suffix}`}>{s.prefix}{n}{s.suffix}</p>
      <p className="stat-text">{s.text}</p>
      <p className="stat-source">{s.source}</p>
    </div>
  );
}

function Problem() {
  const [ref, seen] = useInView<HTMLDivElement>(0.3);
  return (
    <section className="problem">
      <div className="container problem-inner">
        <div className="section-head problem-head">
          <p className="eyebrow">Sound familiar?</p>
          <h2 className="section-title">“Storage full.” Then you start deleting memories.</h2>
        </div>
        <div className="problem-grid" ref={ref}>
          {STATS.map((s) => <StatCard key={s.n} s={s} go={seen} />)}
        </div>
      </div>
    </section>
  );
}

export default Problem;
