---
title: "$path"
summary: The address of a Page. With $each beside it, the address of each page the loop writes.
order: 44
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Page. Not in the Index, whose address is always the root of the site.

## The form

| Key | Value |
|---|---|
| `$path` | Folders separated by `/`: `legal/terms`, `products/${product.slug}`. It names a folder, never a file; the page is the `index.html` inside it |

## Where a Page is written

| Page file | `$path` | Written to | Address |
|---|---|---|---|
| `pages/about.page.yaml` | none | `dist/about/index.html` | `/about/` |
| `pages/terms.page.yaml` | `legal/terms` | `dist/legal/terms/index.html` | `/legal/terms/` |
| `pages/product.page.yaml` with `$each` | `products/${product.slug}` | `dist/products/stool/index.html`, `dist/products/mug/index.html` | `/products/stool/`, `/products/mug/` |

## Rules

- Without `$path`, a Page's address is its file name without `.page.yaml`. A subfolder of `pages/` is not part of it: `pages/shop/cart.page.yaml` is `/cart/`.
- **A Page with `$each` must have `$path`.** Build it from a value that differs per item, so that every page gets an address of its own.
- Two pages that end up at the same address are an error, so a looped Page whose `$path` does not use the item fails.
- The path may use `${…}`: the loop's item, State, imported data.
- The path changes only where the page is written. Ids inside the page still start with the Page file's name: `product-heading-1`.

## See also

- [`$each`](../each/) for the loop at the top of a Page
- [`$head`](../head/), which can read the item, for a title per page
- [Project structure](../../project-structure/) for where files are written
- [Pages](../../files/page/)

<!-- pane -->

## You write

One Page file that becomes a page per product, and one Page with a fixed address of its own.

@file kw-path pages/product.page.yaml

@file kw-path data/products.data.yaml

@file kw-path pages/terms.page.yaml

## You get

@output kw-path products/stool/index.html

@output kw-path products/mug/index.html

@output kw-path legal/terms/index.html

## When it goes wrong

`$each` without `$path`:

@file kw-path-broken pages/product.page.yaml

@problems kw-path-broken
