---
title: 2. Inputs
summary: Pass values into a Component, so one Component can show many things.
order: 11
group: Tutorial
---

## Declare what can be passed

An **Input** is a named value that a Component asks for and its user gives. Change the Component so that its texts come from outside:

@file cafe-2 components/welcome.comp.yaml

- `$inputs` lists the Inputs and the type of each. `string` is text.
- `${title}` puts the value of an Input into the page.
- `address` has a `default`, so a user may leave it out. `title` and `text` have none and must always be given.

## A Component made to be used often

The menu needs the same piece of HTML once per item. That is a second Component:

@file cafe-2 components/menuItem.comp.yaml

`price` is a `number`. In the last line it stands inside longer text, `${price} kr`, and becomes part of that text.

## Pass the values

In the Index, Inputs are written as plain keys under the name of the Component:

@file cafe-2 index.yaml

@output cafe-2

The first use of `menuItem` got the id `index-menuItem-1`, the second `index-menuItem-2`: yamldom numbers the uses of a Component on a page.

## What the compiler checks

Inputs are checked on every build. Here the Index leaves out `text`, writes a price in words, and misspells `name`:

@file cafe-2-broken index.yaml

@problems cafe-2-broken

All three are reported in one run, each with the place and a corrected line.

The other types are `boolean`, `list`, `map` and `enum`. An Input can also be `optional`, which means it may be missing and has no default. The [Types](../../reference/types/) page lists them all.

## Next

You have learned to declare Inputs with `$inputs`, read them with `${…}` and pass them as keys. Three menu items written by hand are already repetitive; [3. Data and a loop](../tutorial-3-data/) writes them once.
