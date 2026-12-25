// Puts the example sites of the repository onto the documentation site, live:
// each Project under ../examples is built with yamldom and copied to
// dist/examples/<name>/.
//
// An example is written to be served from the top of its own site, so its
// links start with "/". Here it sits in a subfolder, so those links are
// rewritten to point into that folder. This is done to the copy only; the
// example and what yamldom builds from it are untouched. Links that a script
// puts together at run time are not rewritten.
//
// Run after `astro build`.

import { execFileSync } from 'node:child_process';
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const source = join(here, '..', '..', 'examples');
const site = join(here, '..', 'dist');
const yamldom = process.env.YAMLDOM || 'yamldom';
const base = '/yaml-dom'; // the same as `base` in astro.config.mjs

if (!existsSync(site)) {
  console.error('live-examples: dist/ does not exist. Run `astro build` first.');
  process.exit(1);
}

const rooted = /^\/(?!\/)/;
const attribute = /(\s(?:href|src|action|poster|srcset|content|data-[\w-]+)=")([^"]*)"/g;

function rewriteHTML(html, prefix) {
  return html.replace(attribute, (whole, start, value) => {
    // A value may hold several addresses separated by spaces.
    const parts = value.split(/(\s+)/).map((part) => (rooted.test(part) ? prefix + part : part));
    return start + parts.join('') + '"';
  });
}

function rewriteCSS(css, prefix) {
  return css.replace(/url\((["']?)\/(?!\/)/g, `url($1${prefix}/`);
}

function walk(dir, visit) {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) walk(full, visit);
    else visit(full);
  }
}

let count = 0;
for (const name of readdirSync(source).sort()) {
  const project = join(source, name);
  if (!existsSync(join(project, 'index.yaml'))) continue;
  const short = name.replace(/-prototype$/, '');
  try {
    execFileSync(yamldom, ['build', '--release', project], { stdio: ['ignore', 'ignore', 'pipe'], env: { ...process.env, NO_COLOR: '1' } });
  } catch (error) {
    console.error(`live-examples: ${name} does not build:\n${error.stderr || error.message}`);
    process.exit(1);
  }
  const out = join(site, 'examples', short);
  mkdirSync(out, { recursive: true });
  cpSync(join(project, 'dist'), out, { recursive: true });
  const prefix = `${base}/examples/${short}`;
  walk(out, (file) => {
    if (file.endsWith('.html')) writeFileSync(file, rewriteHTML(readFileSync(file, 'utf8'), prefix));
    else if (file.endsWith('.css')) writeFileSync(file, rewriteCSS(readFileSync(file, 'utf8'), prefix));
  });
  // The preview picture shown on the Examples page.
  const preview = join(project, 'assets', 'preview.png');
  if (existsSync(preview)) cpSync(preview, join(site, 'examples', `${short}.png`));
  count++;
}
console.log(`live-examples: ${count} example sites copied to dist/examples/`);
