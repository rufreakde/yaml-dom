---
title: Data file
summary: A Data file holds the values a page shows - a list of products, the opening hours, the entries of a menu - as plain YAML with no yamldom keywords in it.
order: 14
group: Files
pane: Example
---

## What it is

A Data file is a file in `data/` whose name ends in `.data.yaml`. It is ordinary YAML: a map, or a list of items, holding text, numbers, switches and further maps and lists. There is nothing of yamldom in it, so it can be written by hand, by a script, or exported from another system.

A Data file keeps content apart from layout. The same Component shows whatever data it is given, and a change of content is a change in one file.

## Using it

A Data file is imported under a name like anything else, and that name is then a value:

```yaml
$import:
  products: data/products.data.yaml
```

| Written | Reads |
|---|---|
| `${products}` | The whole file, as the list or map it is |
| `${products.length}` | The number of items, when the file is a list |
| `${shop.name}` | One entry, when the file is a map |
| `$each: product in ${products}` | Each item in turn |

- The Index, a Page, a Feature and a Component can each import a Data file. A file reads only the data it imports itself; to hand data on, pass it as an Input.
- A Data file exported by a [Package](../package/) is read through the Package's name: `${ui.prices}`.
- The file is read when the site is built. What the pages show is the data as it was then.

## What may be inside

Anything YAML can write. What yamldom makes of the values is described under [Types](../../types/); the points that matter in data:

- **Items need not all have the same fields.** A field an item lacks is a missing value where that item is shown, and nothing is reported. A field that *no* item has is reported as a warning where it is read, because it is usually a misspelt name. See [Values](../../values/).
- An empty value (`badge:` with nothing after it) is a missing value too.
- Quote text that YAML would read as something else: `"5"`, `"true"`, a date such as `"2024-01-31"`, and anything with a colon followed by a space.
- `${…}` is not read inside a Data file. The text arrives as it is written.
- A Data file may not be empty.
- Do not start keys with `$`. That prefix belongs to yamldom's own keywords.

For a list that a loop will run over, give every item a field that differs from item to item, such as `id` or `slug`. It serves as the loop's `$key` and, in a looped Page, as part of the address.

## Data from a database

A [Query file](../query-file/) is used in exactly the same way, but its items are the rows of a database query. A Project can move from one to the other by changing one import line.

<!-- pane -->

## A map with a list inside

@file ref-data data/shop.data.yaml

The Index reads single entries and passes the list on:

@file ref-data index.yaml

@file ref-data components/list.comp.yaml

Only the mug has a `badge`; for the stool that place stays empty:

@output ref-data

## A path that does not exist

@file ref-data-broken index.yaml

The file that was meant is then left over, which the warning points out:

@problems ref-data-broken
