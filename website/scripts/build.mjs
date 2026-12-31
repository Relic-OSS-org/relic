import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(path.dirname(new URL(import.meta.url).pathname), '..');
const out = path.join(root, 'public');
const required = [
  'index.html',
  'assets/favicon.svg',
  'assets/relic-hero.webp',
  'assets/relic-hero.avif',
  'assets/photos/friends.webp',
  'assets/photos/sunset.avif',
  'assets/photos/notes.webp',
  'fonts/InstrumentSerif-Italic.ttf',
  'fonts/Geist.ttf',
  'fonts/GeistMono-Regular.ttf'
];

for (const file of required) {
  const full = path.join(root, file);
  if (!fs.existsSync(full) || fs.statSync(full).size === 0) {
    console.error(`build missing ${file}`);
    process.exit(1);
  }
}

const html = fs.readFileSync(path.join(root, 'index.html'), 'utf8');
if (!html.includes('<!doctype html>') || !html.includes('id="hero-title"')) {
  console.error('build found an incomplete index.html');
  process.exit(1);
}

fs.rmSync(out, { recursive: true, force: true });
fs.mkdirSync(out, { recursive: true });
fs.copyFileSync(path.join(root, 'index.html'), path.join(out, 'index.html'));
fs.cpSync(path.join(root, 'assets'), path.join(out, 'assets'), { recursive: true });
fs.cpSync(path.join(root, 'fonts'), path.join(out, 'fonts'), { recursive: true });

for (const file of required) {
  const full = path.join(out, file);
  if (!fs.existsSync(full) || fs.statSync(full).size === 0) {
    console.error(`build output missing ${file}`);
    process.exit(1);
  }
}

console.log('build ok');
