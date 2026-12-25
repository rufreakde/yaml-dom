---
title: Read from a SQLite database
summary: Fill a page with the rows of a query, read from a local database file when the site is built.
order: 7
pane: Example
---

## Steps

1. Put the database file into `data/`.
2. Beside it, write a **Query file** ending in `.query.yaml`. It has exactly two keys: the database and a `SELECT`.

   ```yaml
   $db: data/dairy.sqlite
   $query: SELECT slug, name, milk, price, note FROM cheeses ORDER BY position
   ```

3. Import the Query file and loop over it, exactly as with a Data file.

Nothing else is installed. The reader for SQLite is part of yamldom.

## What you get

The import name stands for the list of rows. Each row is a map with the column names as keys, so `${row.name}` reads the column `name`.

- Numbers stay numbers and text stays text. A `number` Input accepts a numeric column directly.
- `NULL` is a missing value. Pass it to an `optional` Input and test it with `$if`, as the example does with `note`.
- To rename a column, use `AS` in the query: `SELECT title AS name`.

Sorting, filtering, joining and calculating are done in the query. That is the place for everything yamldom itself cannot do with a list.

## It is a snapshot

The database is read once, during the build. The built pages show what was in it at that moment and do not change until the next build. The database file is not copied into `dist/`, and nothing on the web server talks to it.

The file is opened read-only, and `$query` must be a `SELECT`.

## Making the example's database

The example's table and rows are in `data/seed.sql`, shown on the right. The database file was made from it once, with Python's built-in `sqlite3`, from the Project's folder:

```sh
python -c "import sqlite3; db = sqlite3.connect('data/dairy.sqlite'); db.executescript(open('data/seed.sql').read()); db.close()"
```

The `sqlite3` command-line program does the same: `sqlite3 data/dairy.sqlite < data/seed.sql`. Any tool that writes a SQLite file will do; yamldom only reads the result.

## Moving between a Data file and a database

A Query file and a Data file are used in the same way. A Project can start with `cheeses.data.yaml` and later change the one import line to `cheeses.query.yaml`, as long as the column names match the field names. No Component changes.

## Related

- [Query files](../../reference/files/query-file/)
- [Loop over data](../loop-over-data/)
- [Show something only sometimes](../conditions/)

<!-- pane -->

## The Project

@file guide-sqlite data/seed.sql
@file guide-sqlite data/cheeses.query.yaml
@file guide-sqlite index.yaml
@file guide-sqlite components/cheese.comp.yaml

## What is built

Three rows, three Components. The second row's `note` is `NULL`, so its last paragraph is left out.

@output guide-sqlite

## When the query is wrong

The table is called `cheeses`, and the query asks for `cheese`:

@problems guide-sqlite-broken
