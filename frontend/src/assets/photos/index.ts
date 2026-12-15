import p1 from './p1.jpg';
import p2 from './p2.jpg';
import p3 from './p3.jpg';
import p4 from './p4.jpg';
import p5 from './p5.jpg';
import p6 from './p6.jpg';
import p7 from './p7.jpg';
import p8 from './p8.jpg';
import p9 from './p9.jpg';
import p10 from './p10.jpg';
import p11 from './p11.jpg';
import p12 from './p12.jpg';

/** Nature photos from Wikimedia Commons (CC BY-SA). Credit them in the footer. */
export const photos = [p1, p2, p3, p4, p5, p6, p7, p8, p9, p10, p11];

/** The web app mock-ups use a twelfth photo as well. */
export const appPhotos = [...photos, p12];

/**
 * There are only 11 photos, so each section draws from its own slice instead of
 * repeating the same strip everywhere. Indexes point into `photos`.
 */
export const groups = {
  heroDay1: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9],
  heroDay2: [10, 4, 2, 7, 1],
  everyday: [3, 4, 0],
  gig: [6, 7, 5],
  photographers: [8, 9, 10],
  restore: 1,
  dupes: [2, 3, 4, 5],
  cta: [2, 3, 4, 5, 6, 7, 8, 9, 10],
} as const;
