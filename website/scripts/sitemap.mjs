// Writes dist/sitemap.xml: the address of every documentation page, so that
// search engines and other crawlers find them all.
//
// The example sites under dist/examples are left out; they are demonstrations,
// not documentation.
//
// A robots.txt is not written. Crawlers only read it at the top of a host
// (rufreakde.github.io/robots.txt), which belongs to another repository; a
// file under /yaml-dom/ would be ignored. With none there, everything may be
// read, which is what is wanted.
//
// Run after `astro build`.

import { existsSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const site = join(dirname(fileURLToPath(import.meta.url)), '..', 'dist');
const origin = 'https://rufreakde.github.io/yaml-dom';

if (!existsSync(site)) {
  console.error('sitemap: dist/ does not exist. Run `astro build` first.');
  process.exit(1);
}

const pages = [];
(function walk(dir) {
  for (const name of readdirSync(dir).sort()) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) {
      if (dir === site && (name === 'examples' || name === 'pagefind' || name === '_astro')) continue;
      walk(full);
    } else if (name === 'index.html') {
      const path = dir.slice(site.length).replaceAll('\\', '/');
      pages.push(`${origin}${path}/`);
    }
  }
})(site);

const today = new Date().toISOString().slice(0, 10);
const xml =
  '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' +
  pages.map((url) => `  <url><loc>${url}</loc><lastmod>${today}</lastmod></url>`).join('\n') +
  '\n</urlset>\n';
writeFileSync(join(site, 'sitemap.xml'), xml);
console.log(`sitemap: ${pages.length} pages`);
