---
title: "$name, $void, $categories, $attributes"
summary: The keywords of a Spec file, which defines an Element of your own, such as a custom element.
order: 43
group: Keywords
pane: Example
tags: [keyword]
---

## Where they may be written

At the top of a Spec, a file in `specs/` ending in `.spec.yaml`. A Spec holds these keywords and `$content`, and no markup. Every HTML Element already has a Spec in the Standard library, so a Spec file is needed only for an Element HTML does not have.

## The form

| Key | Value | Meaning |
|---|---|---|
| `$name` | Text, such as `shop-rating` | The tag written into the page |
| `$void` | `true` or `false` | `true` for an Element that has no content and no closing tag |
| `$categories` | A list | Where the Element may appear. Left out, it is `[flow, phrasing]` |
| `$attributes` | A map: name → type | The attributes the Element accepts |
| `$content` | A word or a list | What may be inside the Element |

## `$categories`

Any of `metadata`, `flow`, `sectioning`, `heading`, `phrasing`, `embedded`, `interactive`. These are the content categories of the HTML standard: an Element in `phrasing` may stand wherever running text may.

## `$attributes`

| Form | Example |
|---|---|
| Short | `currency: string` |
| Long | `stars: { type: number, required: true }` |
| A fixed set of values | `size: { enum: [small, large] }` |

The types are `string`, `number`, `boolean` and `any`. Names are camelCase where HTML has a hyphen. Global attributes such as `class` and `id`, and every `data…`, `aria…` and `on…` attribute, are accepted on every Element without being listed.

## `$content`

In a Spec, `$content` is not a list of items but the rule for them: one of `flow`, `phrasing`, `transparent`, `text`, `none`, or a list mixing those with Element names, such as `[li, script, template]`.

## Rules

- A Spec is imported by the Component that uses the Element, and only a Component may import one. The Element is written under the import name, not under `$name`.
- yamldom checks every use against the Spec: each attribute must be declared and of the right type, required ones must be there, and the content must fit.
- Any other key starting with `$` is an error.

Each key is described in full on [Specs](../../files/spec/).

## See also

- [Specs](../../files/spec/)
- [`$import`](../import/) for importing a Spec into a Component
- [`$content`](../content/) for its other meaning, inside a Component
- [HTML Elements](../../elements/html/) for the Specs that come with yamldom

<!-- pane -->

## You write

@file kw-spec specs/rating.spec.yaml

The Component imports the Spec as `rating` and writes the Element under that name:

@file kw-spec components/review.comp.yaml

@file kw-spec index.yaml

## You get

@output kw-spec

## When it goes wrong

A misspelt keyword in the Spec:

@file kw-spec-broken specs/rating.spec.yaml

@problems kw-spec-broken
