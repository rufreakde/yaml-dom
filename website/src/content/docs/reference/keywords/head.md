---
title: "$head"
summary: What goes into the page's head, title, language, meta entries and the Project-wide style values, from a fixed set of keys.
order: 37
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of the Index and of a Page. It is optional.

## The form

`$head` is a map, and only these keys are allowed in it:

| Key | Becomes |
|---|---|
| `title` | `<title>` |
| `lang`, `dir` | Attributes of `<html>` |
| `charset` | `<meta charset>` |
| `meta` | `<meta>` entries: a map of name to content, or a list of attribute maps |
| `link` | `<link>` entries. A stylesheet link is an error |
| `script` | `<script>` entries |
| `base` | `<base>` |
| `reset` | Index only. `true` writes the fixed Reset |
| `tokens` | Index only. Design tokens, written as CSS custom properties |
| `fonts` | Index only. Font faces |

Each key, with its forms and what it writes, is described on [The Index](../../files/index-file/).

## Rules

- Any other key is an error. `$head` is not a place for arbitrary HTML.
- A Page starts from the Index's `$head` and states only what differs: `title` replaces, `meta` merges entry by entry.
- `reset`, `tokens` and `fonts` are written once, in the Index, and apply to every Page.
- Values may use `${…}`, such as `title: ${state.siteName}`.
- yamldom adds to the head by itself the link to `styles.css` and one `<script>` per Component script in use.

## See also

- [The Index](../../files/index-file/) for every key in detail
- [`$body`](../body/) for the other half of a page
- [`$state`](../state/) for values the head can read
- [`$style`](../style/) for where Design tokens are used
- [Pages](../../files/page/) for how a Page overrides the Index

<!-- pane -->

## You write

@file kw-head index.yaml

## You get

The body is all that is shown below. In `<head>`, this example writes, in this order: `<meta charset="utf-8">`, the `<title>`, the two `<meta name=… content=…>` entries, the `<link rel="icon">`, one `<style>` with the Reset and one with `:root{--color-brand:#1f4e79}`. `lang` goes onto `<html lang="en">`.

@output kw-head

## When it goes wrong

A misspelt key:

@file kw-head-broken index.yaml

@problems kw-head-broken
