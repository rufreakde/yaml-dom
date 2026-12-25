---
title: "$state"
summary: Values declared once in the Index that every file of the Project can read, without passing them along as Inputs.
order: 50
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of the Index, once. A Page, a Feature and a Component cannot declare State; they read it.

## The form

| Key | Value |
|---|---|
| `$state` | A map: name of an entry → a value |

A value is text, a number, `true` or `false`, a list or a map.

## Reading it

| Written | Reads |
|---|---|
| `${state.brand}` | The entry `brand` |
| `${state.shop.city}` | A field of an entry that is a map |
| `${state.links.length}` | The number of items of an entry that is a list |
| `$each: link in ${state.links}` | Each item in turn |

State can be read in the Index, in every Page, Feature and Component of the Project, and in `$head`.

## Rules

- Names are camelCase.
- State is fixed when the Project is built. It is not something the browser changes; the built page holds the values as plain text.
- An entry that does not exist is an error. A field that an entry does not have is a warning: the place is always empty.
- **Not visible inside a Package.** A Component or Feature that comes from a Package cannot read the State of the Project using it, so that a Package works the same everywhere. It declares Inputs, and the Project passes the values in, from its State if it likes: `brand: ${state.brand}`.
- State is for what the whole site shares: its name, navigation, contact details. A value only one Component needs is clearer as an Input, and a long list belongs in a Data file.
- Everything in a built page is public. Do not put a password or key into State.

## See also

- [Values](../../values/) for `${…}` in general
- [`$inputs`](../inputs/) for values passed to one use
- [`$export`](../export/) for Packages
- [`$head`](../head/), where Design tokens, the style counterpart of State, are declared
- [The Index](../../files/index-file/)

<!-- pane -->

## You write

@file kw-state index.yaml

The Component reads State directly. Neither the Feature nor the Index passes anything:

@file kw-state components/footer.comp.yaml

@file kw-state features/page.feature.yaml

## You get

@output kw-state

## When it goes wrong

A field the entry does not have, which is a warning, and an entry that does not exist, which is an error:

@file kw-state-broken components/footer.comp.yaml

@problems kw-state-broken
