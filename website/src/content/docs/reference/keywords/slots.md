---
title: "$slots"
summary: Fills the Slots of a Component or Feature at the place where it is used.
order: 49
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

Under a use of a Component or Feature, beside its Inputs: in the Index, a Page or a Feature. Not in a Component, which uses no Components.

## The form

| Key | Value |
|---|---|
| `$slots` | A map: name of a Slot → a list of uses |

The list is of the same kind as `$body`: uses of Components and Features, `$each` and `$if`.

## Rules

- A name under `$slots` must be a Slot that the Component or Feature has. An unknown name is an error, and the Help lists the Slots there are.
- Not every Slot has to be filled. One left out writes nothing.
- The uses in a list are written at the place of the Slot, in the order given, with nothing added between them.
- Only uses go into a Slot. Text and Elements are written in a Component, and that Component is put into the Slot.
- What fills a Slot is imported by the file that fills it, not by the Component that has the Slot.
- Inputs are values and are written as plain keys; Slots take Components and are written under `$slots`. A use can have both.
- The ids of the uses in a Slot are made from the file that fills it, not from the Component they end up inside: filled from the Index, a `button` is `index-button-1`.

## See also

- [`$slot`](../slot/) for leaving a Slot open
- [`$body`](../body/) for the same kind of list
- [`$inputs`](../inputs/) and [`$id`](../id/), the other things written under a use
- [`$each`](../each/) for filling a Slot from a list

<!-- pane -->

## You write

`card` has the Slots `body` and `actions`. The first use fills both, the second none.

@file kw-slots index.yaml

@file kw-slots components/card.comp.yaml

@file kw-slots components/button.comp.yaml

@file kw-slots components/text.comp.yaml

## You get

@output kw-slots

## When it goes wrong

A Slot name the Component does not have:

@file kw-slots-broken index.yaml

@problems kw-slots-broken
