// Publishes the documentation as plain text for AI assistants, following the
// llms.txt convention:
//
//   dist/llms.txt        a short index: every page with its one-line summary
//   dist/llms-full.txt   the pages themselves in one file, examples included
//
// The Element reference is left out of the full file: it is long, and
// `yamldom describe element <name>` answers the same question for one Element.
//
// Run after `astro build`.

import { existsSync, readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const docs = join(here, '..', 'src', 'content', 'docs');
const site = join(here, '..', 'dist');
const origin = 'https://rufreakde.github.io/yaml-dom';
const examples = JSON.parse(readFileSync(join(here, '..', 'src', 'generated', 'examples.json'), 'utf8'));
const usage = readFileSync(join(here, '..', 'src', 'generated', 'usage.txt'), 'utf8').trimEnd();

const parts = [
  ['start', 'Start'],
  ['guides', 'Guides'],
  ['reference', 'Reference'],
  ['problems', 'Problems'],
  ['background', 'Background'],
];

function files(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name);
    if (statSync(full).isDirectory()) files(full, out);
    else if (name.endsWith('.md')) out.push(full);
  }
  return out;
}

function langOf(name) {
  const ext = name.split('.').pop();
  return { yaml: 'yaml', html: 'html', css: 'css', scss: 'scss', js: 'js', ts: 'ts' }[ext] ?? 'text';
}

// The same lines a page uses to show an example, turned into plain fenced code.
function expand(body) {
  const fence = (lang, name, code) => (name ? `\`${name}\`:\n\n` : '') + '```' + lang + '\n' + code.replace(/\n+$/, '') + '\n```';
  return body
    .split('\n')
    .map((line) => {
      const m = line.trim().match(/^@(file|output|problems|usage)(?:[ \t]+(\S+))?(?:[ \t]+(\S+))?$/);
      if (!m) return line;
      const [, kind, a, b] = m;
      if (kind === 'usage') return fence('text', '', usage);
      const example = examples[a];
      if (!example) return line;
      if (kind === 'file') return fence(langOf(b), b, example.files[b] ?? '');
      if (kind === 'output') return fence(langOf(b ?? 'index.html'), 'dist/' + (b ?? 'index.html'), example.dist?.[b ?? 'index.html'] ?? '');
      return fence('text', '', example.problems ?? '');
    })
    .join('\n')
    .replace(/^<!--\s*pane\s*-->\n?/gm, '')
    .replace(/^```+problem$/gm, '```text');
}

const pages = files(docs).map((full) => {
  const text = readFileSync(full, 'utf8').replaceAll('\r\n', '\n');
  const m = text.match(/^---\n([\s\S]*?)\n---\n?([\s\S]*)$/);
  const front = m ? m[1] : '';
  const field = (name) => {
    const f = front.match(new RegExp(`^${name}:\\s*(.*)$`, 'm'));
    if (!f) return '';
    const value = f[1].trim();
    try {
      return value.startsWith('"') ? JSON.parse(value) : value;
    } catch {
      return value.replace(/^"|"$/g, '');
    }
  };
  const id = relative(docs, full).replaceAll('\\', '/').replace(/\.md$/, '');
  return { id, part: id.split('/')[0], title: field('title'), summary: field('summary'), order: Number(field('order') || 100), body: m ? m[2] : text };
});
pages.sort((a, b) => a.order - b.order || a.title.localeCompare(b.title));

let index = `# yamldom

> yamldom is a YAML format that compiles to HTML5. A Project is a folder of plain YAML files: Components hold the HTML Elements, Features arrange Components, and the Index and Pages list what each page shows. One program, \`yamldom\`, builds it into static HTML and reports every mistake with the exact place and the fix.

Working in a Project, ask the program before reading files: \`yamldom describe\` lists what the Project holds, \`yamldom describe <name>\` a Component's Inputs and Slots or a Data file's fields, \`yamldom check --json\` every Problem as data with the text that fixes it. \`yamldom skill\` prints a short guide for an AI assistant.

The whole documentation in one file: ${origin}/llms-full.txt
`;
let full = `# yamldom documentation\n\nSource: ${origin}/\n`;

for (const [id, title] of parts) {
  const list = pages.filter((p) => p.part === id);
  if (list.length === 0) continue;
  index += `\n## ${title}\n\n`;
  for (const p of list) {
    index += `- [${p.title}](${origin}/${p.id}/)${p.summary ? ': ' + p.summary : ''}\n`;
    if (p.id.startsWith('reference/elements/')) continue;
    full += `\n\n---\n\n# ${p.title}\n\n${p.summary ? p.summary + '\n\n' : ''}${expand(p.body).trim()}\n`;
  }
}

if (!existsSync(site)) {
  console.error('llms: dist/ does not exist. Run `astro build` first.');
  process.exit(1);
}
writeFileSync(join(site, 'llms.txt'), index);
writeFileSync(join(site, 'llms-full.txt'), full);
console.log(`llms: llms.txt (${pages.length} pages listed) and llms-full.txt (${Math.round(full.length / 1024)} KB)`);
