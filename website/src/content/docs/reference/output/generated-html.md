---
title: Generated HTML
summary: What yamldom writes into dist - the ids and attributes it adds to every Component, the markers that let a page be turned back into yamldom, and how stylesheets and scripts get there.
order: 70
group: Output
pane: Example
---

## What a build writes

| In `dist/` | From |
|---|---|
| `index.html` | The Index |
| `<address>/index.html` | Each Page, one per item for a looped Page |
| `styles.css` | The stylesheets of all Components in use, merged |
| `scripts/…` | The scripts of the Components and Features in use |
| `assets/…` | The `assets/` folder, copied as it is |

`dist/` is replaced as a whole, and only when the entire build succeeded. A build that fails leaves the previous `dist/` untouched.

The HTML itself is what your Components say, plus a small number of additions described here. yamldom adds no script of its own and no runtime: the pages are plain HTML.

## What every Component root carries

The root Element of every use of a Component gets two attributes, in a normal build three:

| Attribute | Value | Purpose |
|---|---|---|
| `id` | The Component id, unique in the page | A handle for links, scripts and tests |
| `data-yd` | The Component's name: its file name without the ending | Styles are scoped by it, and scripts find their Elements by it |
| `data-yd-in` | The Inputs this use was given, as JSON, in the order written; plus `"$id"` when the use set one | Only for turning the page back into yamldom. Removed by `--release` |

## How an id is made

An id is not random. It is built from where the use stands, so the same source always gives the same ids. The parts are joined with hyphens:

| Part | Is |
|---|---|
| the document | `index` for the Index, the file's name for a Page |
| each Feature around the use | the Feature's name |
| the Component | its name |
| the end | the `$key` value when the use is in a keyed loop, otherwise a running number starting at `1` |

So `index-pricing-card-pro` is the `card` for the item with key `pro`, inside the Feature `pricing`, in the Index; and `index-hero-1` is the first `hero` written in the Index.

The details:

- **The running number** counts the uses of one Component name within the Feature that encloses them, or within the document. It does not matter which Slot a use sits in.
- **A use belongs to the file it is written in.** A Component that the Index puts into a Slot of a Feature is counted in the Index, not in that Feature.
- **In a keyed loop**, the key's value ends the id; spaces in it become hyphens. Keys of nested loops are joined. When several uses of one Component share one loop item (two in the loop's body, or the items of an inner loop without `$key`), they are numbered from the second: `card-pro`, `card-pro-2`.
- **A Feature in a keyed loop** takes the key into its own part: `row-pro`. A Feature used more than once in the same place is numbered from its second use: `row`, `row-2`.
- **A Package's name is not part of an id.** `ui.button` gives `…-button-1`.
- **`$id` on a use replaces the generated id.** Anything that links to a place, such as `href="#pricing"`, should point at an id set this way; generated ids are stable but are not meant to be typed by hand. `$id` cannot be set on a Feature; a Feature that needs to be linked to takes an Input and sets it as the `$id` of one of its Components.
- **An `id` written on the root Element** in the Component is kept, when the use sets no `$id`.
- **Two uses with the same id are an error**, whether the ids were generated or set. So are two items of one loop with the same `$key` value, and an item without one.

## Markers for the way back

A normal build leaves a few markers in the page, the **Round-trip metadata**. With them, [`yamldom import`](../importing-html/) can rebuild the Index from the HTML.

| Marker | Around or on |
|---|---|
| `data-yd-in` | Each Component root: the Inputs of the use |
| `<!--yd:name {…}-->` … `<!--/yd-->` | The output of each Feature, with the Inputs it was given |
| `<!--yd-slot:name-->` … `<!--/yd-slot-->` | A Slot fill written in the Index or a Page. Fills written inside a Feature are not marked; they are part of that Feature |
| `data-yd-gen` | Elements in `<head>` that yamldom added itself: the Design tokens, fonts and Reset, the link to `styles.css`, the scripts of Components |

A Feature's comment repeats its Inputs. When an Input is a whole Data file, that data is in the page a second time. Release builds do not have this.

## `--release`

`yamldom build --release` writes the pages without `data-yd-in`, without `data-yd-gen` and without the marker comments. This is the build to publish.

`id` and `data-yd` stay in a release build: the scoping of styles depends on `data-yd`. A page built this way can still be imported, but only as foreign HTML.

The examples on this site are shown as `--release` writes them.

## The same DOM, not the same bytes

What yamldom promises about its output, and about a trip from yamldom to HTML and back, is **DOM equivalence**: the two parse to the same tree. It does not promise identical bytes.

