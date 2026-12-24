# yamldom specification

Status: draft 0.1. Vocabulary is defined in [GLOSSARY.md](GLOSSARY.md); the reasoning behind the less obvious choices is in [docs/adr/](docs/adr/).

## 1. Goals

- A declarative, human-readable YAML authoring format that is feature complete to HTML5.
- A standardized file and folder structure, so every Project is navigable the same way.
- Two transpilers: yamldom → html5 and html5 → yamldom.
- Build-time only. yamldom emits no runtime and no JavaScript of its own.
- Round trips guarantee DOM equivalence, not identical bytes.
- Every file is plain YAML. No dialect, no custom parser.

## 2. Layers

| File | May contain | May not contain |
|---|---|---|
| `*.spec.yaml` | The definition of one Element | Markup |
| `*.comp.yaml` | Elements, Slots | Components, Features |
| `*.feature.yaml` | Components, Features, Slots | Elements, Component definitions |
| `index.yaml` | Components, Features | Elements |
| `*.page.yaml` | Components, Features | Elements, `$state`, Design tokens |
| `*.data.yaml` | Plain values | Reserved keywords |
| `*.query.yaml` | `$db` and `$query` | Anything else |
| `exports.yaml` | One `$export` map | Anything else |

Violating a "may not contain" cell is a build error.

## 3. Project layout

```
index.yaml              the single Index
yamldom.config.yaml     compiler configuration
exports.yaml            optional; makes the Project a Package
specs/                  *.spec.yaml
components/             *.comp.yaml
features/               *.feature.yaml
pages/                  *.page.yaml
data/                   *.data.yaml, *.query.yaml and the databases they read
scripts/                JavaScript, TypeScript and similar
styles/                 CSS, SCSS and similar
assets/                 images, fonts, other static files
dist/                   build output
```

Rules:

- A Project has exactly one `index.yaml` and one config file. It produces one Document for the Index and one for each Page (section 9.1).
- One definition per file. Subfolders inside the standard folders are allowed for grouping.
- A file whose suffix does not match its folder is a build error.
- The Index and every `*.page.yaml` in `pages/` are the starting points of a build. Every other file enters the build only by being imported. The compiler also walks the folder tree as a check, and fails on a second `index.yaml`, a misplaced file, or nesting deeper than the depth limit. A `.yaml` file nothing imports is a warning; files in `scripts/`, `styles/` and `assets/` are opaque and never warned about.
- The depth limit is 10, set in the config file and overridden by the `YAML_DOM_PROJ_DEPTH` environment variable.
- `dist/` is excluded from the walk.

## 4. Naming

- Reserved keywords are lowercase with a `$` prefix.
- Every other name (Elements, attributes, Components, Features, Inputs, Slots, State entries, import names) is camelCase.
- Element and attribute names are translated to their HTML spelling by the name mapping in the config file. The mapping must be one-to-one; the compiler rejects one that is not.

## 5. Reserved keywords

| Keyword | Where | Meaning |
|---|---|---|
| `$import` | index, feature, comp | Map of name → source |
| `$export` | exports | Map of published name → file |
| `$state` | index | Build-time values readable across the Project |
| `$head` | index | Document metadata; a Reserved root |
| `$body` | index | Document body; a Reserved root |
| `$inputs` | comp, feature | Declared Inputs |
| `$root` | comp | The single root Element |
| `$style` | comp | The Component's stylesheet |
| `$script` | comp, feature | The Component's or Feature's script |
| `$content` | comp, feature, index, spec | What is inside an Element, Feature or `$body`; in a Spec, the content model |
| `$slot` | comp, feature | Marks a named opening |
| `$slots` | feature, index | Fills the Slots of a Component or Feature |
| `$id` | feature, index | Sets the Component id of a use explicitly |
| `$if`, `$else` | comp, feature, index | Build-time condition |
| `$each`, `$key` | comp, feature, index | Build-time loop |
| `$db`, `$query` | query | The SQLite database and the `SELECT` whose rows are the data |
| `$path` | page | Output location of each Document a looped Page produces |
| `$comment` | comp | Emits an HTML comment |
| `$name`, `$void`, `$attributes` | spec | Element definition |

