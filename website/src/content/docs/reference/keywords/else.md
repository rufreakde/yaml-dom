---
title: "$else"
summary: The other branch of a condition, shown when the test of $if does not hold.
order: 35
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

Beside `$if`, in the same list item. Wherever `$if` is allowed, `$else` is too: in a Component, a Feature, the Index and a Page.

## The form

| Key | Value | |
|---|---|---|
| [`$if`](../if/) | A test | Decides which branch is written |
| [`$content`](../content/) | A list | Written when the test holds |
| `$else` | A list | Written when it does not |

## Rules

- `$else` is a key of the `$if` item, at the same depth as `$if` and `$content`. It does not get a `- ` of its own.
- Its value is a list of the same kind as `$content`: text and Elements in a Component, uses in a Feature, the Index or a Page.
- It is always a list, even for one item.
- It is optional. Without it, a test that does not hold writes nothing.
- There is no "else if". A second test is an `$if` of its own, placed inside the `$else` list.
- Only one branch reaches the page. The other leaves no trace in the HTML.

## See also

- [`$if`](../if/) for the test and what counts as absent
- [`$content`](../content/)
- [`$inputs`](../inputs/) for optional Inputs, the usual thing to test

<!-- pane -->

## You write

@file kw-else components/stock.comp.yaml

The second use leaves `left` out:

@file kw-else index.yaml

## You get

@output kw-else

## When it goes wrong

The branch written as text instead of a list:

@file kw-else-broken components/stock.comp.yaml

@problems kw-else-broken

Here the fix is one more line: `$else:` followed by `- sold out`.
