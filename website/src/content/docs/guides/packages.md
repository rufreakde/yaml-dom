---
title: Share Components between projects
summary: Turn a folder of Components into a Package that other Projects import under one name.
order: 9
pane: Example
---

## Steps

1. Put the shared files into a folder of their own, laid out like a Project: `components/`, `features/`, `styles/` and so on.
2. At the top of that folder write `exports.yaml`. It has one key, `$export`, which lists what the Package offers and under which names:

   ```yaml
   $export:
     button: components/button.comp.yaml
     panel: components/panel.comp.yaml
   ```

3. In the Project that uses it, import the folder:

   ```yaml
   $import:
     ui: ./shared/ui
   ```

4. Use what it offers with the import name in front: `ui.button`, `ui.panel`.

## Where the folder can be

The path is written from the folder that holds `index.yaml`. In the example the Package lies inside the Project, in `shared/ui`. A Package beside the Project, shared by several, is imported with `../`:

```yaml
$import:
  ui: ../ui-kit
```

This is the only way to use files from outside a Project. A single file can only be imported from inside the Project's own folder.

## What a Package can and cannot see

- **Paths inside a Package start at its own top folder.** `styles/button.css` in the example means `shared/ui/styles/button.css`. A Package works the same wherever it is put.
- **Only exported names can be used.** `draft.comp.yaml` in the example is not listed, so it is private; the failing variant on the right tries to use it.
- **A Package cannot read the Project's State.** It gets values through Inputs only. Its stylesheets can still use the Project's Design tokens, since those are CSS custom properties of the page.
- **The import name is not part of the page.** Ids and `data-yd` use the plain Component name: `index-button-1`, not `index-ui-button-1`.

A Package may also export Features, Specs and Data files. An exported Data file is read as `${ui.prices}`.

## Remote Packages

A Package can also be a git repository, imported by its address and a version, which is a tag or a branch:

```yaml
$import:
  ui: https://example.com/ui-kit.git@v1.2.0
```

The first `yamldom build` downloads it and appends a **Pin** to that line: `#` and a hash of the Package's whole content. Later builds compare the download with the hash and stop if they differ, so the same line always means the same files. There is no lock file; the Pin in the import line is all there is. `yamldom check` does not add a Pin and fails when one is missing.

## Related

- [Package files](../../reference/files/package/)
- [`$import`](../../reference/keywords/import/) in the reference

<!-- pane -->

## The Package

@file guide-package shared/ui/exports.yaml
@file guide-package shared/ui/components/panel.comp.yaml
@file guide-package shared/ui/components/button.comp.yaml
@file guide-package shared/ui/styles/button.css

Not exported:

@file guide-package shared/ui/components/draft.comp.yaml

## The Project that uses it

@file guide-package index.yaml

## What is built

@output guide-package

## When something is not exported

The Index uses `ui.draft`:

@problems guide-package-broken
