---
title: Package
summary: A Package is a folder that offers some of its Components, Features, Data files and Specs to other Projects under one name. It can be a folder next door or a git repository.
order: 17
group: Files
pane: Example
---

## What it is

A file import cannot leave its own Project. To share parts between Projects, the folder that holds them becomes a Package: it gets an `exports.yaml` listing what it offers. Other Projects import the folder and use what is listed. Everything not listed stays private.

Inside, a Package has the same layout as any Project: `components/`, `features/`, `data/`, `specs/`, `styles/`, `scripts/`. A Project can be a Package at the same time, by having both an `index.yaml` and an `exports.yaml`.

## exports.yaml

The file holds exactly one keyword, [`$export`](../../keywords/export/): a map from the name others will use to the file it stands for.

```yaml
$export:
  button: components/button.comp.yaml
  plans: features/plans.feature.yaml
  prices: data/prices.data.yaml
```

- Paths are written from the Package's own top folder, the one holding `exports.yaml`. The same holds for every path inside the Package's files.
- A Component, a Feature, a Data file, a Query file or a Spec can be exported. A Page and the Index cannot: a Package offers parts, not pages.
- An exported file that does not exist is an error.

## Importing a Package

A Package is imported like a file, by naming its folder:

```yaml
$import:
  hero: components/hero.comp.yaml            # a file
  ui: shared/ui                              # a folder with an exports.yaml
  kit: https://example.com/kit.git@v1.2.0    # a git repository
```

The import name is a namespace. Members are written with a dot:

| Member | Used as |
|---|---|
| a Component or Feature | `- ui.button:` in an Index, a Page or a Feature |
| a Data file or Query file | `${ui.prices}`, `${ui.prices.pro}` |
| a Spec | `- ui.userCard:` in a Component |

Because the dot separates the Package from the member, an import name itself cannot contain a dot. The layer rules still hold: a Component cannot use a Component from a Package either.

The ids of a Package's Components do not contain the Package's name: `ui.button` gets `index-button-1`.

## What a Package can see

A Package must work the same in every Project that imports it, so it sees nothing of the Project around it:

- **It cannot read State.** `${state.name}` inside a Package is an error. What a Package needs, it declares as an Input and is given by its user.
- Its file paths are read from its own top folder and cannot leave it.
- It has its own imports. A Package may import further Packages.

In the other direction, the Project sees only what `exports.yaml` lists. Using a member that is not exported is an error that names what the Package does offer.

## Remote Packages

A Package can live in a git repository. The repository's top folder is the Package's top folder, so `exports.yaml` sits at its root. The import is the repository's address, an `@`, and a version:

```yaml
ui: https://example.com/ui-kit.git@v1.2.0
```

- The version is a git tag or a branch. It is required; an address without `@version` is an error.
- The Package is downloaded with `git` on the first build and kept on your computer, in your user cache folder. The `YAMLDOM_CACHE` environment variable names another folder.
- Later builds use the kept copy and do not go online.

## Pins

A tag can be moved, and a branch moves by design. A **Pin** fixes what an import stands for: the version together with a hash of the Package's whole content.

```yaml
ui: https://example.com/ui-kit.git@v1.2.0#3f9a…
```

| When | What happens |
|---|---|
| `yamldom build`, the import has no hash | The Package is downloaded, and the build appends `#` and the hash to that one line of your file. Nothing else in the file changes. A warning tells you to commit the change |
| any later run, the import has a hash | The content is hashed again and compared. A difference is an error, and the line is never rewritten for you |
| `yamldom check`, the import has no hash | An error. `check` never writes to your files, so it cannot add the Pin; build once |
| an import without a hash *inside* a downloaded Package | An error. yamldom never edits a Package you import; its author has to pin it |
| in an editor | Nothing is downloaded and no Pin is written. A Package that is not on the computer yet is a Problem that says to build once |

The hash covers every file of the Package, including its own pinned import lines. One Pin therefore fixes the whole tree beneath it: the Package, the Packages it imports, and theirs.

To move to changed content on purpose, delete the `#…` part and build once.

There is no lock file. The Pin is on the import line, where the import is.

## Local Packages need no Pin

A Package in a folder on your disk is read as it is, each time. It has no version and no hash. `yamldom watch` follows the folders of local Packages too, so a change in one rebuilds the Projects that use it.

<!-- pane -->

## A Package in a folder

@file ref-package shared/ui/exports.yaml

`badge.comp.yaml` also lies in the Package's `components/` folder but is not exported.

@file ref-package shared/ui/components/button.comp.yaml

@file ref-package shared/ui/data/prices.data.yaml

The Project imports the folder and uses its members with a dot:

@file ref-package index.yaml

@output ref-package

## Private members and State

Here the Index uses the unexported `badge`, and the Package's button reads State:

@file ref-package-broken index.yaml

@file ref-package-broken shared/ui/components/button.comp.yaml

@problems ref-package-broken
