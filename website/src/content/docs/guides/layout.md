---
title: Share a layout between pages
summary: Write the header, navigation and footer once, as a Feature with a Slot, and let every page fill in its own content.
order: 4
pane: Example
---

## The idea

Two files make a layout:

- a **Component** that holds the HTML of the frame and leaves Slots where things vary;
- a **Feature** that uses this Component, fills the Slots that are the same on every page, and passes the one for the page's content on.

Each page then uses the Feature and fills a single Slot.

## Steps

1. Write the frame as a Component. Put `$slot: <name>` wherever something is to be placed from outside.

   ```yaml
   - main:
       - $slot: main
   ```

2. Write a Feature that uses the frame. Under `$slots`, fill the fixed parts with Components.
3. In the same `$slots`, pass the content Slot on by filling it with a Slot of the same name:

   ```yaml
   main:
     - $slot: main
   ```

4. In the Index and in every Page, import the Feature and put the page's Components under its `$slots`.

## Why a Feature and not only a Component

A Component cannot use another Component, so the frame cannot contain the navigation links itself if those are Components. If every page filled the `nav` Slot, the links would be repeated in every page file. The Feature is the place where they are written once.

If the frame has nothing but plain HTML in it, a Component with one Slot is enough, and pages can use it directly.

## Marking the current page

Nothing in yamldom knows which page is being built, so a link cannot find out whether it is the current one. The page says so. In the example the Feature takes one optional Input per link and hands it to the link's `current` Input, which becomes `aria-current`. An attribute with a missing value is left out, so only the page that passes `homeCurrent: page` gets it on the Home link.

## Values every page shares

The site's name is declared once under `$state` in the Index and read as `${state.site}` in the Feature and in the Page's title. State is readable in every file of the Project without being passed along.

## Related

- [Feature files](../../reference/files/feature/) and [Component files](../../reference/files/component/)
- [`$slot`](../../reference/keywords/slot/) and [`$slots`](../../reference/keywords/slots/) in the reference
- The tutorial builds a layout step by step in [4. Slots and a Feature](../../start/tutorial-4-frame/)

<!-- pane -->

## The Project

@file guide-layout components/frame.comp.yaml
@file guide-layout features/layout.feature.yaml
@file guide-layout components/navLink.comp.yaml
@file guide-layout index.yaml
@file guide-layout pages/contact.page.yaml
@file guide-layout components/text.comp.yaml

## What is built

The Index:

@output guide-layout

The Page. The frame is the same, `aria-current` has moved to the other link:

@output guide-layout contact/index.html

## When a Slot name is wrong

A Page fills `mian` instead of `main`:

@problems guide-layout-broken
