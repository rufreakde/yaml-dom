---
title: "$query"
summary: The SELECT statement of a Query file; its rows are the data the file stands for.
order: 45
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Query file, a file in `data/` ending in `.query.yaml`, beside `$db`. A Query file holds these two keys and nothing else.

## The form

| Key | Value |
|---|---|
| [`$db`](../db/) | The path of a SQLite database file |
| `$query` | One SQL `SELECT` statement |

## What the rows become

The value of the file is a list with one item per row. Each item is a map from column name to value:

| In the database | In the page |
|---|---|
| A number | A number |
| Text | Text |
| `NULL` | A missing value: `$if` treats it as absent, and an attribute set to it is left out |

A column is read by its name: with `product` as one row, `${product.name}`. Give a computed column a name with `AS`.

## Rules

- **Only `SELECT`.** Any other statement is an error, and the database is opened read-only besides.
- Everything SQL can do in a `SELECT` is available: `WHERE`, `ORDER BY`, joins, `AS`. Sorting, filtering and arithmetic belong here, since yamldom itself has none.
- The query runs once, at build time. The result is a snapshot.
- The order of the rows is the order of the list, so state it with `ORDER BY`.

## See also

- [`$db`](../db/) for the other key of the file
- [`$each`](../each/) and [`$key`](../key/) for showing one thing per row
- [`$if`](../if/) for a column that may be `NULL`
- [Query files](../../files/query-file/)

<!-- pane -->

## You write

The table has three products; the query keeps those under 200 and sorts them by price. `badge` is `NULL` for the mug.

@file kw-query data/products.query.yaml

@file kw-query index.yaml

@file kw-query components/row.comp.yaml

## You get

@output kw-query

## When it goes wrong

A statement that would change the database:

@file kw-query-broken data/products.query.yaml

@problems kw-query-broken
