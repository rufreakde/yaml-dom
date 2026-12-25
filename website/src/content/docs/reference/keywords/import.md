---
title: "$import"
summary: Gives names to the files and Packages a file uses. Nothing can be used without being imported first.
order: 40
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of the Index, a Page, a Feature and a Component. It is optional; a Component built only from HTML Elements needs none.

## The form

| Key | Value |
|---|---|
| `$import` | A map: name → source |

The source is one of:

| Source | Example | The name then stands for |
|---|---|---|
| A Component | `card: components/card.comp.yaml` | The Component, used as `- card:` |
| A Feature | `shelf: features/shelf.feature.yaml` | The Feature, used as `- shelf:` |
| A Data file | `products: data/products.data.yaml` | Its values, read as `${products}` |
| A Query file | `products: data/products.query.yaml` | Its rows, read as `${products}` |
| A Spec | `money: specs/money.spec.yaml` | An Element of your own, written as `- money:` |
| A folder with `exports.yaml` | `ui: ./ui` | A local Package: `ui.button`, `${ui.prices}` |
| A git repository | `ui: https://example.com/ui@v1.2.0` | A remote Package, used the same way |

## Who may import what

| File | May import | May not import |
|---|---|---|
| Index, Page | Components, Features, Data and Query files, Packages | Specs, Pages |
| Feature | Components, Features, Data and Query files, Packages | Specs, Pages |
| Component | Specs, Data and Query files | Components, Features |

A Component never uses another Component; it leaves a Slot, and a Feature fills it. Features may use each other, but not in a circle.

## Rules

- **Paths are read from the folder that holds `index.yaml`**, whichever file they are written in. Inside a Package they are read from the folder that holds its `exports.yaml`.
- Names are camelCase and yours to choose. The name is what the rest of the file uses; the file's own name does not matter.
- An import is valid in the file it is written in, and nowhere else. A Feature that uses `card` imports `card` itself, even if the Index does too.
- A file import must stay inside the Project. `../` out of it is an error; a folder elsewhere is imported as a Package.
- A Package's exports are reached through the import name and a dot. What it does not export cannot be reached.
- A remote Package must carry a version after `@`, a tag or a branch. The first `yamldom build` adds `#` and a hash of the content to the line, the Pin; later builds check it. `yamldom check` does not add it and fails when it is missing.
- A `.yaml` file that nothing imports is reported as a warning.

## See also

- [`$export`](../export/) for what a Package offers
- [`$body`](../body/) and [`$content`](../content/), where imported names are used
- [Values](../../values/) for reading imported data
- [Packages](../../files/package/), [Specs](../../files/spec/), [Query files](../../files/query-file/)

<!-- pane -->

## You write

The Index imports a Feature, a Data file and a local Package. The Feature imports the Component it uses, and the Component imports a Spec.

@file kw-import index.yaml

@file kw-import features/shelf.feature.yaml

@file kw-import components/price.comp.yaml

@file kw-import specs/money.spec.yaml

@file kw-import ui/exports.yaml

## You get

@output kw-import

## When it goes wrong

A path that leaves the Project:

@file kw-import-broken index.yaml

@problems kw-import-broken
