---
title: "$export"
summary: Lists what a Package offers to others, each under the name they will use.
order: 36
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

In `exports.yaml`, and only there. It is the single key of that file. A folder with an `exports.yaml` is a Package.

## The form

| Key | Value |
|---|---|
| `$export` | A map: published name → file |

The file on the right may be a Component, a Feature, a Data file, a Query file or a Spec.

## Rules

- Paths are read from the folder that holds `exports.yaml`, the root of the Package. Inside it, the Package has the same folders as any Project.
- Names are camelCase.
- The Project that imports the Package gives it a name of its own, and reaches each export through it: imported as `ui`, the export `button` is used as `ui.button`, and an exported Data file is read as `${ui.prices}`.
- **What is not listed is private.** Other files of the Package may be used by the exported ones, but not from outside.
- A Page cannot be exported. A Package offers parts to build pages from.
- A Project can be a Package at the same time, by having both `index.yaml` and `exports.yaml`.
- A Package cannot read the State of the Project that uses it. It sees only the Inputs it is given.

## See also

- [`$import`](../import/) for the other side: importing a Package folder or a remote Package
- [`$state`](../state/) for why a Package takes Inputs instead
- [Packages](../../files/package/)

<!-- pane -->

## You write

A Package in the folder `ui/`, inside the Project that uses it.

@file kw-export ui/exports.yaml

@file kw-export ui/components/button.comp.yaml

@file kw-export index.yaml

## You get

The name of the Package is not part of the id.

@output kw-export

## When it goes wrong

A second key in `exports.yaml`:

@file kw-export-broken ui/exports.yaml

@problems kw-export-broken

A Package's own imports are written in the files that need them, not here.
