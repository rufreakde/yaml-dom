---
title: 1. A Component
summary: Start a small site for a café and put its first piece of HTML on the page.
order: 10
group: Tutorial
---

Over seven short pages you build a site for a café called Kiln & Crumb: a menu, a page for each item, the opening hours, and styles. Each page adds one idea. You need `yamldom` [installed](../install/) and nothing else.

## Two files

Make a folder `cafe` with a folder `components` inside it. A **Component** is a piece of HTML with a name. It is the only kind of file in which HTML Elements are written.

@file cafe-1 components/welcome.comp.yaml

- `$root` holds the one Element everything else sits inside, here a `<section>`.
- A key that is not a yamldom word is an attribute: `class: welcome`.
- `$content` is the list of what is inside the Element. An Element with no attributes can take its content directly: `h1: Kiln & Crumb`.
- Text and Elements can be mixed in one list, as in the last paragraph. The quotes around `"Find us at "` keep the space at its end; yamldom never adds a space of its own.

The second file is the **Index**, `index.yaml`, at the top of the folder. It is the main page of the site.

@file cafe-1 index.yaml

- `$import` gives the Component a name to use in this file. The path is always written from the folder that holds `index.yaml`.
- `$head` is what goes into `<head>`.
- `$body` lists what the page shows. `welcome: {}` uses the Component and passes it nothing.

## See it

```sh
yamldom watch cafe
```

Open [http://localhost:8000](http://localhost:8000) and leave the command running. The page reloads whenever you save a file. This is what yamldom wrote:

@output cafe-1

The `id` and `data-yd` on the `<section>` are added by yamldom. Every use of a Component gets them; later pages use both.

## The one rule

Try to add a paragraph straight to the page:

@file cafe-1-broken index.yaml

@problems cafe-1-broken

An Index arranges Components and never contains HTML itself. So when you want to know where a piece of markup comes from, the answer is always a file in `components/`. Remove the line again.

## Next

You have learned that HTML is written in Components and that the Index uses them by name. The text in this one is fixed; [2. Inputs](../tutorial-2-inputs/) makes it reusable.
