---
title: Types
summary: The types an Input and an attribute can have, how YAML decides what type a value is, and what each type turns into in the HTML.
order: 3
pane: Example
---

## What YAML reads as what

A value has a type as soon as YAML has read it, before yamldom looks at it.

| Written | Type | Notes |
|---|---|---|
| `Oak Stool`, `yes`, `off` | text | Anything that is none of the rows below |
| `"5"`, `'true'` | text | Quotes always make text |
| `5`, `9.5`, `-3`, `1e3`, `0x10` | number | Written into the page in plain decimal form: `1000`, `16` |
| `true`, `false` | boolean | Only these two words, in lowercase |
| `- a` items, or `[a, b]` | list | |
| nested `name: value` lines, or `{ a: 1 }` | map | |
| nothing, `~`, `null` | the missing value | See below |
| `2024-01-31` | a timestamp | Not a type yamldom has a use for. Quote dates: `"2024-01-31"` |
| `${name}` alone | whatever `name` holds | The value keeps its type |
| `Hello ${name}` | text | `${…}` inside longer text always gives text |

The last two rows are explained under [Values and ${…}](../values/).

## Input types

An Input is a value that a Component or Feature declares under [`$inputs`](../keywords/inputs/) and that its user passes.

| Type | Accepts | Example of a use |
|---|---|---|
| `string` | text | `title: Oak Stool` |
| `number` | a whole or decimal number | `price: 129` |
| `boolean` | `true` or `false` | `featured: true` |
| `list` | a list of anything | `tags: [oak, handmade]` |
| `map` | a map of anything | `owner: { name: Ada }` |
| `enum` | exactly one of the texts listed | `size: large` |

A declaration has a short and a long form:

| Written | Meaning |
|---|---|
| `title: string` | Short form: only the type. The Input is required |
| `count: { type: number, default: 0 }` | With a default, used when the Input is not passed |
| `badge: { type: string, optional: true }` | Optional: when not passed, it is the missing value |
| `size: { enum: [small, large] }` | One of the listed texts. `type` is not written |
| `size: { enum: [small, large], default: small }` | An enum with a default |

The long form takes `type`, `enum`, `default` and `optional`, and nothing else.

Rules:

- An Input is **required** unless it has a `default` or is `optional`. Leaving out a required Input is an error.
- Passing an Input that is not declared is an error.
- Passing a value of the wrong type is an error. Nothing is converted: `5` is not accepted as a `string`, and `"5"` is not accepted as a `number`.
- Passing the missing value is the same as not passing the Input: the default applies, an optional Input stays missing, and a required one is an error.
- `list` and `map` say nothing about what is inside. What a Component reads from the items is checked when it reads it.

## Attribute types

Every Element has a Spec that gives each attribute a type. The Standard library does this for HTML, SVG and MathML; in a [Spec](../files/spec/) of your own you write the types yourself.

| Type | Accepts | Written into the HTML |
|---|---|---|
| `string` | text or a number | `class="card"`, `value="3"` |
| `number` | a number, or text that is one | `width="18"` |
| `boolean` | `true` or `false` | `true`: the bare attribute, `required`. `false`: left out |
| `any` | anything | Text and numbers as they are; `true` and `false` as for `boolean` |
| `enum` | one of the listed texts, upper or lower case | `type="button"`. `true` and `false` are written out when the list has them: `draggable="true"` |

An attribute in a Spec also has a short and a long form:

| Written | Meaning |
|---|---|
| `href: string` | Short form |
| `size: { enum: [small, large] }` | An enum |
| `userId: { type: string, required: true }` | The Element may not be written without it |
| `viewBox: { type: string, name: viewBox }` | `name` is the spelling in the HTML when it is not the name with hyphens |

The long form takes `type`, `enum`, `required` and `name`.

Attributes that are allowed everywhere without being declared: the global attributes of HTML (`id`, `class`, `title`, `hidden`, `lang`, `style`, `tabindex` and the rest), and three open families, all of type `any`: names beginning with `data` (`dataUserId`), names beginning with `aria` (`ariaLabel`), and event handlers in lowercase beginning with `on` (`onclick`).

## Boolean attributes in the output

HTML has attributes that are either there or not: `required`, `disabled`, `checked`, `hidden`. yamldom writes them from a boolean:

| Value | Output |
|---|---|
| `true` | The attribute alone: `<input required>` |
| `false` | The attribute is left out |
| the missing value | The attribute is left out |
| empty text, `""` | The attribute with an empty value: `alt=""` |

This lets a Component pass a switch straight through: `required: ${required}`.

Because `any` treats `true` the same way, an attribute that HTML wants as the *word* true needs quotes. `ariaHidden: true` writes a bare `aria-hidden`; `ariaHidden: "true"` writes `aria-hidden="true"`.

## The missing value

There is one value that stands for "nothing here". It comes from an optional Input that was not passed, a field an item does not have, a `NULL` in a database, or an empty value in YAML. Wherever it arrives, the thing it would have filled is left out:

| Used as | Result |
|---|---|
| an attribute | The attribute is left out |
| the text of an Element | The Element is empty |
| part of longer text | Nothing is inserted |
| an Input | As if the Input had not been passed |
| the test of `$if` | The test does not hold |
| the list of `$each` | Nothing is repeated |
| `.length` | `0` |

## How values are compared

[`$if`](../keywords/if/) has two tests.

A value on its own is tested for being there. These count as not there: `false`, empty text, an empty list, and the missing value. Everything else counts as there, including the number `0` and an empty map.

Two values joined by `==` or `!=` are compared **as text**. Each side is first written the way it would appear in the page, and the two texts must be the same, character for character. So the number `5` equals the text `"5"`, `true` equals the text `true`, and `Pro` does not equal `pro`.

There is no other comparison: no `<` or `>`, no `and` or `or`, no arithmetic. A page that needs one is given the finished value in its data.

<!-- pane -->

## Every Input type in one Component

@file ref-types components/field.comp.yaml

Two uses. The second leaves out `size`, which has a default, and `hint`, which is optional:

@file ref-types index.yaml

In the first `<input>`, `required` is written bare. In the second it is gone, and so is `placeholder`, whose value is missing:

@output ref-types

## Wrong types

@file ref-types-broken index.yaml

@problems ref-types-broken
