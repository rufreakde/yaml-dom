---
title: 5. More pages
summary: Add a page for the opening hours and one page for every item on the menu, and link them.
order: 14
group: Tutorial
---

## A Page file

Every page besides the Index is a **Page**: a file in `pages/` that ends in `.page.yaml`. Its name is its address. `pages/hours.page.yaml` becomes `/hours/`.

The hours are data again:

@file cafe-5 data/hours.data.yaml

A table is HTML, so it needs a Component. This one takes the whole list as one Input and loops inside itself:

@file cafe-5 components/openingHours.comp.yaml

`$each` can stand anywhere in a content list. No `$key` is needed here: it only matters for the ids of Components, and these rows are plain Elements.

Now the Page:

@file cafe-5 pages/hours.page.yaml

It is written like the Index: `$import`, `$head`, `$body`. Its `$head` only says what differs. The language, the character set and the viewport come from the Index.

@output cafe-5 hours/index.html

Nothing imports a Page. Every file in `pages/` is built.

## One page per menu item

Each item should have a page with a longer text. Add an `about` field to the menu:

@file cafe-5 data/menu.data.yaml

The Component for such a page:

@file cafe-5 components/itemDetail.comp.yaml

You do not write four Page files. One Page with `$each` at the top is built once per item, and `$path` says where each copy goes:

@file cafe-5 pages/item.page.yaml

`$path: menu/${item.slug}` gives `/menu/flat-white/`, `/menu/cardamom-bun/` and so on. Everything below can read `item`, including the title. This is one of the four:

@output cafe-5 menu/plum-cake/index.html

Leaving out `$path` is an error, because all copies would have the same address:

@problems cafe-5-broken

## Link the pages

A link is an `<a>`, so it is written in a Component. `menuItem` gets an `href` Input and puts the name inside a link:

@file cafe-5 components/menuItem.comp.yaml

The Index builds the address from the same `slug` the Page uses:

@file cafe-5 index.yaml

The header gets a second link. It is added in one place, the Feature, and appears on all six pages:

@file cafe-5 features/frame.feature.yaml

Addresses are written by hand, starting with `/` and ending with `/`. yamldom does not check that a link leads somewhere.

## Next

You have learned that a file in `pages/` is a page, and that `$each` with `$path` at the top of a Page makes one page per item. Everything works and nothing looks good yet; [6. Styles](../tutorial-6-styles/) changes that.
