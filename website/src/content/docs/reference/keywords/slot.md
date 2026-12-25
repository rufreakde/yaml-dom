---
title: "$slot"
summary: Leaves a named gap in a Component or Feature, for whoever uses it to fill with Components and Features.
order: 48
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

| In | As |
|---|---|
| A Component | An item of a content list, anywhere inside `$root` |
| A Feature | An item of its `$content`, or of a Slot it fills in something it uses |

It is not allowed in the Index or a Page: those fill Slots and leave none.

## The form

| Written | Meaning |
|---|---|
| `- $slot: actions` | A Slot named `actions` at this place |

## Rules

- The name is camelCase and yours to choose. A Component or Feature may have several Slots, each with its own name.
- A Slot is filled at a use, under [`$slots`](../slots/), with Components and Features. Text and Elements cannot be put into a Slot directly.
- **A Slot that is not filled writes nothing.** There is no fallback content, and leaving a Slot empty is not an error.
- A Slot is how a Component contains another Component without knowing it. A Component file never names another Component; it leaves a Slot, and a Feature, the Index or a Page decides what goes there.
- **Passing a Slot on.** A Feature can put a `$slot` of its own inside a Slot it fills. Whoever uses the Feature then fills that. A page frame is written once this way: the Feature fills header and footer itself, and passes the middle on.
- A Component's stylesheet does not reach what is placed in its Slots. What is placed there is styled by its own Component.

## See also

- [`$slots`](../slots/) for filling a Slot
- [`$content`](../content/) for the list a Slot sits in
- [`$inputs`](../inputs/) for passing values instead of Components
- [`$style`](../style/) for why styles stop at a Slot
- [Components](../../files/component/) and [Features](../../files/feature/)

<!-- pane -->

## You write

A Component with two Slots:

@file kw-slot components/panel.comp.yaml

A Feature that fills `actions` itself and passes `body` on as a Slot of its own, `main`:

@file kw-slot features/frame.feature.yaml

The Index fills `main`:

@file kw-slot index.yaml

@file kw-slot components/note.comp.yaml

## You get

@output kw-slot

## When it goes wrong

A `$slot` in the Index:

@file kw-slot-broken index.yaml

@problems kw-slot-broken
