import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(path.dirname(new URL(import.meta.url).pathname), '..');
const html = fs.readFileSync(path.join(root, 'index.html'), 'utf8');
const favicon = fs.readFileSync(path.join(root, 'assets/favicon.svg'), 'utf8');
const errors = [];

const required = [
  'fonts/InstrumentSerif-Italic.ttf',
  'fonts/Geist.ttf',
  'fonts/GeistMono-Regular.ttf',
  'assets/favicon.svg',
  'assets/relic-hero.webp',
  'assets/relic-hero.avif',
  'assets/photos/friends.webp',
  'assets/photos/friends.avif',
  'assets/photos/jollof.webp',
  'assets/photos/jollof.avif',
  'assets/photos/sunset.webp',
  'assets/photos/sunset.avif',
  'assets/photos/puppy.webp',
  'assets/photos/puppy.avif',
  'assets/photos/graduation.webp',
  'assets/photos/graduation.avif',
  'assets/photos/notes.webp',
  'assets/photos/notes.avif'
];
for (const file of required) {
  if (!fs.existsSync(path.join(root, file))) errors.push(`missing ${file}`);
}

const banned = [
  /#3B6BFF/i,
  /#335EE0/i,
  /#8EB4FF/i,
  /#2B59FF/i,
  /cobalt/i,
  /Caveat/,
  /JetBrains Mono/,
  /docker compose/i,
  /BLAKE3/i,
  /cartoon/i,
  /\bS3\b/,
  /\bNAS\b/,
  /\bHEIC\b/,
  /\bRAF\b/,
  /\b01A\b/,
  /scene-0/
];
for (const pattern of banned) {
  if (pattern.test(html) || pattern.test(favicon)) errors.push(`banned token ${pattern}`);
}

function channel(hex) {
  return [hex.slice(1, 3), hex.slice(3, 5), hex.slice(5, 7)].map((part) => parseInt(part, 16));
}
for (const source of [html, favicon]) {
  for (const match of source.matchAll(/#([0-9a-fA-F]{6})\b/g)) {
    const [r, g, b] = channel(match[0]);
    if (b > r + 24 && b > g + 24 && b > 80) errors.push(`blue-dominant color ${match[0]}`);
  }
}

if (!html.includes('SHA-256')) errors.push('missing SHA-256');
if (!html.includes('https://github.com/Relic-OSS-org/relic')) errors.push('missing GitHub link');
if (!html.includes('Geist Mono')) errors.push('missing Geist Mono');
if (!html.includes('id="hero-title"')) errors.push('missing hero title');
if (html.includes('Example library') || html.includes('Numbers are examples')) errors.push('placeholder footnote remains');

if (errors.length) {
  console.error(errors.join('\n'));
  process.exit(1);
}
console.log('lint ok');
