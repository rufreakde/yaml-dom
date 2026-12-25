---
title: "$key"
summary: Names the value that tells the items of a loop apart, so each Component in it gets an id of its own that stays the same.
order: 42
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

Beside `$each`, in the same list item: in the Index, a Page, a Feature or a Component. Not beside an `$each` at the top of a Page, where `$path` does the telling apart.

## The form

| Key | Value |
|---|---|
| [`$each`](../each/) | `product in ${products}` |
| `$key` | `product.slug`: the item's name, a dot, a field. Written **without** `${…}` |
| [`$content`](../content/) | What is repeated |

## What it does to ids

The key value takes the place of the number at the end of each Component's id:

| | First item | Second item |
|---|---|---|
| Without `$key` | `index-card-1` | `index-card-2` |
| With `$key: product.slug` | `index-card-stool` | `index-card-mug` |
| A second `card` in the same item | `index-card-stool-2` | `index-card-mug-2` |

A Feature used in a keyed loop takes the key into its part of the id, and the Components inside it are numbered within it: `index-row-stool-card-1`.

With a key, an id belongs to its item. Adding a product or reordering the list leaves the other ids as they were.

## Rules

- `$key` is optional, but set it whenever the items have a field that differs: a slug, a number, a code.
- **Every item must have the value.** One item without it is an error.
- **No two items may share it.** Two equal values would make two equal ids, and that is an error.
- The value becomes part of an `id` attribute, so short values without spaces serve best.
- An explicit [`$id`](../id/) on a use still wins over the key.

## See also

- [`$each`](../each/) for the loop itself
- [`$id`](../id/) for setting one id by hand
- [`$path`](../path/) for the same job at the top of a Page

<!-- pane -->

## You write

Two uses of `card` per product, keyed by the product's `slug`.

@file kw-key index.yaml

@file kw-key data/products.data.yaml

@file kw-key components/card.comp.yaml

## You get

@output kw-key

## When it goes wrong

A key that is the same for both items:

@file kw-key-broken index.yaml

@problems kw-key-broken
