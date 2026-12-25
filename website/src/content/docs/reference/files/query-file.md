---
title: Query file
summary: A Query file is data read from a SQLite database when the site is built. Its rows are used exactly like the items of a Data file.
order: 15
group: Files
pane: Example
---

## What it is

A Query file is a file in `data/` whose name ends in `.query.yaml`. It holds two keywords and nothing else:

| Keyword | Holds |
|---|---|
| [`$db`](../../keywords/db/) | The path of a SQLite database file, from the top of the Project |
| [`$query`](../../keywords/query/) | One `SELECT` statement |

Both are required. When the site is built, yamldom opens the database, runs the query, and the rows become the data.

## What the data looks like

The value of a Query file is a list with one item per row, in the order the query returns them. Each item is a map from column name to value.

| In the database | In yamldom |
|---|---|
| an integer or a real number | a number |
| text | text |
| `NULL` | a missing value: the field is not there for that row |

Name the columns in the query the way the Components expect them. `SELECT title AS name` gives a field `name`.

Because `NULL` is a missing value, it behaves like a field left out of a Data file: an attribute given it is left out, and `$if: ${item.badge}` does not hold. See [Values](../../values/).

## Using it

Exactly like a [Data file](../data-file/): import it under a name, then read `${products}`, `${products.length}`, or loop over it. A Component cannot tell whether its list came from a Data file or a database, so a Project can start with a Data file and move to a database later by changing one import line.

## `$db`

The database is a file in the Project, usually under `data/`. The path is written from the folder that holds `index.yaml`. The file is opened read-only; yamldom never changes it.

The SQLite reader is part of yamldom. Nothing has to be installed, and no database server is involved.

## `$query`

One statement that starts with `SELECT` (or `WITH`). Anything that would change the database is refused before the database is even opened. A query the database rejects, such as one naming a table that does not exist, is an error that shows what SQLite said.

Joins, `WHERE`, `ORDER BY` and SQLite's functions all work, so sorting, filtering and formatting that yamldom itself does not do can be done here.

## A snapshot, not a live view

The query runs once per build. The pages show the database as it was at that moment and do not change until the site is built again. yamldom is build-time only: no query runs when a visitor opens a page.

<!-- pane -->

## Rows as data

@file ref-query data/products.query.yaml

The table has three rows; only the mug has a `badge`, the other two hold `NULL`:

| position | slug | name | price | badge |
|---|---|---|---|---|
| 1 | oak-stool | Oak Stool | 129 | NULL |
| 2 | clay-mug | Clay Mug | 18 | New |
| 3 | linen-towel | Linen Towel | 9.5 | NULL |

@file ref-query index.yaml

@file ref-query components/list.comp.yaml

The rows arrive in the order of `position`, and `$if` skips the badge where it is `NULL`:

@output ref-query

## A query that is not a SELECT

@file ref-query-broken data/products.query.yaml

@problems ref-query-broken
