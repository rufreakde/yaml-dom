// Lets a documentation page show a real example instead of typed text.
//
// The examples are the Projects under website/examples. scripts/examples.mjs
// builds each with yamldom and records its files and what came out. A page
// refers to them with a line of its own:
//
//   @file <example> <path>      a source file, e.g.  @file loop index.yaml
//   @output <example> [path]    a built file; index.html when no path is given
//   @problems <example>         what yamldom prints for an example that fails
//   @usage                      the usage text of the yamldom command
//
// A line that names an example or a file that does not exist stops the build:
// a page cannot show something that is not there.
//
// A fenced block with the language `problem` is coloured like the compiler's
// own output; it is for output copied from the Problem catalogue.

import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { problemHTML, escape } from './problem.mjs';

const generated = join(process.cwd(), 'src', 'generated');
const directive = /^@(file|output|problems|usage)(?:[ \t]+(\S+))?(?:[ \t]+(\S+))?$/;

function load() {
  const path = join(generated, 'examples.json');
  if (!existsSync(path)) throw new Error('examples: src/generated/examples.json is missing. Run `npm run generate` first.');
  return JSON.parse(readFileSync(path, 'utf8'));
}

function langOf(name) {
  if (name.endsWith('.html')) return 'html';
  if (name.endsWith('.css')) return 'css';
  if (name.endsWith('.scss')) return 'scss';
  if (name.endsWith('.js')) return 'js';
  if (name.endsWith('.ts')) return 'ts';
  if (name.endsWith('.yaml')) return 'yaml';
  return 'text';
}

// A file shown with its name over the code.
function file(name, code) {
  return [
    { type: 'html', value: `<div class="file"><span class="name">${escape(name)}</span>` },
    { type: 'code', lang: langOf(name), value: code.replace(/\n+$/, '') },
    { type: 'html', value: '</div>' },
  ];
}

export default function examples() {
  return (tree, vfile) => {
    let data;
    const where = vfile.path ?? 'a page';
    const need = (name) => {
      data ??= load();
      const example = data[name];
      if (!example) throw new Error(`${where}: there is no example named "${name}" under website/examples`);
      return example;
    };
    const expand = (kind, a, b) => {
      if (kind === 'usage') {
        return [{ type: 'code', lang: 'text', value: readFileSync(join(generated, 'usage.txt'), 'utf8').trimEnd() }];
      }
      if (!a) throw new Error(`${where}: @${kind} needs the name of an example`);
      const example = need(a);
      if (kind === 'file') {
        if (!b || example.files[b] === undefined) throw new Error(`${where}: the example "${a}" has no file "${b}"`);
        return file(b, example.files[b]);
      }
      if (kind === 'output') {
        const path = b ?? 'index.html';
        if (!example.dist || example.dist[path] === undefined) {
          throw new Error(`${where}: the example "${a}" did not build a file "${path}"${example.problems ? ' (it is an example that fails; use @problems)' : ''}`);
        }
        return file('dist/' + path, example.dist[path]);
      }
      if (!example.problems) throw new Error(`${where}: the example "${a}" has no Problems; only a folder ending in -broken does`);
      return [{ type: 'html', value: problemHTML(example.problems) }];
    };

    const walk = (node) => {
      if (!node.children) return;
      const out = [];
      for (const child of node.children) {
        if (child.type === 'paragraph' && child.children.length === 1 && child.children[0].type === 'text') {
          // Several directives may follow each other on consecutive lines.
          const lines = child.children[0].value.split('\n');
          if (lines.every((line) => directive.test(line.trim()))) {
            for (const line of lines) {
              const [, kind, a, b] = line.trim().match(directive);
              out.push(...expand(kind, a, b));
            }
            continue;
          }
        }
        if (child.type === 'code' && child.lang === 'problem') {
          out.push({ type: 'html', value: problemHTML(child.value) });
          continue;
        }
        walk(child);
        out.push(child);
      }
      node.children = out;
    };
    walk(tree);
  };
}
