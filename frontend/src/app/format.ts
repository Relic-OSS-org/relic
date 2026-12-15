// Number formatting for the app screens, matching the design ("28.3 GB",
// "13,097 photos"). Pure functions, tested with `npm test`.

const UNITS = ['bytes', 'KB', 'MB', 'GB', 'TB'];

/** 28_300_000_000 -> "28.3 GB". Decimal units, as disk makers and the OS use. */
export function bytes(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return '0 GB';
  let i = 0;
  let v = n;
  while (v >= 1000 && i < UNITS.length - 1) {
    v /= 1000;
    i++;
  }
  if (i === 0) return `${v} bytes`;
  const digits = v >= 100 ? 0 : 1;
  return `${v.toFixed(digits)} ${UNITS[i]}`;
}

/** 13097 -> "13,097". */
export function count(n: number): string {
  return Math.round(n).toLocaleString('en-US');
}

/** "1 item" / "2 items". */
export function plural(n: number, one: string, many = `${one}s`): string {
  return `${count(n)} ${n === 1 ? one : many}`;
}

/** Greeting for the hour of the day. */
export function greeting(hour: number): string {
  if (hour < 5) return 'Good evening';
  if (hour < 12) return 'Good morning';
  if (hour < 18) return 'Good afternoon';
  return 'Good evening';
}