- The head is laid out one Element per line. The body is written without any added whitespace, because whitespace between Elements is part of the page.
- Text and attribute values are escaped. Text inside `script` and `style` Elements is written as it is.
- A comment written with `$comment` may contain `--`; only an ending `-->` inside it is altered so that it cannot close the comment early.
- A line break directly after `<pre>` or `<textarea>` is written twice, since an HTML parser drops the first.
- The doctype is always `<!DOCTYPE html>`.

## Styles

There are no page-wide stylesheets. Every stylesheet belongs to one Component, named by its `$style`, and reaches only that Component.

yamldom does this without reading the CSS. It wraps the whole file in one `@scope` rule:

```css
@scope ([data-yd="card"]) to (:scope [data-yd]) {
  /* the file, unchanged */
}
```

- The rules apply from the Component's root, the Element with `data-yd="card"`. Inside the file, `:scope` is that root.
- They stop at any Component root further in. What is placed in the Component's Slots is another Component and is not reached.
- All wrapped files are merged into one `dist/styles.css`, in the order the Components are first used. A page links it when it uses a Component that has a stylesheet.
- Only Components that are actually used contribute.
- A stylesheet has exactly one Component. A second Component naming the same file is an error. Rules that two Components need go through the stylesheet language's own import, with a [preprocess](../../files/config/) command.

The only styling outside Components is in the Index's `$head`: the fixed `reset`, the `tokens` and the `fonts`. They are written as `<style>` Elements in the head of every page, and they hold values and font faces only, never selectors of your own. A `link` to a stylesheet in `$head` is an error. See [the Index](../../files/index-file/).

## Scripts

- A Component or Feature names its script with `$script`. Each page that uses it gets one `<script type="module" src="…">` in its head. Modules run after the page is parsed, so the script finds its Elements in place.
- A script named by several Components is built and loaded once.
- Only what a page uses is loaded on that page.
- The file is copied to `dist/` under the same path. Because yamldom does not read scripts, it cannot know what a script imports; so every other file in the script's top folder that needs no preprocessing is copied along, and `import "./helper.js"` works in the browser.
- A script in another language is handed to its `preprocess` command and written with the ending `.js`.
- A short script that belongs in the page itself is a `script` Element in a Component, with its text as a YAML block.
- Scripts for the whole page, such as a visit counter, are listed under `script` in `$head`.

<!-- pane -->

## A page with every kind of id

@file ref-generated index.yaml

@file ref-generated features/pricing.feature.yaml

`top` was set by hand. The `Start` button was written in the Index, so it is `index-button-1`; the `Choose` buttons were written in the Feature and carry its name and the loop key:

@output ref-generated

## The same page with its markers

Without `--release`, the body of that page reads as follows. It is laid out on separate lines here; yamldom writes it without them.

```html
<header id="top" data-yd="hero" data-yd-in='{"title":"Plans","$id":"top"}'>
  <h1>Plans</h1>
</header>
<header id="index-hero-1" data-yd="hero" data-yd-in='{"title":"Compare"}'>
  <h1>Compare</h1>
  <!--yd-slot:action-->
  <button id="index-button-1" type="button" data-yd="button" data-yd-in='{"label":"Start"}'>Start</button>
  <!--/yd-slot-->
</header>
<!--yd:pricing {"plans":[{"name":"Free","slug":"free"},{"name":"Pro","slug":"pro"}]}-->
<article id="index-pricing-card-free" class="card" data-yd="card" data-yd-in='{"title":"Free"}'>
  <h2>Free</h2>
  <button id="index-pricing-button-free" type="button" data-yd="button" data-yd-in='{"label":"Choose"}'>Choose</button>
</article>
<article id="index-pricing-card-pro" class="card" data-yd="card" data-yd-in='{"title":"Pro"}'>
  <h2>Pro</h2>
  <button id="index-pricing-button-pro" type="button" data-yd="button" data-yd-in='{"label":"Choose"}'>Choose</button>
</article>
<!--/yd-->
```

and its head marks what yamldom added:

```html
<style data-yd-gen>:root{--color-brand:#0a5}</style>
<link rel="stylesheet" href="styles.css" data-yd-gen>
<script type="module" src="scripts/card.js" data-yd-gen></script>
```

## Scoped styles

@file ref-generated styles/card.css

@file ref-generated styles/button.css

Each file is wrapped, and the wrapped files are merged. The card's `button` rule does not reach the button in its Slot, which is a Component of its own:

@output ref-generated styles.css

## A script and its neighbour

@file ref-generated scripts/card.js

Both `scripts/card.js` and the `scripts/toggle.js` it imports are copied to `dist/scripts/`.

## The same id twice

@file ref-generated-broken index.yaml

@problems ref-generated-broken