A Page file accepts every keyword the Index does except `$state`. A key starting with `$` that is not in this table is a build error.

## 6. Values and interpolation

- `${name}` inserts an Input. `${state.name}` inserts a State entry. Dotted paths reach into maps: `${plan.name}`.
- A value that consists of exactly one `${…}` keeps its type: `links: ${state.nav}` passes the list, `count: ${state.cartCount}` the number.
- `${…}` inside longer text always becomes text: `class: card card--${variant}`.
- A field absent from a data item or map passes on as a missing value: `badge: ${product.badge}` passes nothing when the product has no badge. A field that no item has at all is still a missing value, but is reported as a warning, since it is usually a typo (section 15.2). A name that does not exist at all (an undeclared Input, an unknown State entry or import) is a build error.
- `${list.length}` is the number of items in a list. It is the only thing that can be computed from a value.
- `$${` writes a literal `${`.
- Every value inserted into the output is HTML-escaped. There is no way to inject raw HTML.
- Text is emitted exactly as written. The compiler never adds whitespace between sibling items; a space between two inline Elements must be written.
- YAML comments are never emitted.

YAML note: `${…}` needs no quoting in block style (`title: ${title}`), but must be quoted inside a flow collection, where braces are syntax: `{ title: "${title}" }`.

## 7. Component files

```yaml
# components/card.comp.yaml
$style: styles/card.scss
$script: scripts/card.ts
$inputs:
  title: string
  variant: { enum: [plain, featured], default: plain }
$root:
  section:
    class: card
    $content:
      - h2: ${title}
      - div:
          class: actions
          $content:
            - $slot: actions
```

- `$root` holds exactly one Element.
- `$style`, `$script` and `$inputs` are optional.
- A Component needs `$import` only to use a custom Spec.

### 7.1 Element forms

An Element's value is one of:

```yaml
- h1: Hello                 # a string: text only
- ul:                       # a list: content only
    - li: One
    - li: Two
- a:                        # a map: attributes plus $content
    href: /pricing
    $content:
      - Read more
```

Items in a content list are strings, Elements, `$slot`, `$comment`, `$if` or `$each`.

An attribute is left out when its value is `false` or missing, written bare when `true` (`required`), and written normally otherwise, including empty text (`alt=""`).

```yaml
a:
  href: ${href}
  ariaCurrent: ${current}     # omitted unless the caller passes a value
```

### 7.2 Inputs

```yaml
$inputs:
  title: string
  count: { type: number, default: 0 }
  size: { enum: [small, large] }
  badge: { type: string, optional: true }
```

Types: `string`, `number`, `boolean`, `list`, `map`, `enum`. An Input is required unless it has a `default` or is marked `optional`; an optional Input that is not passed is missing. Passing an undeclared Input, omitting a required one, or passing the wrong type is a build error.

### 7.3 Control flow

```yaml
- $if: ${badge}
  $content:
    - span: ${badge}
  $else:
    - span: Classic

- $each: plan in ${plans}
  $key: plan.slug
  $content:
    - li: ${plan.name}
```

`$if` has two forms:

- **A value on its own** is tested for presence: `false`, empty text, an empty list and a missing value count as absent.
- **Two values joined by `==` or `!=`** are compared as text. Either side is a `${…}` or a literal, with optional quotes:

  ```yaml
  - $each: video in ${videos}
    $key: video.slug
    $content:
      - $if: ${video.channel} == ${channel.slug}
        $content:
          - videoCard:
              title: ${video.title}
  ```

Equality is the only comparison. There is no `<` or `>`, no `and` or `or`, no arithmetic and no value formatting; anything that needs one is supplied as a ready-made value. `$if`, `$else` and `$each` are the only control constructs.

