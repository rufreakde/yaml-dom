---
title: "$content"
summary: What is inside something, an Element, a Feature, a page's body, a loop or a condition, written as a list.
order: 32
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

| In | It holds |
|---|---|
| An Element that also has attributes (Component) | What is inside the Element |
| The top of a Feature | The Components and Features the Feature is made of |
| `$body` in its map form (Index, Page) | The uses the page shows |
| `$each` | What is repeated for each item |
| `$if` | What is shown when the condition holds |
| A Spec | Not a list: the kind of content the Element allows. See [Spec keywords](../spec-keywords/) |

## The form

An Element can be written three ways, and only the third needs `$content`:

| The Element's value | Meaning | Example |
|---|---|---|
| Text | Text only | `- h2: Hello` |
| A list | Content only | `- ul:` followed by `- li: …` items |
| A map | Attributes, and the content under `$content` | `href: /stool/` beside `$content:` |

Under an Element, `$content` is a list, or a single piece of text as a short form: `$content: Read more`.

In a Component, an item of the list is one of:

| Item | Meaning |
|---|---|
| Text | Written into the page as it is, HTML-escaped |
| `- p: …` | An Element |
| `- $slot: name` | A gap for the user of the Component to fill |
| `- $comment: …` | An HTML comment |
| `- $if: …`, `- $each: …` | A condition or a loop, each with a `$content` of its own |

In a Feature, the Index and a Page the items are uses of Components and Features, `$if` and `$each`; a Feature may also hold `$slot`.

## Rules

- **Nothing is added between items.** Two items next to each other are written next to each other. A space between them has to be written, as part of a text: `- "Made to order. "`.
- The text form exists only under an Element. Under `$if`, `$each`, `$else` and at the top of a Feature, `$content` is always a list, even for one item.
- A map without `$content` is an Element with attributes and nothing inside.
- A list directly inside a list is an error; the inner list needs an Element around it.
- Text starting with a quote, or with a character YAML reads specially, is put in quotes.

## See also

- [`$root`](../root/) for the outermost Element of a Component
- [`$slot`](../slot/), [`$comment`](../comment/), [`$if`](../if/), [`$each`](../each/) for the other items of a list
- [`$body`](../body/) for the content of a page
- [Values](../../values/) for `${…}` in text
- [Components](../../files/component/) and [Features](../../files/feature/)

<!-- pane -->

## You write

All three forms of an Element: `h2` with text, `p` with a list, `a` with an attribute and `$content` in its text form.

@file kw-content components/teaser.comp.yaml

@file kw-content index.yaml

## You get

@output kw-content

## When it goes wrong

The items written as keys of a map instead of a list:

@file kw-content-broken components/teaser.comp.yaml

@problems kw-content-broken
