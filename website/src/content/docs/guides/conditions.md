---
title: Show something only sometimes
summary: Leave a piece of a page in or out with $if, depending on whether a value is there or what it is.
order: 3
pane: Example
---

## Is a value there

`$if` is an item of a content list, like `$each`. With a single value it asks whether that value is present. What is under `$content` is written only if it is.

```yaml
- $if: ${badge}
  $content:
    - span: ${badge}
```

These count as absent: a missing value, `false`, empty text and an empty list. Everything else is present, including the number `0`.

A missing value is the common case. An item of a Data file that has no `badge` field passes nothing for `badge: ${item.badge}`, and the Component declares the Input as `optional` so that this is allowed. A boolean Input with `default: false`, like `soldOut` in the example, works the same way for yes-or-no values.

## Is a value equal to something

Two values with `==` or `!=` between them are compared:

```yaml
- $if: ${cover} != paper
- $if: ${item.shelf} == ${state.shelf}
```

Each side is a `${…}` or a word written out. Quotes around a word are optional. The comparison is on text, so the number `7` equals the text `7`.

## `$else`

`$else` sits beside `$if` and `$content` and holds what is shown otherwise:

```yaml
- $if: ${soldOut}
  $content:
    - p: Sold out
  $else:
    - p: ${price} EUR
```

There is no "else if". For more than two cases write several `$if` items one after the other, each with its own comparison.

## Filter inside a loop

A list cannot be filtered before it is looped over. Loop over all of it and put an `$if` around the content:

```yaml
- $each: item in ${books}
  $key: item.id
  $content:
    - $if: ${item.shelf} == ${state.shelf}
      $content:
        - book:
            title: ${item.title}
```

In the example, the shelf to show is a State entry: a value declared under `$state` in the Index and read as `${state.shelf}` anywhere in the Project.

## What `$if` cannot do

There is no `<` or `>`, no `and`, `or` or `not`, and no arithmetic. This is deliberate: a page stays a description, and decisions that need calculation are made where the data is made.

- **Greater or smaller**: add a ready-made field to the data, such as `onSale: true`, and test that.
- **Both of two things**: put one `$if` inside the `$content` of another.
- **Not present**: use `$else`, and leave `$content` as an empty list `[]`.

A line such as `$if: ${price} > 20` is an error: yamldom says that `$if` does not know `>` and shows what to do instead.

## Attributes need no `$if`

An attribute whose value is missing or `false` is left out by itself. `ariaCurrent: ${current}` writes the attribute only for the use that passes `current`.

## A misspelled name

A lone `$if: ${item.sale}` on a field that no item has is taken as "absent" without a warning, since asking whether it is there is what the test is for. In a comparison, such a field is reported with a warning. A name that does not exist at all, such as a misspelled Input, is an error, as on the right.

## Related

- [`$if`](../../reference/keywords/if/) in the reference
- [Values](../../reference/values/), for missing values
- [Loop over data](../loop-over-data/)

<!-- pane -->

## The Project

@file guide-conditions data/books.data.yaml
@file guide-conditions components/book.comp.yaml
@file guide-conditions index.yaml
@file guide-conditions components/heading.comp.yaml

## What is built

Only the two books on the nature shelf are shown. The first has a badge and a price. The second is a hardback and sold out, so it has no badge and no price.

@output guide-conditions

## When a name is misspelled

`${bagde}` instead of `${badge}` in the Component:

@problems guide-conditions-broken
