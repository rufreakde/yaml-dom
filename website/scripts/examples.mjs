// Builds every example Project under website/examples with the real yamldom
// and records what it produced, so the documentation can only show what is
// true. A page that shows an example shows its files and this result.
//
// - A folder whose name ends in "-broken" must fail: its Problems are recorded.
// - Every other folder must build: its page is recorded.
//
// If an example does not behave as its name says, this script fails and so
// does the build of the site.
//
// The yamldom program comes from the PATH, or from the YAMLDOM variable.

import { execFileSync } from 'node:child_process';
import { mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..', 'examples');
const out = join(here, '..', 'src', 'generated', 'examples.json');
const yamldom = process.env.YAMLDOM || 'yamldom';

// sources reads every file below dir as text, by its path from dir. The dist
// folder of a Project is left out unless it is what is being read.
function sources(dir, base = dir) {
  const files = {};
  for (const name of readdirSync(dir).sort()) {
    const full = join(dir, name);
    if (name.startsWith('.') || (name === 'dist' && dir === base && !base.endsWith('dist'))) continue;
    if (statSync(full).isDirectory()) Object.assign(files, sources(full, base));
    else if (!/\.(png|jpe?g|gif|webp|ico|woff2?|ttf|otf|sqlite|db)$/i.test(name)) files[relative(base, full).replaceAll('\\', '/')] = readFileSync(full, 'utf8').replaceAll('\r\n', '\n');
  }
  return files;
}

function run(args) {
  try {
    const stdout = execFileSync(yamldom, args, { encoding: 'utf8', env: { ...process.env, NO_COLOR: '1' }, stdio: ['ignore', 'pipe', 'pipe'] });
    return { ok: true, stdout, stderr: '' };
  } catch (error) {
    if (error.code === 'ENOENT') {
      console.error(`examples: the program "${yamldom}" was not found. Install yamldom or set YAMLDOM to its path.`);
      process.exit(1);
    }
    return { ok: false, stdout: String(error.stdout || ''), stderr: String(error.stderr || '') };
  }
}

// layout puts the page's body on separate lines so it can be read. yamldom
// itself writes the body without added whitespace, because whitespace in a
// body is significant; only the display is changed here.
function layout(html) {
  const body = (html.match(/<body[^>]*>[\s\S]*<\/body>/) || [html])[0];
  const tokens = body.split(/(<[^>]+>)/).filter((t) => t !== '');
  const lines = [];
  let depth = 0;
  for (let i = 0; i < tokens.length; i++) {
    const t = tokens[i];
    const isClose = /^<\//.test(t);
    const isOpen = /^<[a-zA-Z]/.test(t) && !/\/>$/.test(t) && !/^<(img|br|hr|input|meta|link|source|track|wbr|area|base|col|embed)\b/i.test(t);
    // <h2>text</h2> stays on one line.
    if (isOpen && i + 2 < tokens.length && !tokens[i + 1].startsWith('<') && tokens[i + 2].startsWith('</')) {
      lines.push('  '.repeat(depth) + t + tokens[i + 1] + tokens[i + 2]);
      i += 2;
      continue;
    }
    if (isClose) depth = Math.max(0, depth - 1);
    if (t.trim() !== '') lines.push('  '.repeat(depth) + t.trim());
    if (isOpen) depth++;
  }
  return lines.join('\n');
}

const examples = {};
let failed = false;
for (const name of readdirSync(root).sort()) {
  const dir = join(root, name);
  if (!statSync(dir).isDirectory()) continue;
  const example = { files: sources(dir) };
  if (name.endsWith('-broken')) {
    const result = run(['check', dir]);
    if (result.ok) {
      console.error(`examples: ${name} is meant to fail, but it has no Problems`);
      failed = true;
    }
    example.problems = result.stderr.trim().split('\n').filter((line, i, all) => i < all.length - 1 || !/^\d+ (error|warning)/.test(line)).join('\n').trim();
  } else {
    const result = run(['build', '--release', dir]);
    if (!result.ok) {
      console.error(`examples: ${name} does not build:\n${result.stderr}`);
      failed = true;
    } else {
      // Everything the build wrote that is text and of a readable size.
      example.dist = {};
      const built = sources(join(dir, 'dist'));
      for (const [path, text] of Object.entries(built)) {
        if (/\.html$/.test(path)) example.dist[path] = layout(text);
        else if (/\.(css|js|txt)$/.test(path) && text.length < 20000) example.dist[path] = text.trimEnd();
      }
      example.output = example.dist['index.html'] ?? '';
    }
  }
  examples[name] = example;
}
if (failed) process.exit(1);
mkdirSync(dirname(out), { recursive: true });
writeFileSync(out, JSON.stringify(examples, null, 2));
console.log(`examples: ${Object.keys(examples).length} built with ${yamldom}`);
