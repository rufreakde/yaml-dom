---
title: Add fonts
summary: Serve a font file with the site, declare it once in the Index, and use it in Components through a Design token.
order: 6
pane: Example
---

## Steps

1. Put the font file under `assets/`, for example `assets/fonts/fenwick.woff2`. Everything in `assets/` is copied into the built site.
2. Declare the font in the Index, under `fonts` in `$head`. Each entry is one font face.

   ```yaml
   fonts:
     - fontFamily: Fenwick
       src: assets/fonts/fenwick.woff2
       fontWeight: 400 700
       fontDisplay: swap
   ```

3. Name the family in a Design token, with fallbacks:

   ```yaml
   tokens:
     fontDisplay: Fenwick, Georgia, serif
   ```

4. Use the token in a Component's stylesheet: `font-family: var(--font-display)`.

## What an entry may contain

The keys are the descriptors of a CSS `@font-face` rule in camelCase: `fontFamily`, `src`, `fontWeight`, `fontStyle`, `fontDisplay`, `unicodeRange` and so on. Each entry becomes one `@font-face` rule in the `<head>` of every page.

- `fontFamily` and `src` are required.
- `src` is a font file, or a list of files that the browser tries in order. The `format()` is taken from the file ending.
- A file of your own must be under `assets/` and must exist; the path is written from the folder that holds `index.yaml`. An `https://` address of a font file is also accepted.
- `src` is never a stylesheet. A hosted font that is offered as a CSS link cannot be used that way: download the font files and serve them yourself.

For a family with several files, write one entry per file with the same `fontFamily` and a different `fontWeight` or `fontStyle`.

For the example, the build writes this into `<head>`:

```html
<style>@font-face{font-family:"Fenwick";src:url("assets/fonts/fenwick.woff2") format("woff2");font-weight:400 700;font-display:swap}</style>
<style>:root{--font-display:Fenwick, Georgia, serif;--font-body:system-ui, sans-serif}</style>
```

## Why through a token

A Component's stylesheet could name the family directly. Going through a token keeps the name and its fallbacks in one place, so changing the font is one line in the Index.

`fonts` is allowed in the Index only and applies to every Page.

## Loading it early

Nothing is preloaded for you. To have the browser fetch the file before it meets the first text, add a `link` entry:

```yaml
link:
  - rel: preload
    href: /assets/fonts/fenwick.woff2
    as: font
    type: font/woff2
    crossorigin: anonymous
```

## About the example's font file

`assets/fonts/fenwick.woff2` in the example is a placeholder of a few bytes, not a real font, so that the example needs no licensed file. yamldom checks that the file is there and copies it; it does not look inside. In a browser the text falls back to Georgia. Use a real `.woff2` file in its place.

## Related

- [`$head`](../../reference/keywords/head/) in the reference
- [Style a Component](../style-a-component/)

<!-- pane -->

## The Project

@file guide-fonts index.yaml
@file guide-fonts styles/poster.css
@file guide-fonts components/poster.comp.yaml

Beside these, the Project holds the file `assets/fonts/fenwick.woff2`.

## What is built

@output guide-fonts
@output guide-fonts styles.css

The build also copies the font to `dist/assets/fonts/fenwick.woff2`.

## When the file is not there

The path is misspelled:

@problems guide-fonts-broken
