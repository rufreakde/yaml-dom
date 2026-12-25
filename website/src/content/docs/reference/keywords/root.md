---
title: "$root"
summary: The one Element a Component is made of. Everything else the Component shows sits inside it.
order: 46
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Component, once. It is the only required key of a Component file.

## The form

| Key | Value |
|---|---|
| `$root` | A map with exactly one key: the name of an Element, with that Element's value beneath it |

The Element's value takes any of the three forms an Element can have: text (`h1: ${text}`), a list of content, or a map of attributes with [`$content`](../content/).

## Rules

- **Exactly one Element.** Two Elements side by side are an error; give them an Element to be inside.
- The root may be any Element: an HTML Element, or one of your own imported from a Spec.
- yamldom adds two attributes to the root in the page:

  | Attribute | Value |
  |---|---|
  | `id` | The Component id: made from where the use stands, or set with [`$id`](../id/) |
  | `data-yd` | The name of the Component. The Component's stylesheet is tied to it |

- An `id` written on the root in the Component file is kept, unless a use sets `$id`. Such a Component can then be used only once per page.
- `$root` cannot be a loop or a condition. `$each` and `$if` go inside it.
- Because the root carries the id and the stylesheet's reach, a Component can always be found and styled as one thing.

## See also

- [`$content`](../content/) for what goes inside the root
- [`$inputs`](../inputs/), [`$style`](../style/), [`$script`](../script/) for the other keys of a Component
- [`$id`](../id/) for the root's id
- [Components](../../files/component/)

<!-- pane -->

## You write

@file kw-root components/card.comp.yaml

@file kw-root index.yaml

## You get

@output kw-root

## When it goes wrong

Two Elements under `$root`:

@file kw-root-broken components/card.comp.yaml

@problems kw-root-broken
