#!/usr/bin/env node
// Every in-app link must point at a registered screen.
// The web app screens are wired with data-go="/app/..." and navigate("/app/...");
// a typo there silently breaks the flow, so check them against routes.ts.
import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..', 'src', 'app');
const routes = readFileSync(join(root, 'routes.ts'), 'utf8');
const known = new Set([...routes.matchAll(/path: '([^']+)'/g)].map((m) => m[1]));
known.add('/'); // the landing page

const screensDir = join(root, 'screens');
const bad = [];
for (const file of readdirSync(screensDir).filter((f) => f.endsWith('.tsx'))) {
  const src = readFileSync(join(screensDir, file), 'utf8');
  const targets = [
    ...src.matchAll(/data-go="([^"]+)"/g),
    ...src.matchAll(/navigate\("([^"]+)"\)/g),
    ...src.matchAll(/href="(\/app\/[^"]*)"/g),
  ].map((m) => m[1]);
  for (const t of targets) if (!known.has(t.split('#')[0])) bad.push(`${file}: ${t}`);
}

if (bad.length) {
  console.error('Links to screens that are not in src/app/routes.ts:\n  ' + bad.join('\n  '));
  console.error('Fix the link, or register the screen in routes.ts.');
  process.exit(1);
}
console.log(`app links ok (${known.size} routes)`);
