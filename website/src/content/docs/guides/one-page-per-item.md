---
title: One page per item
summary: Build a page for every entry of a list from a single Page file.
order: 2
pane: Example
---

## Steps

1. Give every item a field that can be part of an address: lowercase, no spaces, unique. It is usually called `slug`.
2. Write one Page file in `pages/` and import the list in it.
3. Put `$each` at the top level of the file, beside `$head` and `$body`, not inside them.
4. Add `$path` beside it, built from the slug.

```yaml
$each: walk in ${walks}
$path: walks/${walk.slug}
```

The Page is then built once per item. Everything in it can read the item: the title in `$head`, and the Inputs passed in `$body`.

## `$path`

`$path` is the address of each copy, without a slash at either end. `walks/${walk.slug}` writes `dist/walks/mill-pond/index.html`, which a web server shows at `/walks/mill-pond/`.

A Page without `$each` may also have a `$path`, to be written somewhere other than under its file name.

Every address must be different. If `$path` does not contain something that differs per item, all copies would land in one place and the build stops; see the failing variant on the right. A looped Page without any `$path` is an error too.

## Linking to the pages

yamldom does not make links for you. Build the same address where you list the items, with a leading and a trailing slash:

```yaml
href: /walks/${walk.slug}/
```

The link is an `<a>` in a Component; the page passes the address as an Input. Because both sides build the address from the same field, they stay in step as long as the pattern is the same in both places. A link that leads nowhere is not reported.

## What the Page file is called

The file name of a looped Page does not appear in any address. It only shows up in the ids of the Components on those pages: `walk-walk-1` is the Component `walk` on the Page `walk`.

## Related

- [`$path`](../../reference/keywords/path/) and [`$each`](../../reference/keywords/each/) in the reference
- [Page files](../../reference/files/page/)
- [Loop over data](../loop-over-data/)

<!-- pane -->

## The Project

@file guide-pages data/walks.data.yaml
@file guide-pages pages/walk.page.yaml
@file guide-pages components/walk.comp.yaml
@file guide-pages index.yaml
@file guide-pages components/walkLink.comp.yaml

## What is built

The Index, with a link to each page:

@output guide-pages

One of the three pages the single Page file produced:

@output guide-pages walks/beacon-hill/index.html

## When the addresses are not different

Here `$path` is the same for every item:

@file guide-pages-broken pages/walk.page.yaml

@problems guide-pages-broken
