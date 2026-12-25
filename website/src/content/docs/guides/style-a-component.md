---
title: Style a Component
summary: Give a Component a stylesheet that reaches only itself, and share colours and sizes between Components with Design tokens.
order: 5
pane: Example
---

## Steps

1. Write a CSS file in `styles/`. One file per Component.
2. Name it in the Component with `$style`, as a path from the folder that holds `index.yaml`:

   ```yaml
   $style: styles/notice.css
   ```

3. In the CSS, style the Component's root Element with `:scope` and what is inside it with ordinary selectors.

There is no stylesheet for the whole site, and there is no way to add one.

## What the rules reach

yamldom wraps each file in a CSS `@scope` rule. The scope starts at the Element that carries the Component's name in `data-yd` and ends at the next Component root inside it.

- A selector such as `h2` only finds the `<h2>` of this Component. In the example the second Component has an `<h2>` too, and it stays as it is.
- The rules do not reach Components placed in this Component's Slots. Those are styled by their own files.
- The file is not read or changed by yamldom, only wrapped. Anything valid inside `@scope` works: media queries, nesting, `:hover`.

Class names therefore only have to be unique within one Component, and often none are needed.

A stylesheet has exactly one owner. Two Components naming the same file is an error.

## Shared values

What Components share are values, not rules. Declare them as Design tokens in the `$head` of the Index:

```yaml
$head:
  tokens:
    colorAccent: "#1f6f5c"
    space: 1.25rem
```

Each token becomes a CSS custom property on `:root`. The name is turned from camelCase into CSS spelling: `colorAccent` is `var(--color-accent)`. Put hex colours in quotes, because `#` starts a comment in YAML.

## The reset

`reset: true` in the Index's `$head` adds two fixed rules to every page: no margin on `<body>`, and `box-sizing: border-box` on everything. It cannot be changed or added to. Leave the line out and browsers' defaults apply.

For the example, the build writes these lines into `<head>`:

```html
<style>*,*::before,*::after{box-sizing:border-box}body{margin:0}</style>
<style>:root{--color-accent:#1f6f5c;--color-soft:#eef6f3;--space:1.25rem}</style>
<link rel="stylesheet" href="styles.css">
```

`tokens` and `reset` belong to the Index and apply to every Page.

## Styling the page itself

There is no stylesheet for `<body>`. A background or a font for the whole page goes on the root of the Component that frames the page, with `:scope`. `$body` can also be written as a map of `<body>` attributes plus `$content`.

## Sass and other languages

`$style` can name a file in another language, such as `styles/notice.scss`. yamldom then runs a command of yours on the file and uses the CSS that comes out. The command is set per file ending in `yamldom.config.yaml`:

```yaml
preprocess:
  .scss: sass --no-source-map ${in} ${out}
```

- The program, here `sass`, must be installed on the machine that builds. yamldom does not bring it along. If it is missing, the build goes on with a warning and the `.scss` files are left out of the site.
- The line must be there. A `.scss` file with no entry under `preprocess` is put into `styles.css` unchanged, as if it were CSS, without a message.
- Rules that several Components share go into a Sass partial that each stylesheet loads with Sass's own `@use`. yamldom does not look inside.

The example on the right uses plain CSS so that it builds without Sass.

## Related

- [`$style`](../../reference/keywords/style/) in the reference
- [Add fonts](../fonts/)
- [Component files](../../reference/files/component/)

<!-- pane -->

## The Project

@file guide-style components/notice.comp.yaml
@file guide-style styles/notice.css
@file guide-style index.yaml
@file guide-style components/plain.comp.yaml

## What is built

The stylesheet, wrapped in its scope:

@output guide-style styles.css

The page. Both Components have an `<h2>`; the rule only matches inside `data-yd="notice"`.

@output guide-style

## When a stylesheet is linked from the head

Trying to add a site-wide stylesheet:

@file guide-style-broken index.yaml

@problems guide-style-broken
