---
title: 3. Data and a loop
summary: Keep the menu in a file of its own and let the page repeat one Component for every item.
order: 12
group: Tutorial
---

## A Data file

A **Data file** holds plain values and nothing else. Make a folder `data` and write the menu as a list. Each item is a small map with the same fields:

@file cafe-3 data/menu.data.yaml

`slug` is a short name without spaces. It identifies the item, and page 5 uses it in addresses.

## Repeat one Component

Import the Data file like a Component. Its name, `menu`, then stands for the whole list. `$each` repeats what is under its `$content` once for every item:

@file cafe-3 index.yaml

- `$each: item in ${menu}` reads: for every entry of `menu`, call it `item`.
- `${item.name}` reaches into the item with a dot.
- `price: ${item.price}` is a value that consists of one `${…}` and nothing else, so it keeps its type. The price arrives as a number, as `menuItem` requires.
- `$key` names a value that differs from item to item.

@output cafe-3

There are four items now, because the Data file has four. Look at the ids: `index-menuItem-flat-white` and so on. They end in the `$key` value. Without `$key` they would be numbered, and inserting an item would renumber every one after it; with it, an item keeps its id wherever it stands in the list.

## A misspelled field

Write `${item.prise}` and yamldom reports it twice:

@problems cafe-3-broken

The error says what the mistake leads to: `menuItem` does not get its price. The warning names the cause. It lists the values an item really has, each with a sample, and suggests the nearest name.

A field that only some items lack is not a mistake. It is passed on as a missing value, which [Show something only sometimes](../../guides/conditions/) puts to use.

## Next

You have learned to import a Data file and to repeat a Component with `$each` and `$key`. The page still has no header and no footer; [4. Slots and a Feature](../tutorial-4-frame/) adds a frame around it.
