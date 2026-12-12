import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { photos } from '../assets/photos';
import { PhotoViewerContext } from './photoViewerContext';
import './PhotoViewer.css';

export function PhotoViewerProvider({ children }: { children: ReactNode }) {
  const [index, setIndex] = useState<number | null>(null);
  const opener = useRef<HTMLElement | null>(null);
  const closeBtn = useRef<HTMLButtonElement>(null);

  const open = useCallback((i: number) => {
    opener.current = document.activeElement as HTMLElement | null;
    setIndex(i);
  }, []);
  const close = useCallback(() => {
    setIndex(null);
    opener.current?.focus();
  }, []);
  const step = useCallback((d: number) => {
    setIndex((i) => (i === null ? i : (i + d + photos.length) % photos.length));
  }, []);

  useEffect(() => {
    if (index === null) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') close();
      else if (e.key === 'ArrowRight') step(1);
      else if (e.key === 'ArrowLeft') step(-1);
    };
    document.addEventListener('keydown', onKey);
    document.body.style.overflow = 'hidden';
    closeBtn.current?.focus();
    return () => {
      document.removeEventListener('keydown', onKey);
      document.body.style.overflow = '';
    };
  }, [index, close, step]);

  const value = useMemo(() => ({ open }), [open]);

  return (
    <PhotoViewerContext.Provider value={value}>
      {children}
      {index !== null && (
        <div className="viewer" role="dialog" aria-modal="true" aria-label="Photo viewer" onClick={close}>
          <button ref={closeBtn} type="button" className="viewer-btn viewer-close" aria-label="Close" onClick={close}>
            ✕
          </button>
          <button type="button" className="viewer-btn viewer-prev" aria-label="Previous photo" onClick={(e) => { e.stopPropagation(); step(-1); }}>
            ‹
          </button>
          <figure onClick={(e) => e.stopPropagation()}>
            <img src={photos[index]} alt={`Photo ${index + 1} of ${photos.length}`} />
            <figcaption>
              {index + 1} / {photos.length} <span>· Restored byte for byte ✓</span>
            </figcaption>
          </figure>
          <button type="button" className="viewer-btn viewer-next" aria-label="Next photo" onClick={(e) => { e.stopPropagation(); step(1); }}>
            ›
          </button>
        </div>
      )}
    </PhotoViewerContext.Provider>
  );
}
