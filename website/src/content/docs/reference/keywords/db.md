---
title: "$db"
summary: Names the SQLite database a Query file reads its rows from.
order: 33
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Query file, a file in `data/` ending in `.query.yaml`. A Query file holds `$db` and `$query` and nothing else.

## The form

| Key | Value |
|---|---|
| `$db` | The path of a SQLite database file |
| [`$query`](../query/) | The `SELECT` whose rows become the data |

## Rules

- The path is read from the folder that holds `index.yaml`, like every path in a Project. The database usually lies in `data/`, beside the Query file.
- The database is opened **read-only**. A build never changes it.
- It is read once, when the Project is built. The page shows the database as it was at that moment; it does not follow later changes until the next build.
- The SQLite reader is part of yamldom. Nothing else has to be installed.
- A Query file is imported and used exactly like a Data file, so a Project can move from one to the other without changing a Component.

## See also

- [`$query`](../query/) for the other key of the file
- [`$import`](../import/) for giving the rows a name
- [`$each`](../each/) for showing one thing per row
- [Query files](../../files/query-file/)

<!-- pane -->

## You write

The database `data/shop.sqlite` has a table `products` with three rows.

@file kw-db data/products.query.yaml

@file kw-db index.yaml

@file kw-db components/row.comp.yaml

@file kw-db components/list.comp.yaml

## You get

@output kw-db

## When it goes wrong

A path to a file that is not there:

@file kw-db-broken data/products.query.yaml

@problems kw-db-broken
