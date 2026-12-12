import './Compare.css';

const COLUMNS = ['Deleting', 'Cloud plan', 'Extra drive'];

const ROWS: { label: string; relic: string; others: string[] }[] = [
  { label: 'Keeps every original', relic: 'Yes', others: ['No', 'Usually', 'Yes'] },
  { label: 'Monthly cost', relic: 'None', others: ['None', 'Every month', 'None'] },
  { label: 'Removes duplicates', relic: 'Automatically', others: ['By hand', 'Rarely', 'No'] },
  { label: 'Proves nothing changed', relic: 'Every download', others: ['—', 'Not shown', 'No'] },
  { label: 'Setup', relic: 'Once, today', others: ['None', 'None', 'A little'] },
];

function Compare() {
  return (
    <section className="compare">
      <div className="container compare-inner">
        <div className="section-head compare-head">
          <p className="eyebrow">Compared</p>
          <h2 className="section-title">Better than deleting. Cheaper than the cloud.</h2>
        </div>
        <div className="compare-scroll">
          <table className="compare-table">
            <thead>
              <tr>
                <th scope="col" className="c-blank"><br /></th>
                <th scope="col" className="c-relic">Relic</th>
                {COLUMNS.map((c) => <th scope="col" key={c} className="c-col">{c}</th>)}
              </tr>
            </thead>
            <tbody>
              {ROWS.map((r) => (
                <tr key={r.label}>
                  <th scope="row">{r.label}</th>
                  <td className="c-relic-cell">{r.relic}</td>
                  {r.others.map((o, i) => <td key={i}>{o}</td>)}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="compare-note">
          How much smaller your archive gets depends on what you store: duplicates are free, RAW and screenshots shrink most, phone videos don’t shrink at all. First benchmark: smallest archive of seven tools tested.
        </p>
      </div>
    </section>
  );
}

export default Compare;