## 8. Feature files

```yaml
# features/pricing.feature.yaml
$import:
  card: components/card.comp.yaml
  button: components/button.comp.yaml
$inputs:
  plans: list
$content:
  - $each: plan in ${plans}
    $key: plan.slug
    $content:
      - card:
          title: ${plan.name}
          $slots:
            actions:
              - button:
                  label: Buy
```

- A Feature's `$content` lists Components and Features only.
- Inputs are passed as plain keys; Slots are filled under `$slots`.
- A Feature may use other Features. A cycle is a build error.
- A Feature may name a script with `$script`, as a Component can. It is the natural owner of behaviour that spans several Components.
- A Feature may declare Slots with `$slot: name` in its `$content`, filled by its user under `$slots` exactly as with a Component. This is how a page frame is written once:

  ```yaml
  # features/shell.feature.yaml
  $content:
    - pageLayout:
        $slots:
          header:
            - topBar: {}
          main:
            - $slot: main
          footer:
            - pageFooter: {}
  ```

## 9. The Index

```yaml
# index.yaml
$import:
  ui: https://example.com/ui@v1.2.0#3f9a…
  hero: components/hero.comp.yaml
  pricing: features/pricing.feature.yaml
$state:
  brand: Acme
$head:
  title: Pricing
  lang: en
  charset: utf-8
  meta:
    viewport: width=device-width, initial-scale=1
    description: Plans and prices
$body:
  - hero:
      title: Welcome
  - pricing:
      plans:
        - { slug: pro, name: Pro }
```

- `$head` and `$body` are allowed only here and in Pages.
- `$head` accepts a closed set of keys: `title`, `lang` and other `<html>` attributes, `charset`, `meta`, `link`, `script`, `base`, `reset`, `tokens` and `fonts`.
- `reset: true` emits a small fixed baseline for the whole Document: no margin on `<body>`, and border-box sizing everywhere. It cannot be changed or extended; a Project still has no global stylesheet. Index only.
- `tokens` is a map of Design tokens. Names are camelCase and become CSS custom properties: `colorBrand` → `--color-brand`.
- `fonts` is a list of font faces. Each entry's keys are the CSS `@font-face` descriptors in camelCase, and it becomes one `@font-face` rule:

  ```yaml
  fonts:
    - fontFamily: Inter
      src: assets/fonts/inter.woff2
      fontWeight: 100 900
      fontDisplay: swap
  tokens:
    fontBody: Inter, system-ui, sans-serif
  ```

  `fontFamily` and `src` are required. `src` is a font file or a list of them, never a stylesheet; a local file must be under `assets/`, and its `format()` is taken from the extension. Components use a font through a token. Nothing is preloaded automatically; a `link` entry with `rel: preload` does that.
- `reset`, `tokens` and `fonts` are allowed only in the Index and apply to every Page.
- `meta` is a map of `name: content`. To write any other `<meta>` (`property`, `httpEquiv`), use the list form, where each item is a map of attributes.
- A `link` with `rel: stylesheet` is a build error, with no exception for hosted fonts or frameworks (see section 12).
- `$body` follows the Element forms: a list, or a map of `<body>` attributes plus `$content`.
- The doctype is always `<!DOCTYPE html>`.
- `$state` is readable only by files in the same Project. An imported Package sees only its declared Inputs.

### 9.1 Pages

```
index.yaml                → dist/index.html
pages/cart.page.yaml      → dist/cart/index.html
```

A Page describes one further Document. It has its own `$import`, `$head` and `$body`. The Index's `$state`, Design tokens and the config file apply to every Page; a Page declares neither `$state` nor Design tokens.

A Page's `$head` starts from the Index's and overrides it key by key: `title` replaces, `meta` merges per entry. A Page states only what differs.

A Page can produce one Document per item by putting `$each` at the top of the file, with `$path` giving each one's location:

