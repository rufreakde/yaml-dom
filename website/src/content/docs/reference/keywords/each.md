---
title: "$each"
summary: Repeats content once per item of a list, when the Project is built.
order: 34
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

| Place | What is repeated |
|---|---|
| An item of a use list: `$body`, a Feature's `$content`, a Slot being filled | Uses of Components and Features |
| An item of a content list in a Component | Elements and text |
| The top of a Page | The whole Page: one page is written per item |

## The form

| Key | Value | |
|---|---|---|
| `$each` | `item in ${list}` | The name of one item, the word `in`, the list |
| [`$key`](../key/) | `item.field` | Optional. A value that differs per item; it ends the id of each Component in the loop |
| [`$content`](../content/) | A list | What is repeated. Not written at the top of a Page |
| [`$path`](../path/) | `folder/${item.field}` | Only at the top of a Page, and required there: the address of each page |

## Rules

- The name before `in` is yours to choose. Inside the loop it is read like any value: `${product}`, `${product.name}`.
- The list is one `${…}`: a Data file or Query file, an Input, a State entry, or a field of one of them such as `${product.tags}`. A number, text or a map is an error.
- An empty or missing list repeats nothing. That is not an error.
- Loops may sit inside loops, and an inner loop can read the item of the outer one.
- `$content` is always a list, even for one item.
- There is no index, no counter and no sorting or filtering. A list is shown in the order it has; `${list.length}` is the one thing that can be computed from it. Rows that need sorting come from a [Query file](../../files/query-file/).

## How ids are made

Every Component in the page gets an id. Without a loop it ends in a number: `index-card-1`, `index-card-2`. Inside a loop:

| Loop | Ids |
|---|---|
| With `$key: product.slug` | End in the key: `index-card-stool`, `index-card-mug` |
| Two uses of one Component per item | The second is numbered: `index-card-stool`, `index-card-stool-2` |
| Without `$key` | Numbered in order: `index-card-1`, `index-card-2` |

Ids made from a key stay the same when an item is added or the list is reordered; numbered ids shift. Set `$key` whenever the items have something that tells them apart.

## At the top of a Page

`$each` beside `$path` turns one Page file into one page per item. The item can be read everywhere in the file, in `$head` as well as in `$body`. `$key` is not written there: the pages are told apart by their `$path`. See [`$path`](../path/) for an example.

## See also

- [`$key`](../key/) and [`$path`](../path/)
- [`$if`](../if/) for showing something for some items only
- [Values](../../values/) for `${…}` and `.length`
- [Types](../../types/) for what a list is
- [Pages](../../files/page/)

<!-- pane -->

## You write

Two loops: the Index repeats a Component per product, and the Component repeats an Element per tag.

@file kw-each index.yaml

@file kw-each components/card.comp.yaml

@file kw-each data/products.data.yaml

## You get

@output kw-each

## When it goes wrong

`of` instead of `in`:

@file kw-each-broken index.yaml

@problems kw-each-broken
