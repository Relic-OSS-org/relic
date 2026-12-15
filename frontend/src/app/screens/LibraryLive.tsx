// Live pieces of the Library screen: the album cards drawn from the user's
// shoots. Styles are copied from the design's album card (Library.tsx).
import type { ShootSummary } from '../api';
import { thumbnailURL } from '../api';
import { bytes, plural } from '../format';

const card = { textDecoration: 'none', background: '#FFFFFF', border: '1px solid #E6E8EF', borderRadius: '20px', padding: '10px', display: 'flex', flexDirection: 'column', gap: '12px', color: 'inherit' } as const;
const bigImg = { display: 'block', width: '100%', aspectRatio: 'auto', height: '100%', objectFit: 'cover', borderRadius: '12px', background: '#DDE3F0' } as const;
const smallImg = { display: 'block', width: '100%', aspectRatio: '1', objectFit: 'cover', borderRadius: '12px', background: '#DDE3F0' } as const;
const chip = { display: 'inline-flex', alignItems: 'center', gap: '6px', padding: '4px 10px', borderRadius: '999px', fontSize: '13px', fontWeight: '600', whiteSpace: 'nowrap' } as const;

function Cover({ id, style }: { id?: string; style: React.CSSProperties }) {
  // An empty tile keeps the card's shape for albums with fewer than 3 previews.
  return id ? <img src={thumbnailURL(id)} alt="" loading="lazy" style={style} /> : <div aria-hidden="true" style={{ ...style, minHeight: '60px' }} />;
}

function AlbumCard({ s }: { s: ShootSummary }) {
  const done = s.file_count > 0 && s.files_archived === s.file_count;
  return (
    <a href="/app/album" data-go="/app/album" style={card}>
      <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: '4px' }}>
        <Cover id={s.cover_ids[0]} style={bigImg} />
        <div style={{ display: 'grid', gap: '4px' }}>
          <Cover id={s.cover_ids[1]} style={smallImg} />
          <Cover id={s.cover_ids[2]} style={smallImg} />
        </div>
      </div>
      <div style={{ padding: '0 6px 6px', display: 'flex', flexDirection: 'column', gap: '6px' }}>
        <b style={{ fontSize: '16px' }}>{s.name}</b>
        <span style={{ fontSize: '14px', color: '#4B5468' }}>
          {plural(s.file_count, 'item')} · {bytes(s.stored_size || s.total_size)} {s.stored_size ? 'on disk' : 'waiting'}
        </span>
        <div>
          {done ? (
            <span style={{ ...chip, background: '#E7F7F0', color: '#0B7A55' }}>
              <svg aria-hidden="true" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#0B7A55" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" style={{ flex: '0 0 auto' }}><path d="M20 6 9 17l-5-5" /></svg>
              Kept safe
            </span>
          ) : (
            <span style={{ ...chip, background: '#EEF2FF', color: '#1B3BCC' }}>
              {s.files_archived} of {s.file_count} kept safe
            </span>
          )}
        </div>
      </div>
    </a>
  );
}

export function LiveAlbums({ shoots }: { shoots: ShootSummary[] }) {
  if (shoots.length === 0) {
    return (
      <p style={{ gridColumn: '1 / -1', margin: 0, fontSize: '15px', color: '#4B5468' }}>
        No albums yet. <a href="/app/add" data-go="/app/add" style={{ color: '#2B59FF', fontWeight: 600 }}>Add photos</a> to start your library.
      </p>
    );
  }
  return <>{shoots.map((s) => <AlbumCard key={s.id} s={s} />)}</>;
}
