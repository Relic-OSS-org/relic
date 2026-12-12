import { photos } from '../assets/photos';
import { usePhotoViewer } from './photoViewerContext';
import './Thumb.css';

/** A photo that opens the viewer on click. */
function Thumb({ index, radius, className }: { index: number; radius: number; className?: string }) {
  const { open } = usePhotoViewer();
  return (
    <button
      type="button"
      className={`thumb${className ? ` ${className}` : ''}`}
      style={{ borderRadius: radius }}
      aria-label={`Open photo ${index + 1}`}
      onClick={() => open(index)}
    >
      <img src={photos[index]} alt="" loading="lazy" />
    </button>
  );
}

export default Thumb;
