---
title: Component
summary: A Component is a reusable piece of HTML - one root Element with everything inside it, its own stylesheet and its own script. It is the only kind of file in which Elements are written.
order: 12
group: Files
pane: Example
---

## What it is

A Component is a file in `components/` whose name ends in `.comp.yaml`. It describes one piece of a page as HTML Elements: a card, a button, a header. Whoever uses it sees only its name, its Inputs and its Slots.

| Keyword | Holds | |
|---|---|---|
| [`$root`](../../keywords/root/) | The one Element everything else is inside | required |
| [`$inputs`](../../keywords/inputs/) | The values a user passes | optional |
| [`$style`](../../keywords/style/) | The Component's stylesheet | optional |
| [`$script`](../../keywords/script/) | The Component's script | optional |
| [`$import`](../../keywords/import/) | Specs of Elements of your own, and Data files | optional |

A Component is used by its import name in an Index, a Page or a Feature, with its Inputs beneath it.

## `$inputs`

The named values the Component takes, each with a type: `string`, `number`, `boolean`, `list`, `map`, or an `enum` of allowed texts. An Input is required unless it has a `default` or is marked `optional`. Inside the Component it is read as `${name}`.

Passing an Input that is not declared, leaving out a required one, or passing the wrong type is an error at the place of the use. [Types](../../types/) has the forms and the rules.

## `$root`

Exactly one Element. Everything the Component shows is inside it. This is what lets a Component be styled, found by its id and moved around as one thing; a Component with two Elements side by side is an error.

The root Element is written like any other Element, in one of three forms:

```yaml
- h1: Hello                 # a single value: text only
- ul:                       # a list: content only
    - li: One
    - li: Two
- a:                        # a map: attributes, plus $content
    href: /pricing
    $content:
      - Read more
```

Every Element is checked against its Spec: the Element must exist, each attribute must be one it takes and of the right type, required attributes must be there, and what is inside must be allowed inside it. A `div` in a `p`, an `li` outside a list, or a misspelt attribute stops the build.

## Content

What is inside an Element is a list, and each item is one of:

| Item | Written | |
|---|---|---|
| Text | `- Read more`, or `- ${label}` | Escaped; see [Values](../../values/) |
| An Element | `- h2: ${title}` | In any of the three forms |
| A Slot | `- $slot: actions` | An opening the user fills |
| A comment | `- $comment: checked 2024` | Written as `<!-- … -->` |
| A condition | `- $if: ${badge}` | With `$content`, and `$else` if wanted |
| A loop | `- $each: tag in ${tags}` | With `$content`, and `$key` if wanted |

Items are written one after another with nothing added between them. A space between two inline Elements has to be written as text.

## Attributes

Under an Element in map form, every key that does not start with `$` is an attribute.

- Names are camelCase where HTML has a hyphen: `ariaLabel`, `dataUserId`, `httpEquiv`. One-word attributes stay as HTML has them: `readonly`, `maxlength`, `for`, `class`.
- `true` writes the attribute alone (`required`); `false` or a missing value leaves it out; empty text writes it empty (`alt=""`).
- An attribute whose value is an optional Input that was not passed is therefore simply not there:

```yaml
a:
  href: ${href}
  ariaCurrent: ${current}     # left out unless the user passes a value
```

## `$slot`

`- $slot: name` in a content list leaves a named opening. The user of the Component fills it with Components and Features, under [`$slots`](../../keywords/slots/) of the use. A Slot that is not filled leaves nothing behind. A Component may have any number of Slots, each with its own name.

Slots are how one Component ends up inside another, although no Component names another.

## `$if` and `$each`

Both are decided when the site is built; nothing of them is left in the page.

[`$if`](../../keywords/if/) keeps its `$content` when the test holds, and its [`$else`](../../keywords/else/) otherwise. The test is a value on its own, which holds when the value is there, or two values compared with `==` or `!=`.

[`$each`](../../keywords/each/), written `item in ${list}`, repeats its `$content` once per item. [`$key`](../../keywords/key/) names a value that differs per item, such as `plan.slug`. It matters where a loop repeats uses of Components, in a Feature or a page, because their ids are built from it; around plain Elements in a Component it is optional. When it is given, every item must have the value and no two items may share it.

These two are the only control flow there is.

## `$style`

The path of the Component's stylesheet, from the top of the Project: `$style: styles/card.css`. Its rules reach this Component's root and what is inside it, and nothing else. They do not reach what is placed in its Slots, and they do not leak to the rest of the page. Inside the file, `:scope` is the root Element.

A stylesheet belongs to exactly one Component; a second Component naming the same file is an error. There are no page-wide stylesheets at all. Values shared by the whole site are Design tokens, set in [the Index](../index-file/). [Generated HTML](../../output/generated-html/) shows how the scoping is done.

## `$script`

The path of a script, from the top of the Project: `$script: scripts/card.js`. Every page that uses the Component loads it once, as a module, however many times the Component appears. The script finds its Elements by `[data-yd="card"]`, the attribute every root of that Component carries.

yamldom does not read scripts or stylesheets. A file in another language (SCSS, TypeScript) is named as it is, and the [config file](../config/) says which command turns it into CSS or JavaScript.

## `$preview`

Optional. Names the sets of Inputs the Component is shown with when `yamldom preview` builds a page for it. It has no effect on the site. See [`$preview`](../../keywords/preview/).

## The id

Every use of a Component gets an `id` on its root Element, made from where the use stands: the page, the Features around it, the Component's name, and the loop key or a running number. The user may set it with [`$id`](../../keywords/id/). An `id` written on the root Element in the Component itself is kept when the use sets none. [Generated HTML](../../output/generated-html/) has the exact rules.

## A Component may not use a Component

A Component is built from Elements only. Importing another Component or a Feature into one is an error. Where one piece should sit inside another, the outer Component leaves a Slot, and a Feature, a Page or the Index puts the inner one into it.

This keeps every Component a closed piece that can be read, styled and reused on its own. The reasoning is recorded in [Components may not use Components](../../../background/decisions/0001-components-may-not-use-components/).

<!-- pane -->

## A card

@file ref-component components/card.comp.yaml

@file ref-component styles/card.css

The first use passes everything and fills the Slot; the second passes only what is required:

@file ref-component index.yaml

The button filled into the Slot is a Component of its own, with its own id. The second card took the `$else` branch, the default `variant`, and has an empty Slot:

@output ref-component

## A Component that imports a Component

@file ref-component-broken components/card.comp.yaml

@problems ref-component-broken
