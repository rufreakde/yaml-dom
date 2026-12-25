---
title: The Index
summary: index.yaml is the main page of a Project and the one place for what every page shares - State, Design tokens, fonts and the head.
order: 10
group: Files
pane: Example
---

## What it is

Every Project has exactly one `index.yaml`, at its top. It is built into `dist/index.html`, the page at the address `/`. It is also where the build starts: the Index imports what it uses, and those files import what they use.

An Index may hold four keywords, each optional except `$body`:

| Keyword | Holds |
|---|---|
| [`$import`](../../keywords/import/) | The Components, Features, Data files and Packages this page uses, each under a name of your choice |
| [`$state`](../../keywords/state/) | Values every file of the Project can read |
| [`$head`](../../keywords/head/) | What goes into `<head>`, and the styling shared by all pages |
| [`$body`](../../keywords/body/) | What the page shows |

Nothing else may stand at the top of an Index. Elements are not written here either: an Index is made of Components and Features only.

The page always begins with `<!DOCTYPE html>`. Nothing else is added that you did not write: without `charset` there is no charset line, without `lang` no `lang` attribute.

## `$state`

A map of names to values that are fixed when the site is built. Any file of the Project reads an entry as `${state.name}`, without it being passed along as an Input. Use it for what the whole site agrees on: its name, a currency, the items of the navigation.

- State is declared only in the Index. Pages share it and cannot add to it.
- An entry may be text, a number, a switch, a list or a map.
- Reading an entry that does not exist is an error.
- A [Package](../package/) cannot read State; it sees only the Inputs it is given.

## `$head`

A map with a fixed set of keys. A key that is not in this list is an error.

| Key | Value | Writes |
|---|---|---|
| `title` | text | `<title>` |
| `lang` | text | The `lang` attribute of `<html>` |
| `dir` | `ltr`, `rtl` or `auto` | The `dir` attribute of `<html>` |
| `charset` | text, normally `utf-8` | `<meta charset="…">`, as the first line of the head |
| `meta` | a map, or a list of maps | `<meta>` Elements |
| `link` | a list of maps | `<link>` Elements |
| `script` | a list of maps | `<script>` Elements |
| `base` | an address | `<base href="…">` |
| `reset` | `true` or `false` | The fixed Reset styles. Index only |
| `tokens` | a map | Design tokens, as CSS custom properties. Index only |
| `fonts` | a list of maps | `@font-face` rules. Index only |

`title`, `lang`, `dir`, `charset`, `base` and the values of `meta`, `link` and `script` may contain `${…}`.

## `meta`

The usual `<meta name="…" content="…">` is written as a map of name to content:

```yaml
meta:
  viewport: width=device-width, initial-scale=1
  description: Furniture and ceramics
```

Any other `<meta>`, such as one with `property` or `httpEquiv`, needs the list form, where each item is a map of the Element's attributes. A `$head` uses one form or the other.

## `link`

A list; each item is a map of the attributes of one `<link>`: `rel`, `href`, `type`, `as`, `sizes` and so on, checked like the attributes of any Element. Use it for icons, preloading, a canonical address, a web manifest.

A `link` with `rel: stylesheet` is an error, with no exception for hosted fonts or CSS frameworks. yamldom has no page-wide stylesheets: a stylesheet belongs to one Component and reaches only that. [Generated HTML](../../output/generated-html/) describes how styles are scoped.

## `script`

A list; each item is a map of the attributes of one `<script>`: `src`, `defer`, `async`, `type`. These are scripts for the whole page, such as a visit counter. They are written after the scripts of the Components. A script that belongs to one Component is named in that Component with `$script` instead.

## `reset`

`reset: true` adds a small fixed baseline to every page: no margin on `<body>`, and `box-sizing: border-box` on every Element. It cannot be changed or added to. Leave the key out to go without.

## `tokens`

A map of Design tokens: the style values the whole site shares, such as colours, spacing and font stacks. Each name is written in camelCase and becomes a CSS custom property on `:root`: `colorBrand` becomes `--color-brand`. Stylesheets of Components read them as `var(--color-brand)`.

The value is written into the CSS exactly as it stands; `${…}` is not read here. Quote a value that starts with `#`, or YAML takes it for a comment. Tokens are values only: they cannot hold selectors or rules.

## `fonts`

A list of font faces. Each item becomes one `@font-face` rule, and its keys are the CSS descriptors in camelCase: `fontFamily`, `src`, `fontWeight`, `fontStyle`, `fontDisplay`, `unicodeRange`.

- `fontFamily` and `src` are required.
- `src` is a font file, or a list of them. It is never a stylesheet.
- A file of your own must be under `assets/`, the folder that is copied into the built site. An address with `https://` is used as it is.
- The `format(…)` is taken from the file ending: `.woff2`, `.woff`, `.ttf`, `.otf`.
- A Component uses the font through a token, as in `fontBody: Inter, system-ui, sans-serif`.
- Nothing is preloaded for you. A `link` item with `rel: preload` does that.

`reset`, `tokens` and `fonts` together are the only styling that is not owned by a Component. They are written in the Index and apply to every [Page](../page/).

## `$body`

What the page shows: a list of uses of Components and Features, in the order they appear. Each use is a name from `$import`, with its Inputs beneath it, [`$slots`](../../keywords/slots/) to fill its Slots and [`$id`](../../keywords/id/) to set its id. [`$if`](../../keywords/if/) and [`$each`](../../keywords/each/) may stand between the uses. Text and Elements may not: they belong in a Component.

To put attributes on `<body>` itself, write `$body` as a map: the attributes, and the list under `$content`.

```yaml
$body:
  class: home
  $content:
    - hero:
        title: Welcome
```

<!-- pane -->

## A head with every key

@file ref-head index.yaml

The lines come out in a fixed order, whatever the order of the keys: charset, title, `meta`, `base`, `link`, the Reset, fonts, tokens, the stylesheet and scripts of the Components, then `script`.

@output ref-head

## meta as a list

@file ref-head-meta index.yaml

@output ref-head-meta

## A stylesheet link and an unknown key

@file ref-head-broken index.yaml

@problems ref-head-broken
