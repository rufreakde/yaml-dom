---
title: "$inputs"
summary: Declares the values a Component or Feature takes from whoever uses it, each with a type.
order: 41
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Component and of a Feature. It is optional: a Component that takes nothing has no `$inputs`.

## The form

`$inputs` is a map from the name of an Input to its declaration. A declaration is short or long:

| Form | Example | Meaning |
|---|---|---|
| Short | `title: string` | A required Input of that type |
| Long | `count: { type: number, default: 0 }` | A map of settings |

The settings of the long form:

| Setting | Value | Meaning |
|---|---|---|
| `type` | `string`, `number`, `boolean`, `list` or `map` | What kind of value is accepted |
| `enum` | A list of values | The value must be one of these. Stands in place of `type` |
| `default` | A value | Used when the Input is not passed |
| `optional` | `true` | The Input may be left out, and is then a missing value |

## Rules

- **An Input is required** unless it has a `default` or is `optional`. Leaving out a required one is an error at the use.
- An optional Input that is not passed is a missing value: `$if` treats it as absent, and an attribute set to it is left out.
- Passing a value of the wrong type, a value outside an `enum`, or an Input that is not declared is an error. Each is reported at the use, with the declaration named.
- Names are camelCase.
- Inside the file, an Input is read as `${name}`; a field of a map as `${name.field}`.

## Passing Inputs

At a use, Inputs are plain keys beneath the name of the Component or Feature:

| Written at the use | Passes |
|---|---|
| `title: Oak Stool` | Text |
| `price: 129` | A number |
| `price: ${product.price}` | The value with its type: a number stays a number, a list a list |
| `title: Made by ${product.maker}` | Text, since `${…}` is part of a longer text |
| `badge: ${product.badge}` | Nothing at all, when the product has no badge |

Keys starting with `$`, which are `$slots` and `$id`, are not Inputs.

## See also

- [Types](../../types/) for each type and what it accepts
- [Values](../../values/) for `${…}`
- [`$if`](../if/) for testing an optional Input
- [`$slots`](../slots/) for passing Components instead of values
- [Components](../../files/component/) and [Features](../../files/feature/)

<!-- pane -->

## You write

Two required Inputs, an `enum` with a default, a number with a default and an optional one.

@file kw-inputs components/card.comp.yaml

The second use passes only what is required:

@file kw-inputs index.yaml

## You get

@output kw-inputs

## When it goes wrong

Three mistakes at the uses: a wrong type, a value outside the `enum`, and a misspelt name. All are reported in one run:

@file kw-inputs-broken index.yaml

@problems kw-inputs-broken
