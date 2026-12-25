---
title: "$body"
summary: What a page shows, written as a list of the Components and Features it uses.
order: 30
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of the Index and of every Page, once. A page without `$body` is an error. No other kind of file has it.

## The form

`$body` takes one of two forms:

| Form | Written as | Use it when |
|---|---|---|
| A list | the uses, one per `- ` | `<body>` needs no attributes |
| A map | attributes of `<body>`, plus `$content` holding the list | `<body>` needs a `class`, a `data…` attribute or the like |

An item of the list is one of:

| Item | Meaning |
|---|---|
| `- card:` | A use of an imported Component or Feature, with its Inputs beneath it |
| `- $each:` | The uses in its `$content`, repeated once per item of a list |
| `- $if:` | The uses in its `$content`, shown only when a condition holds |

## Rules

- **Only Components and Features.** An Element such as `h1` and plain text are both errors here. HTML is written in a Component; the page uses that Component.
- A name used in the list must be imported in the same file under `$import`.
- In the map form, attribute names are written in camelCase, as on any Element: `dataTheme` becomes `data-theme`.
- `$slot` and `$comment` are not allowed in `$body`.
- The page is always written with `<!DOCTYPE html>`, and `<body>` holds exactly what the list produces, with no whitespace added between the items.

## See also

- [`$head`](../head/) for what goes in `<head>`
- [`$import`](../import/) for making a Component or Feature usable
- [`$each`](../each/) and [`$if`](../if/) inside the list
- [`$slots`](../slots/) and [`$id`](../id/), which are written under a use
- [The Index](../../files/index-file/) and [Pages](../../files/page/)

<!-- pane -->

## You write

The map form: two attributes for `<body>`, and the uses under `$content`.

@file kw-body index.yaml

@file kw-body components/banner.comp.yaml

## You get

@output kw-body

## When it goes wrong

An Element written straight into `$body`:

@file kw-body-broken index.yaml

@problems kw-body-broken
