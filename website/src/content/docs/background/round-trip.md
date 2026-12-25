---
title: The round trip
summary: yamldom turns YAML into HTML and HTML back into YAML. This page says what survives the trip and what does not.
order: 2
---

## What is promised

Going from yamldom to HTML and back gives a Project that builds to **the same tree of Elements**. This is called DOM equivalence: two documents are equivalent when a browser makes the same tree from them. The bytes need not be identical; whitespace outside `pre`, `textarea`, `script` and `style` may differ.

## What yamldom leaves in the HTML

To find its way back, a normal build leaves a few small marks in the page. They are called Round-trip metadata.

| Mark | Where | What it records |
|---|---|---|
| `id` | the root Element of every Component | which use this is, built from its position or its loop key |
| `data-yd` | the same Element | the Component's name |
| `data-yd-in` | the same Element | the Inputs the use was given |
| `<!--yd:name {…}-->` … `<!--/yd-->` | around a Feature's output | the Feature and its Inputs |
| `<!--yd-slot:name-->` … `<!--/yd-slot-->` | around a Slot fill written in the Index or a Page | which Slot was filled |
| `data-yd-gen` | Elements yamldom added to `<head>` itself | that they were generated, not written |

A release build, `yamldom build --release`, removes `data-yd-in`, `data-yd-gen` and all the comments. The `id` and `data-yd` stay, because the scoping of styles depends on `data-yd`. The details are on the [Generated HTML](../../reference/output/generated-html/) page.

## Importing a page yamldom built

With the marks present, `yamldom import` rebuilds the Index: its `$head`, its `$body`, and every use with its Inputs, its `$id` and its Slot fills. Building that Index against the original Components and Features gives the same HTML again.

Some things are not in the HTML and cannot come back:

- **The Components and Features themselves.** The Index imports them from the places they normally live.
- **`$state`, Data files and loops.** Their values come back written out, item by item.
- **Other pages.** Each HTML file is imported on its own.

## Importing any other HTML

Without the marks, which means a release build or a page from anywhere else, each Element directly inside `<body>` becomes a Component of its own, named `pageHeader`, `pageMain` and so on, and the Index uses them in order. The result is equivalent to the source apart from three things:

- every Component root gains an `id` and a `data-yd`;
- whitespace is normalised;
- stylesheets have nowhere to go. yamldom has no global styles, so `<style>` blocks are saved to `styles/imported.css` without being attached to anything, and links to stylesheets are dropped. Each is reported as a warning.

When the HTML uses something the Standard library does not accept, such as a custom element or an attribute outside the standard, the importer writes a Spec for it into `specs/`, so the result still builds.

How to use the command is in the guide [Start from existing HTML](../../guides/import-html/).
