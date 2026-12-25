---
title: Page
summary: A Page file describes one further page of the site, or one page per item of a list. It is put together like the Index and inherits the Index's head.
order: 11
group: Files
pane: Example
---

## What it is

Every page besides the main one is a Page: a file in `pages/` whose name ends in `.page.yaml`. Nothing imports a Page. Every Page file found in `pages/` is built, and each is written to a folder of its own so that its address ends in a slash:

| Source | Written to | Address |
|---|---|---|
| `index.yaml` | `dist/index.html` | `/` |
| `pages/cart.page.yaml` | `dist/cart/index.html` | `/cart/` |
| `pages/shop/sale.page.yaml` | `dist/sale/index.html` | `/sale/` |

The address comes from the file's name, not from the subfolder it sits in. To choose the address, set `$path`.

## What a Page may hold

| Keyword | Holds |
|---|---|
| [`$import`](../../keywords/import/) | What this Page uses. A Page has its own imports; it does not see the Index's |
| [`$head`](../../keywords/head/) | Only what differs from the Index's head |
| [`$body`](../../keywords/body/) | What the Page shows, exactly as in the Index |
| [`$path`](../../keywords/path/) | Where the Page is written |
| [`$each`](../../keywords/each/) | Makes the file produce one page per item |

What it shares with the Index without writing anything: State, the Design tokens, the fonts, the Reset, and the config file.

## What a Page may not hold

- **`$state`.** State is declared once, in the Index, and a Page reads it as `${state.name}`.
- **`reset`, `tokens` and `fonts` in its `$head`.** They style the whole site, so they are set in the Index only.
- **Elements and text.** Like the Index, a Page is made of Components and Features.

A Page cannot be imported, and a Package cannot export one. What two pages have in common is put into a Feature that both use.

## `$path`

The address of the Page below the site's root, without `index.html`: `$path: shop/sale` writes `dist/shop/sale/index.html`, reached at `/shop/sale/`. Slashes at either end are ignored. Without `$path` the address is the file's name.

Two pages that end up at the same address are an error, as is a Page whose address is the root, which belongs to the Index.

## `$each`

`$each` at the top of a Page file, in the form `item in ${list}`, builds the whole file once for every item of the list. Inside the file, the item can be read everywhere: in `$path`, in `$head` and in `$body`.

- `$path` is required beside `$each`, and it must contain something that differs per item, or two pages would land on the same address.
- The list is usually a Data file or Query file the Page imports.
- An empty list produces no pages.

This is how a product page, an article page or a profile page is written once and built for every entry in the data.

## How the head is inherited

A Page's `$head` starts as a copy of the Index's and is then changed key by key by what the Page writes:

| Key | In a Page |
|---|---|
| `title`, `lang`, `dir`, `charset`, `base` | Replaces the Index's value |
| `meta` as a map | Merged per name: a name the Index also has is replaced, a new one is added, the others stay |
| `meta` as a list | Added to the Index's |
| `link` | Replaces the Index's whole list |
| `script` | Replaces the Index's whole list |
| `reset`, `tokens`, `fonts` | Not allowed; always the Index's |

A Page with no `$head` at all has exactly the Index's head.

Addresses that yamldom writes itself, such as the link to `styles.css`, Component scripts and the files of `fonts`, are adjusted to the depth of the Page (`../styles.css`). Addresses you write in `link`, `script` and in Components are written as they stand, so begin them with `/`.

## Ids

Generated ids begin with the name of the document: `index` for the Index, the file's name for a Page. A Component used in `pages/about.page.yaml` gets an id such as `about-hello-1`. See [Generated HTML](../../output/generated-html/).

<!-- pane -->

## The Index, a Page and a looped Page

The Index sets the head that all pages start from:

@file ref-page index.yaml

`about` changes the title and one `meta` entry. `lang`, the viewport and the tokens are inherited:

@file ref-page pages/about.page.yaml

@output ref-page about/index.html

One file, one page per product:

@file ref-page pages/product.page.yaml

@file ref-page data/products.data.yaml

@output ref-page products/oak-stool/index.html

## What a Page may not do

`$state` and `tokens` in a Page:

@file ref-page-broken pages/about.page.yaml

`$each` without `$path`:

@file ref-page-broken pages/product.page.yaml

@problems ref-page-broken