```yaml
# pages/product.page.yaml
$import:
  products: data/products.data.yaml
  productDetail: features/productDetail.feature.yaml
$each: product in ${products}
$path: products/${product.slug}
$head:
  title: ${product.name}
$body:
  - productDetail:
      product: ${product}
```

Two Documents resolving to the same path is a build error.

## 10. Spec files

```yaml
# specs/userCard.spec.yaml
$name: user-card
$void: false
$categories: [flow, phrasing]
$attributes:
  userId: { type: string, required: true }
  size: { enum: [small, large] }
$content: phrasing
```

- `$name` is the HTML tag. The Element is used under its import name.
- `$categories` says where the Element may appear: any of `metadata`, `flow`, `sectioning`, `heading`, `phrasing`, `embedded`, `interactive`. A custom Spec that leaves it out is `[flow, phrasing]`.
- `$content` says what may be inside: one of `flow`, `phrasing`, `transparent`, `text`, `none`, or a list mixing those with Element names (`[li, script, template]`, `[summary, flow]`). A child is allowed if it is listed or belongs to a listed category; `transparent` allows anything.
- An attribute is `string`, `number`, `boolean`, `any`, or `{ enum: [...] }`, written short (`href: string`) or as a map with `type`, `enum` and `required`.
- Attribute names are camelCase only where HTML has a hyphen (`httpEquiv`, `acceptCharset`, `ariaLabel`, `dataUserId`). One-word HTML attributes stay as HTML spells them (`readonly`, `maxlength`, `colspan`).
- Global attributes are allowed on every Element without being listed, as are the open families `data…`, `aria…` and `on…` event handlers.
- The compiler checks every Element against its Spec: the Element must exist, each attribute must be declared and of the right type, required attributes must be present, and the content must fit. `true` and `false` on an enum attribute are written out (`draggable="true"`).
- The Standard library provides a Spec for every HTML5 element and is available without `$import`. A custom Spec is imported by a Component.
- The html5 Specs are checked against the index of the WHATWG HTML Living Standard. `tools/whatwgindex` extracts that index into `internal/stdlib/html5/whatwg-index.json`, which records the edition it was taken from, and a test fails when a Spec and the standard disagree on an element, a category, a content model, an attribute or its kind.

### 10.1 SVG and MathML

Inline SVG and MathML come from two further Standard library packages, switched on in the config: `stdlib: [html5, svg, mathml]`.

```yaml
- svg:
    viewBox: 0 0 24 24
    width: 18
    fill: none
    stroke: currentColor
    strokeWidth: 2
    $content:
      - path:
          d: M6 8h12l-1 12H7L6 8z
```

- Element names are written exactly as SVG and MathML spell them: `linearGradient`, `clipPath`, `feGaussianBlur`, `mfrac`.
- Attributes are camelCase keys, and each Spec states the real spelling where it is not the kebab-case of the key: `viewBox` stays `viewBox`, `strokeWidth` becomes `stroke-width`, `xlinkHref` becomes `xlink:href`.
- Position decides what a name means. Inside `svg`, names are SVG Elements, so `a`, `title`, `script` and `style` there are the SVG ones; inside `math` they are MathML. Inside `foreignObject`, names are HTML again. An HTML Element directly inside `svg` is an error.
- For now the compiler checks that each Element and attribute exists and has the right kind of value, but not which SVG Element may contain which.
- The SVG and MathML Specs were written from knowledge of those standards and are not machine-checked the way the html5 Specs are.

## 11. Imports and Packages

```yaml
$import:
  hero: components/hero.comp.yaml            # a local file
  shop: ./shared/shop                        # a local folder with exports.yaml
  ui: https://example.com/ui@v1.2.0#3f9a…    # a remote Package
```

