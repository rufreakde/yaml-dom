# The documentation site

Published at https://rufreakde.github.io/yaml-dom/ by `.github/workflows/docs.yml`. It is an Astro site that looks like an editor. `docs/adr/0007` says why it is not built with yamldom itself.

```
npm ci
npm run build      # builds the examples, generates pages, builds the site, indexes it for search
npm run preview    # serves the built site; open /yaml-dom/
```

`npm run build` needs `yamldom` on the PATH (or its path in `YAMLDOM`) and Go.

## Where things are

| Path | What |
|---|---|
| `src/content/docs/<part>/…md` | The pages. The parts are `start`, `guides`, `reference`, `problems`, `background`. |
| `examples/<name>/` | Real yamldom Projects that pages show. |
| `scripts/examples.mjs` | Builds every example with yamldom and records files and output. |
| `../tools/docsgen` | Writes the pages made from the compiler's data: Elements, Problems, decisions, glossary. Not committed. |
| `src/layouts/Shell.astro`, `src/styles/site.css` | The editor look. |
| `src/lib/panes.mjs`, `src/lib/examples.mjs` | What a page can do beyond Markdown (below). |

## Writing a page

A page is a Markdown file with this front matter:

```yaml
---
title: Loop over data          # shown as the page's headline and in the sidebar
summary: One sentence saying what the page is for.
order: 3                       # position within its part
group: Keywords                # optional: a sub-heading in the sidebar shared by pages of one kind
pane: Result                   # optional: the label of the right-hand pane
tags: [keyword]                # optional: small tags beside the title
---
```

- **Do not write the title or the summary again in the text.** The layout prints both. Start the text with a `##` section or a paragraph.
- **Sections are `##`.** A section that is about one key is written with the key in code, alone: ``## `$key` ``. It is then shown as that key.
- **Two panes.** A line `<!-- pane -->` on its own splits the page: what is above is the explanation on the left, what is below is the result on the right. Use it for reference pages, where source and result belong side by side. Leave it out for prose such as a tutorial: the page is then one wide pane.
- **Links between pages are relative and end in a slash**: from `reference/keywords/each.md` to the page `reference/values.md` write `../../values/`.
- **The sidebar shows page titles**, never file names.

## Showing examples

Examples are never typed into a page. They are Projects under `examples/`, and a page pulls in their files and what yamldom made of them. Each of these is a line of its own:

```
@file <example> <path>      a source file:  @file loop index.yaml
@output <example> [path]    a built file, index.html if no path is given:  @output loop  /  @output loop styles.css
@problems <example>         what yamldom prints for an example that fails
@usage                      the usage text of the command
```

- A folder whose name ends in `-broken` **must fail** to build; its Problems are recorded. Every other folder **must build**. Otherwise the site's build fails.
- `@output` shows the page as `yamldom build --release` writes it, with the body laid out on separate lines for reading.
- Naming an example or file that does not exist fails the build.
- Keep examples small: an `index.yaml`, one or two Components, a little data. Give every example its own folder; do not share one between pages unless they show the same thing.
- A fenced block with the language `problem` is coloured like compiler output. Use it only for output copied from the compiler, never for invented output.
- Short fragments inside a sentence or a table may be plain inline code or a small fenced `yaml` block, when they are not presented as a complete, working file.

## Words

Use the words of `GLOSSARY.md`, capitalised as there: Project, Index, Page, Component, Feature, Element, Spec, Input, Slot, State, Data file, Query file, Package, Pin, Problem, Help, Standard library. Write plainly, for someone who knows HTML but has never seen yamldom. Say what something does before how it is written. No marketing words.
