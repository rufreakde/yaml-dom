---
title: Importing HTML
summary: yamldom import turns an HTML file into a yamldom Project. A page that yamldom built comes back as the Index it was built from; any other page comes back as one Component per part of its body.
order: 71
group: Output
pane: Example
---

## The command

```sh
yamldom import page.html my-site
```

The first name is the HTML file, the second the folder to write into; without it, the current folder is used. An import never overwrites a file: if anything it wants to write already exists, it stops and writes nothing. Import into a folder that is empty or does not exist yet.

The file must be a whole page with an `<html>` Element and a `<body>`. Each HTML file is imported on its own; a site of several pages is imported page by page.

What happens next depends on whether the page still carries the markers of a normal yamldom build.

## A page built by yamldom

A page from `yamldom build` without `--release` contains [Round-trip metadata](../generated-html/): the Inputs of every use, and markers around Features and Slot fills. From these the importer rebuilds the **Index**: its `$head`, its `$body`, and every use with its Inputs, its `$id` and its Slot fills. Building that Index against the original Components and Features gives the same HTML again.

Only `index.yaml` is written. Three things are not in the HTML and cannot come back:

- **The Components and Features themselves.** The HTML shows what they produced, not how they are defined. The Index imports them from the usual places (`components/hero.comp.yaml`, `features/pricing.feature.yaml`), and a warning lists the paths it assumed. Put the original files there.
- **`$state`, Data files and loops in the Index.** Their values come back written out: where the Index looped over three products, the imported Index has three uses.
- **Pages.** The file is imported as an Index, whichever page it was.

## Any other page

A release build, or HTML that yamldom never saw, has no markers. The importer then turns the markup itself into Components:

- Each Element directly inside `<body>` becomes a Component of its own, named after its tag: `pageHeader`, `pageMain`, `pageFooter`, with a number when a tag occurs again. One Component for the whole body is not possible: a Component has exactly one root, and wrapping the body in an extra Element would change the page.
- The Index uses these Components in order, and gets the page's `$head` and the attributes of `<body>`.
- Inline SVG and MathML are kept, and the config file that switches those packages on is written.
- Where the page uses something the Standard library does not accept, such as a custom element, an attribute HTML does not have, or unusual nesting, the importer writes a [Spec](../../files/spec/) into `specs/` so that the result still builds. A warning names them.

## How close the result is

Building the imported Project gives a page that is DOM-equivalent to the source, apart from three things:

| Difference | Why |
|---|---|
| Every Component root has an `id` and a `data-yd` attribute | Every Component carries them |
| Whitespace between Elements is normalised, except inside `pre`, `textarea`, `script` and `style` | Indentation of the source is not content |
| Stylesheets are not attached | yamldom has no page-wide styles |

On styles: the text of `<style>` blocks is saved to `styles/imported.css`, attached to nothing, and links to stylesheets are dropped. Each is reported as a warning. Moving those rules into the stylesheets of the Components they belong to is the part of an import that is left to you.

A file that is not valid UTF-8 is read with the invalid bytes replaced, and a warning says so. A page built of frames has no body and cannot be imported.

<!-- pane -->

## A foreign page

`page.html` has a linked stylesheet, a `<style>` block and a custom element:

@file ref-import page.html

`yamldom import page.html .` wrote these files:

@file ref-import index.yaml

@file ref-import components/pageHeader.comp.yaml

@file ref-import components/pageMain.comp.yaml

The custom element got a Spec, so that the Project builds:

@file ref-import specs/shopBadge.spec.yaml

The `<style>` text was set aside:

@file ref-import styles/imported.css

Built again, the page has the same Elements as the source, plus the `id` and `data-yd` of the two Components, and without the stylesheet link:

@output ref-import