- Local paths resolve from the folder of `index.yaml`. Paths inside a Package resolve from that Package's root.
- A Data file (`data/*.data.yaml`) holds plain YAML with no Reserved keywords. It is imported by name like anything else and read as `${products}`.
- A Query file (`data/*.query.yaml`) is data read from a local SQLite database at build time:

  ```yaml
  $db: data/shop.sqlite
  $query: SELECT slug, name, price, was, badge FROM products ORDER BY position
  ```

  It is imported and used exactly like a Data file, so a Project can move from one to the other without changing a Component. The value is the list of rows, each a map keyed by column name; numbers stay numbers, text stays text, and `NULL` is a missing value. The database is opened read-only and `$query` must be a `SELECT`. The result is a snapshot: the Document shows the database as it was when it was built. The SQLite reader is part of the compiler; nothing extra is installed.
- A Package is a folder with an `exports.yaml` holding exactly one key:

  ```yaml
  $export:
    button: components/button.comp.yaml
    card: components/card.comp.yaml
    plans: features/plans.feature.yaml
  ```

- The import name is a namespace: `ui.button`, `ui.plans`, `${ui.prices}` for an exported Data file. Anything not exported is private.
- A file import must stay inside its own folder tree. To use files from elsewhere, import the folder as a Package.
- A remote Package is a git repository; its root is the Package root and the version is a tag or branch. Downloads are cached per user (`YAMLDOM_CACHE` overrides the location).
- A Project may also be a Package by having both `index.yaml` and `exports.yaml`.

### 11.1 Pins

- A remote import must carry `@version`. A URL without one is a build error.
- On the first `build`, the compiler appends `#<sha256>` to the import line, changing nothing else in the file.
- On later builds a present hash is verified. A mismatch is a build error and is never rewritten.
- The hash covers the Package's whole content, including its own pinned `$import` lines, so one Pin fixes the entire tree beneath it.
- A missing hash is added only by `build`, and only in the Project's own files. `check` fails on it, and an unpinned import inside a downloaded Package is an error.
- There is no lock file.

## 12. Styles and scripts

- There are no global styles. A Component names its stylesheet in `$style`, and the compiler scopes it to that Component's root so it cannot affect anything else.
- Scoping is done by wrapping the file in a CSS `@scope` rule keyed on the root's `data-yd` attribute and ending at any nested Component root: `@scope ([data-yd="card"]) to (:scope [data-yd])`. A Component's rules therefore never reach what is placed in its Slots. The file is not parsed. Inside it, `:scope` is the Component root.
- A stylesheet belongs to exactly one Component. A second Component naming the same file is a build error; shared rules go through the preprocessor's own import.
- Design tokens (CSS custom properties and font declarations) are declared in `$head`. Together with the fixed `reset` they are the only document-wide styling. They may not contain selectors.
- Only Components the Document uses contribute styles and scripts.
- Scoped styles are merged into one `dist/styles.css`. Each used Component's script is emitted as its own deferred module.
- Files in `scripts/` and `styles/` are opaque: yamldom never parses them. Inline script text is written as a YAML block string.
- A script may import its neighbours (`import "./helper.js"`). Because scripts are not parsed, every file in a used script's top folder that needs no preprocessing is copied to `dist/` with it. A script that several Components name is built and loaded once.
- Other languages are handled by preprocessor hooks: the source names the real file (`styles/card.scss`), the config maps the extension to a command, and the compiler runs it and points the output at the result.

## 13. Configuration

`yamldom.config.yaml` sits beside `index.yaml`. Its keys are plain lowercase without the `$` prefix, since every key in this file belongs to yamldom:

```yaml
depth: 10
stdlib:
  - html5                       # ships with the compiler; add svg and mathml to use them
names: {}                       # overrides and additions to the shipped mapping
preprocess:
  .scss: sass ${in} ${out}
  .ts: esbuild ${in} --outfile=${out}
```

The Standard library lives in the same repository as the compiler (`internal/stdlib`) and ships inside the binary, so it is versioned with the compiler and needs no Pin. `stdlib` lists which of its packages a Project uses.

The compiler has no implicit defaults. Everything that affects a build is written in the Project's files.

## 14. Generated HTML and the round trip

Each Component root is emitted with:

