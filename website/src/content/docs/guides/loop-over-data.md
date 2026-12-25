---
title: Loop over data
summary: Repeat a Component, or a piece of HTML inside a Component, once for every item of a list.
order: 1
pane: Example
---

## Steps

1. Put the list into a Data file in `data/`, ending in `.data.yaml`. Each item is a map with the same fields.
2. Import the file. The import name stands for the list.
3. Write `$each: <name> in ${<list>}` where the repetition should be, with what to repeat under `$content`.
4. In a page or a Feature, add `$key` with a value that differs per item.

```yaml
- $each: plant in ${plants}
  $key: plant.id
  $content:
    - plantCard:
        name: ${plant.name}
```

## Where a loop can stand

`$each` is an item of a content list. It works in three places:

- **In the Index, a Page or a Feature**, where it repeats Components. This is the second half of the example's `index.yaml`.
- **In a Slot fill**, under `$slots`, in the same way.
- **Inside a Component**, where it repeats Elements. The list then arrives as an Input of type `list`. This is `plantList` in the example.

Which to choose: loop in the page when each item is a Component of its own; pass the list in when the items are rows of one piece of HTML, such as `<li>` or `<tr>`.

## Reading an item

Inside the loop, the name before `in` is the current item. A dot reaches a field: `${plant.name}`. A value that is exactly one `${…}` keeps its type, so a number stays a number. Inside longer text it becomes text: `", ${plant.light}"`.

`${plants.length}` is the number of items. It is the only thing yamldom computes from a list: there is no sorting, no filtering by size and no index of the current item. Put the list in the order you want it shown.

## `$key`

The id of each repeated Component ends in the key's value: `index-plantCard-fern`. Use a field that is unique and does not change, such as a slug or a database id. It is written without `${…}`: `plant.id`.

`$key` may be left out. The Components are then numbered in order (`index-plantCard-1`, `-2`, …), and an id moves to another item when the list changes. Inside a Component a loop repeats plain Elements, which get no id, so `$key` has no use there.

Two items with the same key are an error; the failing variant on the right shows it.

## Related

- [`$each`](../../reference/keywords/each/) in the reference
- [One page per item](../one-page-per-item/), for a loop that makes whole pages
- [Show something only sometimes](../conditions/), for leaving items out
- [Read from a SQLite database](../sqlite/), for a list that comes from a database

<!-- pane -->

## The Project

@file guide-loop data/plants.data.yaml
@file guide-loop index.yaml
@file guide-loop components/plantList.comp.yaml
@file guide-loop components/plantCard.comp.yaml

## What is built

@output guide-loop

## When two items share a key

Here the third plant was given the id `fern` as well:

@file guide-loop-broken data/plants.data.yaml

@problems guide-loop-broken
