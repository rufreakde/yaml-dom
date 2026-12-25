---
title: 4. Slots and a Feature
summary: Give the site a header and a footer, written once and wrapped around whatever a page shows.
order: 13
group: Tutorial
---

## A Component with openings

A frame is HTML, so it is a Component. But it cannot know what each page will show inside it. For that it leaves a **Slot**: a named opening that the user of the Component fills.

@file cafe-4 components/pageFrame.comp.yaml

`$slot: nav` and `$slot: main` are the two openings. Everything else is ordinary HTML.

The links in the header are a small Component of their own:

@file cafe-4 components/navLink.comp.yaml

## Why not put the links into the frame directly

It seems simpler to use `navLink` inside `pageFrame`. yamldom does not allow it:

@problems cafe-4-broken

A Component is built from Elements only. Putting Components together is the job of the next kind of file.

## A Feature

A **Feature** arranges Components. It contains no HTML of its own. Make a folder `features`:

@file cafe-4 features/frame.feature.yaml

- `$content` lists what the Feature is made of: here one use of `pageFrame`.
- `$slots` fills the Slots of that use. `nav` gets a `navLink`.
- `main` is not filled here. `$slot: main` passes the opening on, so the Feature has a Slot named `main` itself.

The Feature decides once what is in the header. A page only decides what goes into `main`.

## Use it in the Index

@file cafe-4 index.yaml

The page now has one entry, `frame`, and what it showed before has moved under `$slots`, into `main`. A loop works there as it did in `$body`.

@output cafe-4

The header and footer come from `pageFrame`, the link from `navLink`, and the `<main>` holds what the Index put into the Slot.

To sum up the three layers:

| File | Made of | Used by |
|---|---|---|
| Component | Elements, Slots | Features, the Index, Pages |
| Feature | Components, other Features, Slots | Features, the Index, Pages |
| Index, Page | Components, Features | nothing; it is a page |

## Next

You have learned to leave a Slot in a Component, to fill it under `$slots`, and to arrange Components in a Feature. The site is still a single page; [5. More pages](../tutorial-5-pages/) adds the others.