```html
<section id="index-pricing-card-pro" class="card"
         data-yd="card" data-yd-in='{"title":"Pro"}'>
```

- `id` is the Component id. It is built from the path of the use (Document, enclosing Features, Component name) and ends in the loop `$key` value if there is one, otherwise the occurrence number. Parts are joined with hyphens. A Package's namespace is not part of it. The occurrence number is counted per Component name within the enclosing Feature (or the Document), regardless of which Slot the use sits in.
- Uses that share one loop item (two in the loop's body, or the items of an inner loop that has no `$key`) are numbered from the second: `card-pro`, `card-pro-2`.
- Two items of one loop with the same `$key` value is a build error, as is any two uses that still resolve to the same id.
- An author may set the id explicitly with `$id` on a use, which replaces the generated one. Anchors always use explicit ids; generated ids are not meant to be typed by hand. A Feature that needs to be linked to takes an Input and sets it as the `$id` of one of its Components.
- An `id` written on a Component's root Element is kept as the Component id when the use sets no `$id`.
- `data-yd` is the Component's name; `data-yd-in` is the Inputs it was given, in the order written, plus `"$id"` when the use set one.

Each Feature's output is wrapped in a pair of comments:

```html
<!--yd:pricing {"plans":[…]}-->
…
<!--/yd-->
```

Two further markers exist only for the importer:

- A Slot fill written in the Index or a Page is wrapped in `<!--yd-slot:name-->` … `<!--/yd-slot-->`. Fills written inside a Feature are not marked; they are part of that Feature.
- Elements the compiler adds to `<head>` itself (the Design tokens, the `styles.css` link, Component scripts) carry a bare `data-yd-gen` attribute.

`build --release` strips `data-yd-in`, `data-yd-gen` and every comment marker. The `id` and `data-yd` stay; style scoping depends on `data-yd`.

### 14.1 html5 → yamldom

`yamldom import <file.html> [dir]` works in one of two ways.

With Round-trip metadata present, it rebuilds the Index: `$head`, `$body`, every use with its Inputs, `$id` and Slot fills. Building that Index against the original Components and Features gives the same HTML again. What it cannot recover:

- Component and Feature definitions. They are not in the HTML; the Index imports them from their conventional paths.
- `$state`, Data files and loops in the Index. Their values come back written out.
- Pages. Each HTML file is imported on its own.

Without metadata (a release build, or any foreign HTML), each element directly inside `<body>` becomes its own generated Component (`pageHeader`, `pageMain`, …) and the Index uses them in order. The result is DOM-equivalent to the source apart from:

- the `id` and `data-yd` that every Component root carries;
- whitespace, which is normalised outside `pre`, `textarea`, `script` and `style`;
- stylesheets. yamldom has no global styles, so `<style>` blocks are saved to `styles/imported.css` unattached and stylesheet links are dropped, each with a warning.

## 15. CLI

The compiler is written in Go and ships as a single binary.

| Command | Does |
|---|---|
| `yamldom init` | Writes a new Project: standard folders, `index.yaml` and `yamldom.config.yaml` with every default spelled out |
| `yamldom init <url>` | Copies a Boilerplate as the starting point |
| `yamldom build` | yamldom → html5 into `dist/`; adds missing Pins |
| `yamldom build --release` | The same, without Round-trip metadata |
| `yamldom watch [--port N] [--direct] [dir ...]` | Builds, serves the site at `http://localhost:8000`, and rebuilds on every change |
| `yamldom version` | Prints the version |
| `yamldom import <file>` | html5 → yamldom |
| `yamldom lsp` | Serves an editor (section 15.3) |
| `yamldom check` | Validates without building and never writes; fails on a missing Pin |

### 15.1 Watch

`yamldom watch` is for working on a Project:

- It serves `dist/` over HTTP on this machine only. `--port` changes the port; `--port 0` picks a free one.
- It follows every file in the Project (except `dist/` and hidden folders) and the local Packages the Project imports. A change to any of them, including a stylesheet partial or a script helper that only another file imports, starts a build.
- A build under watch is a normal build, so preprocessor hooks (SCSS, TypeScript, …) run exactly as in `yamldom build`. Their output is kept between builds and a hook runs again only when a file in its source folder changed.
- After a successful build, every page open in a browser reloads. The script that does this is added by the server and never written to `dist/`.
- Several Projects can be watched with one command. Name each folder; or name a folder that is not a Project, which stands for the Projects directly inside it (`yamldom watch examples`); or use the Go form `examples/...`, which stands for every Project at any depth below it. A Project matched twice is watched once. Each Project gets its own server, on ports counting up from `--port` in the order listed, because a Project's links assume it is served from the root of a site. Every output line starts with the Project's folder name.
- `--direct` serves the build from a temporary folder and writes no `dist/` into the Project. Everything else behaves the same, including preprocessor hooks.
- A failed build is printed with its file and line, and the last good build keeps being served. `dist/` is replaced only when a whole build succeeds; this holds for `yamldom build` too.

### 15.2 Problems

Whatever the compiler reports is a **Problem**: an error, which stops the build, or a warning, which does not. A run reports every Problem it can find, not just the first, and each one has the same parts:

```
error: `card` has no Input named `titel`
  --> pages/product.page.yaml:14:7
   |
14 |       titel: ${product.name}
   |       ^^^^^ unknown Input
   |
help: `card` takes `image`, `price` and `title`. Did you mean `title`?
   |
14 |       title: ${product.name}
```

- **What is wrong**, in plain words.
- **Where**: file, line and column, the source line, and a marker under the exact characters. Inside a value the marker points at the part concerned, such as one name in `"${product.nmae} from ${brand}"`.
- **A Help that shows the fix**: the author's own line corrected when the fix is mechanical, a short example otherwise. A Problem without a shown fix is a bug in the compiler.

Rules the compiler follows:

- **One Problem per cause.** A file that fails to load is reported once, at the file; what depends on it stays quiet.
- **Unknown names come with what exists.** The closest valid name is suggested, and up to eight names are listed, the nearest ones when there are more.
- **Data names come with a sample value**, so a name can be recognised by its content. Long values are cut at 40 characters.
- **Credentials are masked.** A value is shown as `******` when one word of its name (split at capitals, `_` and `-`, with or without a plural s) is one of: `password`, `passwd`, `pwd`, `pass`, `secret`, `token`, `credential`, `auth`, `session`, `cookie`, `pin`, `iban`, `ssn`, `key`, `private`, `login`, `jwt`. The list is fixed. Using such a value in a page is a warning, because everything in a built page is public.
- **A value no item has is a warning.** A field that some items of a list lack is a missing value (section 6). A field that none has, anywhere that line is evaluated, is almost always a typo and is reported as always empty. Testing it with `$if` is not reported.
- **Failures outside the yamldom files** (a preprocessor that fails, a download, a port in use) follow the same rule without a source line. What an external tool printed is shown untouched above the Problem.

In a terminal the output is coloured, and a name and its sample value share a colour. Status lines carry one emoji (`✅`, `❌`, `👀`). When the output is piped, or `NO_COLOR` is set, both are left out and the layout alone carries the meaning.

Every kind of Problem has a small broken Project with its exact output under `internal/compiler/testdata/problems/`; a test fails when a kind has no case or its output changes.

### 15.3 The language server

`yamldom lsp` serves an editor over standard input and output, speaking the Language Server Protocol. It is the compiler itself answering, so what an editor shows and what a build reports cannot differ.

What it provides:

| Feature | What it does |
|---|---|
| Problems | The Problems of section 15.2, shown as you type, about a third of a second after the last keystroke. Unsaved text counts, not what is on disk. |
| Completion | Reserved keywords valid for the kind of file; imported Components and Features; the Inputs and Slots of a use; Elements and their attributes in a Component; allowed values of an enum; file paths for an import; and, inside `${…}`, the names that can be read there, each with a sample value. |
| Hover | A use shows its Component's Inputs and Slots. An Input or attribute shows its type. A `${…}` shows the real value: the first item's and the number of items inside a loop, the whole value as it will read when it has several parts, and, for an Input inside its own Component, the values its uses pass. |
| Go to definition | From a use to its file, from an Input to its declaration, from a Slot being filled to where it is left open, from a name in `${…}` to its import, Input or loop, from a path to the file. |
| Quick fix | When a Help has one mechanical correction, it is offered as a one-click change. |

Rules:

- **A file belongs to the nearest Project above it**: the closest folder upwards that holds an `index.yaml`. A YAML file outside any Project is left alone.
- **No side effects.** Serving an editor never fetches a remote Package, never runs a preprocess command, never writes a Pin and never produces output. A remote Package that is not downloaded yet is a Problem that says to build once.
- **A file that is not valid YAML is still understood.** Completion, hover and definition read the text around the cursor rather than a parsed file, since a file being typed is rarely valid.
- **Credentials are masked** in completion and hover as they are in Problems.

- **Only yamldom Projects.** A folder counts as a Project when its `index.yaml` starts a line with `$body`, `$head`, `$import` or `$state`, or a `yamldom.config.yaml` lies beside it. An `index.yaml` of some other tool is left alone.

The VS Code extension in `editors/vscode` is a thin wrapper: it starts the `yamldom` found on the PATH (or named by the `yamldom.path` setting) and contains no compiler of its own. Files stay plain YAML; the extension adds no language. Each release carries it as `yamldom-vscode-<version>.vsix`.

Any other editor with a Language Server Protocol client can use the server too: start `yamldom lsp` for YAML files and treat the folder that holds `index.yaml` as the workspace root.

## 16. Implementation status

The compiler lives in `cmd/yamldom`, `internal/compiler`, `internal/importer`, `internal/watch` and `internal/stdlib`. All five commands exist: `init`, `build`, `watch`, `check`, `import`.

All five commands exist, plus `version` and `lsp`. The language server is in `internal/lsp`, the VS Code extension in `editors/vscode`. Releases are built by `.github/workflows/release.yml` when a version tag is pushed.

Known limits: SVG and MathML nesting is not checked, and their Specs are not machine-verified.

## 17. Open points

None at present.

Accepted as they are:

- **Feature metadata size.** A Feature's comment records its Inputs; when an Input is a whole Data file, the data is repeated in the HTML of a non-release build. Fine for a first version; release builds are unaffected.
- **Foreign stylesheets on import.** With no global styles, an imported page's CSS has nowhere to go, so it is set aside with a warning. This is the no-global-styles rule working as designed.

Decided during implementation, as the simplest reading of the rules above; each is easy to change:

- A Spec has a fifth key, `$categories`, and `$content` may be a list. Content models cannot be checked without them.
- A remote Package is a git repository and its version a tag. The spec had not said how a URL is fetched.
- A Feature used inside a keyed loop takes the key into its id segment (`row-<key>`). A Feature used more than once in the same place is numbered from its second use (`row`, `row-2`).
- When foreign HTML uses something the Standard library rejects (a custom element, a non-standard attribute, unusual nesting), the importer writes a Spec for it into `specs/` so the result still builds.
- A comment may contain `--`; only `-->` is altered. A newline directly after `<pre>` or `<textarea>` is written twice, since the HTML parser drops the first.
- `$${` is the escape for a literal `${`.
- `meta` has a list form, so that `property` and `httpEquiv` metas can be written.
- The importer writes one Component per element in `<body>`, not one for the whole body: a Component has exactly one root, and wrapping the body in an extra element would change the DOM.

Deliberately left out: `$switch`, comparisons other than equality, `and`/`or` and arithmetic in `$if`, value formatting, raw HTML injection, global and third-party stylesheets, and browser-side reactive state.
