---
title: Start from existing HTML
summary: Turn an HTML page you already have into a yamldom Project with one command, and see what to tidy up afterwards.
order: 10
pane: Example
---

## Steps

1. Run `yamldom import` with the HTML file and the folder to write to:

   ```sh
   yamldom import old.html .
   ```

2. Read what it reports. For the page on the right:

   ```text
   warning: stylesheet link "site.css" dropped: yamldom has no global styles
   warning: <style> text was written to styles/imported.css, which is not attached to any Component
   wrote components/pageHeader.comp.yaml
   wrote components/pageMain.comp.yaml
   wrote components/pageFooter.comp.yaml
   wrote index.yaml
   wrote styles/imported.css
   ```

3. Build the result. It builds as it is.

## What it makes

- **One Component per element directly inside `<body>`.** They are named after the element: `pageHeader`, `pageMain`, `pageFooter`. Each holds that element and everything in it, written as Elements.
- **An Index** that imports these Components and uses them in order. Its `$head` holds the title, the language, the character set and the `<meta>` entries.
- **No Inputs, no data, no loops.** The text of the page is written out in the Components as it was in the HTML.

Building this Project gives the same page again, with two differences: each Component root now carries an `id` and a `data-yd` attribute, and whitespace between elements is tidied. Spaces that matter are kept; the single space between the two links in the header became an item `' '` of its own.

Only the Components, the Index and the stylesheet are written. There is no `yamldom.config.yaml` and none of the other standard folders; add them as you need them.

## What happens to the styles

yamldom has no stylesheet for the whole page, so the page's CSS has no place to go:

- A `<link rel="stylesheet">` is dropped. The file it pointed to is not read.
- The text of `<style>` blocks is saved to `styles/imported.css`. No Component names that file, so it is not part of the built site.

The imported page is therefore unstyled until you move the rules. Cut `imported.css` (and the linked file) into one stylesheet per Component, name each with `$style`, and turn shared colours and sizes into Design tokens. [Style a Component](../style-a-component/) shows how. A rule for `body` goes onto the root of a Component or into a token.

## What to do next

The import is a starting point. Typical next steps:

1. Give the Components better names and split large ones.
2. Replace text that varies with Inputs, and repeated blocks with a Data file and a loop.
3. Move what is the same on every page into a Feature, as in [Share a layout between pages](../layout/).

Each HTML file is imported on its own. For a site with several pages, import the main page into the Project, import the others into scratch folders, and move their Components over as Pages.

## Things the import adds by itself

If the HTML contains something the Standard library does not know, such as a custom element or a non-standard attribute, the import writes a Spec for it into `specs/`, so that the result still builds.

## Importing a page yamldom built

A page from `yamldom build` without `--release` carries notes about the Components it was made from. Importing such a page gives back the Index with every use and its Inputs, instead of new Components. The Components themselves, State, Data files and loops are not in the HTML and are not recovered: looped items come back written out one by one.

## Related

- [The Index](../../reference/files/index-file/) and [Component files](../../reference/files/component/)
- [Style a Component](../style-a-component/)

<!-- pane -->

## The page that was imported

@file guide-import old.html

## What the import wrote

@file guide-import index.yaml
@file guide-import components/pageHeader.comp.yaml
@file guide-import components/pageMain.comp.yaml
@file guide-import components/pageFooter.comp.yaml
@file guide-import styles/imported.css

## What that builds

@output guide-import
