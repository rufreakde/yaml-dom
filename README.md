# yamldom

**Write web pages as YAML. Get plain HTML5.**

yamldom is an authoring format and a compiler. You describe a site as small YAML files with one job each; `yamldom build` turns them into static HTML, one scoped stylesheet and your scripts. Nothing of yamldom runs in the browser.

```yaml
# index.yaml
$import:
  hero: components/hero.comp.yaml
  productGrid: features/productGrid.feature.yaml
  products: data/products.query.yaml

$head:
  title: Fjord Goods
  lang: en

$body:
  - hero:
      title: Simple things for the home
  - productGrid:
      products: ${products}
```

```yaml
# components/hero.comp.yaml
$style: styles/hero.scss
$inputs:
  title: string
$root:
  section:
    class: hero
    $content:
      - h1: ${title}
      - $slot: actions
```

> **Status: early.** The format and the compiler work and are tested, and four example sites build with them. Versions are `0.x`: the format can still change. See [What is not there yet](#what-is-not-there-yet).

**Documentation: https://rufreakde.github.io/yaml-dom/**

## Why

- **Readable.** A page file is an outline of the page: which parts, in which order, with which data. The markup lives one layer down.
- **Strict layers.** Elements only in Components. Components never use other Components; they leave named Slots. Features compose Components. The Index and Pages compose both. A shortcut across layers is a build error, so a project stays navigable as it grows.
- **Checked HTML.** Every element, attribute, value and nesting is checked against a Spec, and the HTML Specs are themselves tested against the index of the WHATWG HTML standard. A misspelled attribute or a `div` inside a `p` fails the build with a file and a line, where a browser would stay silent.
- **No global styles.** Each Component owns one stylesheet, scoped to it by the compiler, so `img { … }` in one Component can never reach another. Design tokens are the only document-wide styling.
- **Build-time only.** Inputs, loops, conditions and shared state are resolved when you build. The output is static HTML you can host anywhere.
- **Round trip.** HTML built by yamldom can be turned back into its source outline, and plain HTML can be imported as a starting point.

## Install

Download a binary for your system from the [releases page](https://github.com/rufreakde/yaml-dom/releases), or, with [Go](https://go.dev/dl/) 1.26 or newer:

```
go install github.com/rufreakde/yaml-dom/cmd/yamldom@latest
```

That puts `yamldom` in your Go bin folder (`go env GOPATH`/bin), which must be on your `PATH`. From a clone of this repository, `go install ./cmd/yamldom` does the same for your working copy.

Optional tools, used only if a project asks for them: `sass` for `.scss` stylesheets, `esbuild` for `.ts` scripts, `git` for remote Packages.

## Quick start

```
yamldom init my-site
cd my-site
yamldom watch
```

Open `http://localhost:8000`. Edit `index.yaml` or `components/hello.comp.yaml` and the page reloads. A mistake is printed with its file and line, and the last good build stays up.

## Commands

| Command | What it does |
|---|---|
| `yamldom init [dir]` | Writes a new Project with every default spelled out |
| `yamldom init <git-url[@version]> [dir]` | Copies an existing Project as a starting point |
| `yamldom build [--release] [dir]` | Compiles into `dist/`. `--release` leaves out the metadata used for the round trip |
| `yamldom watch [--port N] [dir ...]` | Serves `dist/`, rebuilds on every change and reloads the browser. Give several Projects to watch them all, one port each: a folder stands for the Projects directly inside it, and `dir/...` for every Project below it |
| `yamldom watch --direct …` | The same, without writing a `dist/` folder into the Project |
| `yamldom check [dir]` | Validates everything and writes nothing |
| `yamldom version` | Prints the version |
| `yamldom import <file.html> [dir]` | Turns HTML into yamldom |
| `yamldom lsp` | Serves an editor: Problems, completion, hover, go to definition |
| `yamldom describe [name]` | Says what the Project holds, or what a Component, Feature or Data file takes |
| `yamldom create <kind> <name>` | Writes a new component, feature, page or data file in its folder |
| `yamldom skill [--install]` | Prints or installs the skill that teaches an AI assistant yamldom |

## Error messages

yamldom reports every mistake it finds in one run, points at the exact characters, and always shows how to fix it:

```
error: there is no value named `prodcut` here
  --> index.yaml:9:21
   |
 9 |           title: "${prodcut.name} from ${product.brand}"
   |                     ^^^^^^^ unknown name
   |
help: these values can be read here. Did you mean `product`?
   |   product   map with brand, id, name, price
   |   products  list of 2 items
   |
 9 |           title: "${product.name} from ${product.brand}"
```

Names from your data are listed with a sample value, and anything that sounds like a credential is shown as `******`. The rules are in [Reading a Problem](https://rufreakde.github.io/yaml-dom/problems/reading-a-problem/).

## AI friendliness

yamldom is meant to be easy for an AI assistant to work in. The layout is fixed, so there is nothing to discover, and the program answers questions and corrects mistakes itself.

| What | Command |
|---|---|
| **Ask what the Project holds** instead of reading every file | `yamldom describe` |
| **Ask about one thing**: a Component's Inputs and Slots, a Data file's fields with sample values | `yamldom describe card` |
| **Look up an Element**'s attributes | `yamldom describe element img` |
| **Create a correct file** in the right folder | `yamldom create component card title:string price:number` |
| **Get every mistake as data**, with the text that fixes it | `yamldom check --json` |
| **Teach the assistant** yamldom in a few hundred words | `yamldom skill --install` |

The loop an assistant runs is: describe, create or edit, `check --json`, apply the fix, repeat until `"ok": true`.

```json
{
  "kind": "unknown-name",
  "message": "there is no value named `prodcut` here",
  "file": "index.yaml", "line": 11, "column": 20, "length": 7,
  "help": "these values can be read here. Did you mean `product`?",
  "replace": "product"
}
```

- **The skill** is written into every new Project by `yamldom init`, at `.claude/skills/yamldom/SKILL.md`, where Claude Code picks it up on its own. It is kept short on purpose; the commands above are its reference.
- **The documentation as plain text**: [llms.txt](https://rufreakde.github.io/yaml-dom/llms.txt) lists every page, [llms-full.txt](https://rufreakde.github.io/yaml-dom/llms-full.txt) is all of it in one file.

More in the guide [Work with an AI assistant](https://rufreakde.github.io/yaml-dom/guides/ai/).

## Editor support

`yamldom lsp` is a language server built into the compiler. It gives an editor:

- **Problems as you type**, with the same messages and fixes as a build, and a one-click fix where there is one.
- **Completion** of keywords, Components, Inputs, Slots, Elements and attributes, and of data names inside `${…}`, each with a sample of its value.
- **Hover** that shows what a `${…}` will actually say.
- **Go to definition** from a use to its Component, from an Input to its declaration.

It never goes online, runs a command or writes a file while serving an editor.

**VS Code**: download `yamldom-vscode-<version>.vsix` from the [releases](https://github.com/rufreakde/yaml-dom/releases) and install it:

```
code --install-extension yamldom-vscode-<version>.vsix
```

The extension is a thin wrapper that starts the `yamldom` on your PATH, so install yamldom first. Its source is in [editors/vscode](editors/vscode).

**Other editors**: any editor with a Language Server Protocol client can start the server. In Neovim:

```lua
vim.api.nvim_create_autocmd("FileType", {
  pattern = "yaml",
  callback = function(args)
    local root = vim.fs.root(args.buf, "index.yaml")
    if root then
      vim.lsp.start({ name = "yamldom", cmd = { "yamldom", "lsp" }, root_dir = root })
    end
  end,
})
```

## How a project is laid out

```
index.yaml              the home page, plus what every page shares
yamldom.config.yaml     depth limit, name mapping, preprocessor commands
components/             *.comp.yaml     Elements and Slots
features/               *.feature.yaml  Components and Features
pages/                  *.page.yaml     further pages; one file can produce many
data/                   *.data.yaml     plain values
                        *.query.yaml    rows from a local SQLite database
specs/                  *.spec.yaml     definitions of custom elements
styles/  scripts/       one stylesheet per Component; CSS, SCSS, JS, TS
assets/                 copied to dist/ as they are
```

The suffix says what a file is and the folder says where to find it; the compiler enforces both.

A few things you will meet in the first hour:

- **Reserved keywords start with `$`** (`$import`, `$inputs`, `$root`, `$content`, `$slot`, `$slots`, `$if`, `$each`, `$state`, `$head`, `$body`). Everything else is yours.
- **`${name}`** inserts an Input, a loop item, imported data, or `${state.name}`. A value that is exactly one `${…}` keeps its type, so lists and numbers pass through.
- **`$if` tests whether a value is present, or whether two values are equal** (`==`, `!=`). `${list.length}` counts a list. That is all: no other comparisons, no `and`/`or`, no arithmetic, no formatting. Anything that needs more comes from the data, ready made.
- **Inline SVG and MathML** are two packages you switch on in the config (`stdlib: [html5, svg, mathml]`), written with their own element names and camelCase attributes (`viewBox`, `strokeWidth`).
- **`reset: true`** in the Index's `$head` gives every page a small fixed baseline (no body margin, border-box sizing). It is the only global styling besides Design tokens and fonts.
- **Missing is a value.** An optional Input that is not passed, a field a data row does not have, or a SQL `NULL` simply skips the attribute or the `$if` branch that uses it.
- **Packages** are folders with an `exports.yaml`, imported as `ui: ../uikit` or `ui: https://…/uikit@v1.2.0` and used as `ui.button`. A remote import is pinned by a hash that `build` writes onto the import line. There is no lock file.

The full format is described in the [documentation](https://rufreakde.github.io/yaml-dom/), which is the only description of it. The vocabulary is in [GLOSSARY.md](GLOSSARY.md), and the reasoning behind the less obvious decisions in [docs/adr/](docs/adr/).

## Examples

Each example is a complete site with invented content and a README that records what the format handled well and where it struggled.

| Example | What it shows |
|---|---|
| [shop-prototype](examples/shop-prototype/) | A small shop: pages, a looped product page, data from SQLite, SCSS |
| [deals-prototype](examples/deals-prototype/) | A busy deals page: filter sidebar, live search, countdowns, 16 generated pages |
| [video-prototype](examples/video-prototype/) | A video site: home grid and a watch page per video |
| [manga-prototype](examples/manga-prototype/) | A reading site: home, a page per title, a chapter reader |

Watch them all at once, either way:

```
yamldom watch examples
yamldom watch ./examples/...
```

## Previews

The home page of each example, exactly as `yamldom build` produces it. Click a name to open its picture.

<details open>
<summary><strong>shop-prototype</strong> · a small shop</summary>

[![The shop example's home page](examples/shop-prototype/assets/preview.png)](examples/shop-prototype/)

</details>

<details>
<summary><strong>deals-prototype</strong> · a deals page with filters</summary>

[![The deals example's home page](examples/deals-prototype/assets/preview.png)](examples/deals-prototype/)

</details>

<details>
<summary><strong>video-prototype</strong> · a video site</summary>

[![The video example's home page](examples/video-prototype/assets/preview.png)](examples/video-prototype/)

</details>

<details>
<summary><strong>manga-prototype</strong> · a reading site</summary>

[![The manga example's home page](examples/manga-prototype/assets/preview.png)](examples/manga-prototype/)

</details>

## What is not there yet

- **Nesting rules for SVG and MathML.** The compiler checks that each SVG and MathML element and attribute exists and has the right kind of value, but not which element may contain which.
- **Verified SVG and MathML Specs.** The HTML Specs are tested against the standard's index. The SVG and MathML Specs were written from knowledge of those standards; expect a missing or wrong attribute here and there, each a one-line fix in a YAML file.
- **Things left out on purpose:** comparisons other than equality, `and`/`or` and arithmetic in `$if`, value formatting, raw HTML injection, global stylesheets, and state that changes in the browser.

## Contributing

Issues and pull requests are welcome. Good first contributions:

- Correct a Spec in `internal/stdlib/`. These are plain YAML and need no Go. For HTML, `go run ./tools/whatwgindex > internal/stdlib/html5/whatwg-index.json` refreshes the snapshot of the standard, and `go test ./...` then lists what changed.
- Report markup the compiler wrongly rejects or wrongly accepts, with the smallest example that shows it.
- Add an example site and write down where the format got in your way.

Before you send a change:

```
gofmt -l internal cmd
go vet ./...
go test ./...
```

A change to the format belongs in the documentation (`website/src/content/docs/`) in the same pull request, and a decision that is hard to reverse, surprising, and the result of a real trade-off gets a short record in `docs/adr/`.

The code is in four packages: `internal/compiler` (loading, expansion, checks, output), `internal/importer` (HTML to yamldom), `internal/watch` (the development server) and `internal/stdlib` (the embedded Specs). The tests in each are the best description of the behaviour: every one writes a tiny project and states what must come out.

## Licence

[MIT](LICENSE).
