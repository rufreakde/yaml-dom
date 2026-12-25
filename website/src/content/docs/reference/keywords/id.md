---
title: "$id"
summary: Sets the id of one use of a Component by hand, so that a link or a script can rely on it.
order: 38
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

Under a use of a Component, beside its Inputs: in the Index, a Page or a Feature.

## The form

| Key | Value |
|---|---|
| `$id` | Text. It becomes the `id` attribute of the Component's root Element |

## Rules

- Every Component in a page has an id. yamldom makes one from where the use stands, such as `index-section-1`. `$id` replaces it.
- **Made ids are not meant to be typed.** They change when a use is moved or another is added before it. Whatever a link (`href="#delivery"`), a label or a script refers to gets an `$id`.
- An id may occur once in a page. Two uses that end up with the same id are an error, whether the ids were set or made.
- `$id` is **not allowed on a Feature**. A Feature leaves no Element of its own in the page, so there is nothing to carry the id. A Feature that should be linked to takes an Input and sets it as the `$id` of one of its Components.
- The value may use `${…}`. In a loop it has to, or every item would get the same id: `$id: product-${product.slug}`.
- An `id` attribute written on the root Element inside the Component file is kept when the use sets no `$id`.

## See also

- [`$key`](../key/) for ids inside a loop
- [`$each`](../each/) for how made ids are put together
- [`$root`](../root/) for the Element that carries the id
- [Features](../../files/feature/)

<!-- pane -->

## You write

The link needs an address that stays put, so the section it points at gets an `$id`. The other section keeps its made id.

@file kw-id index.yaml

@file kw-id components/section.comp.yaml

@file kw-id components/jump.comp.yaml

## You get

@output kw-id

## When it goes wrong

The same `$id` on two uses:

@file kw-id-broken index.yaml

@problems kw-id-broken
