---
title: "$if"
summary: Writes content only when a value is there, or when two values are equal, decided when the Project is built.
order: 39
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

As an item of a list, in a Component (around Elements and text) and in a Feature, the Index and a Page (around uses).

## The form

| Key | Value | |
|---|---|---|
| `$if` | A test | See below |
| [`$content`](../content/) | A list | Written when the test holds |
| [`$else`](../else/) | A list | Optional. Written when it does not |

The test has one of two forms:

| Test | Holds when |
|---|---|
| `${badge}` | The value is there |
| `${stock} == low` | Both sides are the same text |
| `${stock} != low` | They are not |

## A value on its own

The test asks whether the value is there. These count as **absent**:

| Value | |
|---|---|
| A missing value | An optional Input that was not passed, a field an item does not have, a `NULL` from a database |
| `false` | |
| Empty text | `""` |
| An empty list | `[]` |

Everything else is there, including the number `0`.

## Two values compared

- The operator is `==` or `!=`, with a space on each side.
- Each side is a `${…}` or a literal. A literal may be written bare, or in single or double quotes, which it needs when it has spaces: `${plan} == "pay as you go"`.
- **Both sides are compared as text.** The number `3` and the text `"3"` are equal. A missing value compares as empty text.

## Nothing else

Equality is the only comparison. There is no `<` or `>`, no `and`, `or` or `not`, and no arithmetic; [the decision record](../../../background/decisions/0006-equality-and-length-only/) says why. A value that needs computing is supplied ready-made, from the data or from a `SELECT`.

A test that is in neither form is an error. `$if: ${stock} > 3`, `${a} and ${b}`, or `==` written without a space on each side are each reported, with a Help that shows what to write instead.

To combine two tests, put one `$if` inside the `$content` of another.

## Rules

- `$content` and `$else` are always lists.
- Only the branch that holds reaches the page. The decision is made at build time; nothing is hidden in the browser.
- A name in the test must exist. Testing a field that some items lack is fine and is what `$if` is for; a name that is not declared at all is an error.

## See also

- [`$else`](../else/) for the other branch
- [`$each`](../each/), where `$if` picks items out of a list
- [`$inputs`](../inputs/) for optional Inputs
- [Values](../../values/) for missing values and `.length`
- [Types](../../types/)

<!-- pane -->

## You write

One test for presence and two comparisons. The mug has no `badge`.

@file kw-if components/card.comp.yaml

@file kw-if index.yaml

@file kw-if data/products.data.yaml

## You get

@output kw-if

## When it goes wrong

A misspelt name in the test. The Help lists what can be read at that place, each with a value from the first use:

@file kw-if-broken components/card.comp.yaml

@problems kw-if-broken
