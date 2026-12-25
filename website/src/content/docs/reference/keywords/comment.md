---
title: "$comment"
summary: Writes an HTML comment into the page, for whoever reads the built HTML.
order: 31
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

In a Component, as an item of a content list: anywhere text or an Element could stand. It is not allowed in a Feature, the Index or a Page, since those hold no HTML of their own.

## The form

| Written | Becomes |
|---|---|
| `- $comment: some text` | `<!--some text-->` |

## Rules

- The text is written as it is. `${…}` inside it is replaced by its value, as in any text.
- `-->` would end the comment early, so it is written as `-- >`. Two hyphens on their own are left alone.
- The comment stays in a `--release` build. Only yamldom's own markers are removed there.
- A YAML comment, a line starting with `#`, is something else: it is a note for the people who edit the file and never reaches the page.

## See also

- [`$content`](../content/) for the list a comment sits in
- [`$root`](../root/) for the Element that holds it
- [Components](../../files/component/)

<!-- pane -->

## You write

@file kw-comment components/notice.comp.yaml

@file kw-comment index.yaml

## You get

@output kw-comment

## When it goes wrong

In an Index every item is taken as the name of a Component or Feature, so a `$comment` there is reported as a name that was not imported:

@file kw-comment-broken index.yaml

@problems kw-comment-broken

Move the comment into the Component, or write a YAML comment with `#` if the note is for the authors.
