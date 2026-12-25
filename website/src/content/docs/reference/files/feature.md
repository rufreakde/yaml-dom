---
title: Feature
summary: A Feature arranges Components and other Features into a larger part of a page, such as a price list or the frame around every page. It holds no HTML of its own.
order: 13
group: Files
pane: Example
---

## What it is

A Feature is a file in `features/` whose name ends in `.feature.yaml`. Where a Component says *what HTML a piece is made of*, a Feature says *which pieces go together*: this card once per plan, with that button in its Slot. It leaves no Element of its own in the page; only the Components inside it do.

| Keyword | Holds | |
|---|---|---|
| [`$content`](../../keywords/content/) | The list of Components and Features it is made of | the point of the file |
| [`$import`](../../keywords/import/) | The Components, Features, Data files and Packages it uses | optional |
| [`$inputs`](../../keywords/inputs/) | The values a user passes | optional |
| [`$script`](../../keywords/script/) | A script loaded on every page that uses the Feature | optional |

A Feature is used like a Component: by its import name in an Index, a Page or another Feature, with its Inputs beneath it.

## `$content`

A list. Each item is one of:

| Item | Written |
|---|---|
| A use of a Component or Feature | its import name, with Inputs, `$slots` and `$id` beneath it |
| A condition | `- $if: …` with `$content`, and `$else` if wanted |
| A loop | `- $each: item in ${list}` with `$key` and `$content` |
| A Slot | `- $slot: name` |

Elements and text are not allowed. A heading that a Feature needs is a Component with a heading in it.

## Inputs and Slots of a use

Under a use, plain keys are Inputs: `title: ${plan.name}`. Slots are filled under [`$slots`](../../keywords/slots/), a map from the Slot's name to a list of uses. [`$id`](../../keywords/id/) sets the id of a Component by hand; it cannot be set on a Feature, which has no Element to carry it.

## `$inputs`

Declared and checked exactly as in a Component: a name and a type, required unless it has a `default` or is `optional`. See [Types](../../types/). A Feature typically takes the data it lays out, as a `list` or a `map`.

## Features in Features

A Feature may use other Features, to any depth. A Feature that ends up using itself, directly or through others, is an error.

## `$slot`

A Feature can leave openings of its own. `- $slot: main` in its `$content`, or inside a Slot it fills in one of its Components, marks the place; the user fills it under `$slots` exactly as with a Component.

This is how the frame of a site is written once: a Feature puts the header and footer around a Slot, and every page uses the Feature and fills the Slot with its own content.

## `$script`

A Feature may name a script, as a Component can: `$script: scripts/pricing.js`. It is loaded once on every page that uses the Feature. This is the place for behaviour that spans several Components, which no single one of them should own.

A Feature has no `$style`. Styles belong to Components.

## Loops and ids

A loop in a Feature usually repeats Components, and every Component in a page needs an id of its own. With `$key`, the ids are built from the key's value: `index-pricing-card-pro`. Without it they are numbered. The key must be there on every item and differ from item to item. [Generated HTML](../../output/generated-html/) has the rules.

<!-- pane -->

## A price list inside a frame

`pricing` repeats a card per plan and owns a script:

@file ref-feature features/pricing.feature.yaml

`shell` is the frame: it fills the `header` Slot of a Component itself and passes its own `main` Slot on:

@file ref-feature features/shell.feature.yaml

@file ref-feature components/frame.comp.yaml

The Index uses the frame and puts the price list into it:

@file ref-feature index.yaml

Neither Feature left an Element behind; the ids show which Feature each Component came from:

@output ref-feature

## An Element in a Feature

@file ref-feature-broken features/pricing.feature.yaml

@problems ref-feature-broken
