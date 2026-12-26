---
title: "$preview"
summary: Names the sets of Inputs a Component is shown with when previews are built. It has no effect on the site.
order: 44
group: Keywords
tags: [keyword]
pane: Example
---

## Where it may be written

At the top of a Component file. Nowhere else.

## The form

| Key | Value | |
|---|---|---|
| `$preview` | a map | one entry per way of showing the Component |
| a name of yours | a map of Inputs | the Inputs for that entry, written as at a use |
| `$width` | a number of pixels | optional, inside an entry: show the Component no wider than this |

## Rules

- Each entry is checked like a use of the Component: an unknown Input, a missing required one or a wrong type is a Problem, and it points at the entry.
- `$width` is not an Input and is not passed to the Component.
- An entry may be empty when the Component takes no Inputs, or only optional ones.
- Slots are left unfilled in a preview.
- A Component without `$preview` is still previewed, once, with values made up from the types of its Inputs.
- `yamldom build` and `yamldom check` ignore what is inside `$preview`. It is read by `yamldom preview` and `yamldom snapshot`.

## See also

- [See what a change did](../../../guides/previews-and-snapshots/): previews, snapshots and comparing them
- [`$inputs`](../inputs/)
- [Component](../../files/component/)

<!-- pane -->

## You write

@file kw-preview components/productCard.comp.yaml

## You run

```sh
yamldom preview
```

## You get

A page at `previews/productCard/` that shows the Component once per entry, under the entry's name:

<img src="../../../img/preview-productCard.png" alt="The preview page of productCard: the card shown twice, once plain and once with a Sale badge" loading="lazy" />
