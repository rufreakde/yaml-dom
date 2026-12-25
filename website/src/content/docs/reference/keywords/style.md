---
title: "$style"
summary: Names the stylesheet that belongs to a Component. Its rules reach that Component and nothing else.
order: 51
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Component. It is optional. A Feature, the Index and a Page have no stylesheet: they hold no Elements to style.

## The form

| Key | Value |
|---|---|
| `$style` | The path of one stylesheet, usually in `styles/` |

## Rules

- The path is read from the folder that holds `index.yaml`.
- **One stylesheet has exactly one Component.** A second Component naming the same file is an error.
- **There are no global styles.** A Project has no stylesheet for the whole page, and a `<link rel="stylesheet">` in `$head` is an error. All CSS belongs to some Component.
- The stylesheets of the Components a page uses are merged into one file, `dist/styles.css`, which yamldom links from every page.
- yamldom never reads inside a stylesheet. It wraps it and copies it.

## Scoping

The file is wrapped in a CSS `@scope` rule, which the browser applies:

| Part of the rule | Meaning |
|---|---|
| `@scope ([data-yd="card"])` | The rules apply only inside an Element with that attribute: the root of every `card` |
| `to (:scope [data-yd])` | And they stop at the root of any other Component inside it |

From this follows:

- A plain selector such as `h2` or `p` matches only inside this Component. It needs no prefix and no unique class name.
- `:scope` is the Component's root Element itself.
- The rules **do not reach what is placed in the Component's Slots**. That is another Component, with a stylesheet of its own.
- Two Components may use the same class name without meeting.

## Shared values

What several Components share is not a rule but a value: a colour, a spacing, a font. Such values are Design tokens, declared once under `tokens` in the Index's [`$head`](../head/). A token named `colorLine` is the CSS custom property `--color-line`, and any stylesheet reads it with `var(--color-line)`.

Shared rules, such as a mixin, go through the preprocessor's own import.

## Other languages

A file ending that is not CSS gets a command in `yamldom.config.yaml`, under `preprocess`:

```yaml
preprocess:
  .scss: sass ${in} ${out}
```

`$style` then names the source, `styles/card.scss`. The build runs the command and scopes its result. The command is any program installed on the machine; yamldom ships none. A file whose ending has no command is taken as it is.

## See also

- [`$root`](../root/) for the Element that carries `data-yd`
- [`$slot`](../slot/) for where a Component's styles stop
- [`$script`](../script/) for the Component's script
- [`$head`](../head/) and [The Index](../../files/index-file/) for Design tokens, fonts and the Reset
- [Why there are no global styles](../../../background/decisions/0004-no-global-styles/)

<!-- pane -->

## You write

@file kw-style components/card.comp.yaml

The stylesheet colours every `p` red:

@file kw-style styles/card.css

The Index puts a `text` Component, which is a `<p>`, into the card's Slot, and declares the token the stylesheet reads:

@file kw-style index.yaml

## You get

The stylesheet, wrapped:

@output kw-style styles.css

The `<p>` below is the root of another Component, so the red does not reach it:

@output kw-style

## When it goes wrong

A second Component naming the same stylesheet:

@file kw-style-broken components/teaser.comp.yaml

@problems kw-style-broken
