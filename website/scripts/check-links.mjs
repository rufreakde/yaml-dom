// Checks every link between pages of the built documentation. A link that
// leads to a page that does not exist fails the build.
//
// The example sites under dist/examples are not checked: they are copies of
// separate sites. Links to other hosts are not followed.

import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, posix } from 'node:path';
import { fileURLToPath } from 'node:url';

const site = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const base = '/yaml-dom';

function pages(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) {
      if (dir === site && (name === 'examples' || name === 'pagefind' || name === '_astro')) continue;
      pages(full, out);
    } else if (name.endsWith('.html')) out.push(full);
  }
  return out;
}

const exists = (path) => {
  const file = join(site, path);
  return existsSync(file) && (statSync(file).isFile() || existsSync(join(file, 'index.html')));
};

const broken = [];
for (const file of pages(site)) {
  const from = base + '/' + file.slice(site.length + 1).replaceAll('\\', '/').replace(/index\.html$/, '');
  const html = readFileSync(file, 'utf8');
  for (const [, href] of html.matchAll(/<(?:a|img|link|script)\b[^>]*?\s(?:href|src)="([^"]+)"/g)) {
    if (/^(?:[a-z]+:|#|\/\/)/i.test(href)) continue;
    const target = posix.normalize(href.startsWith('/') ? href : posix.join(from, href)).replace(/[#?].*$/, '');
    if (!target.startsWith(base + '/') && target !== base) {
      broken.push(`${from}  ->  ${href}  (leaves the site)`);
      continue;
    }
    if (!exists(decodeURIComponent(target.slice(base.length)))) broken.push(`${from}  ->  ${href}`);
  }
}
if (broken.length > 0) {
  console.error(`check-links: ${broken.length} broken link(s):\n  ${[...new Set(broken)].join('\n  ')}`);
  process.exit(1);
}
console.log('check-links: every link between pages leads somewhere');
