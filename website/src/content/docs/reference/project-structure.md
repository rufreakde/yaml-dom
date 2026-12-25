---
title: Project structure
summary: A yamldom Project always has the same folders, and a file's folder and ending say what it is. The layout is fixed, not a convention.
order: 1
pane: Rules and Problems
---

## The layout

```text
my-site/
├─ index.yaml              the main page; exactly one
├─ yamldom.config.yaml     settings of the compiler
├─ exports.yaml            optional; makes the Project a Package
├─ components/             *.comp.yaml
├─ features/               *.feature.yaml
├─ pages/                  *.page.yaml
├─ data/                   *.data.yaml, *.query.yaml and the databases they read
├─ specs/                  *.spec.yaml
├─ styles/                 CSS, SCSS and the like
├─ scripts/                JavaScript, TypeScript and the like
├─ assets/                 images, fonts and other files copied as they are
└─ dist/                   what a build writes; never edited by hand
```

`yamldom init` creates the folders, the Index and the config file.

## What each folder holds

| Folder | File ending | What the file is |
|---|---|---|
| (top) | `index.yaml` | The **Index**: the main page of the whole Project |
| `components/` | `.comp.yaml` | A **Component**: HTML Elements and Slots. The only place Elements are written |
| `features/` | `.feature.yaml` | A **Feature**: an arrangement of Components and other Features |
| `pages/` | `.page.yaml` | A **Page**: every page besides the Index |
| `data/` | `.data.yaml` | A **Data file**: plain values a page shows |
| `data/` | `.query.yaml` | A **Query file**: rows read from a SQLite database |
| `specs/` | `.spec.yaml` | A **Spec**: the definition of an Element of your own |

`styles/`, `scripts/` and `assets/` hold ordinary files. yamldom does not look inside them; it hands a stylesheet or script to the Component that names it, and copies `assets/` into the built site.

## The ending and the folder go together

The ending says what a file is, and each kind lives in exactly one folder. `card.comp.yaml` in `features/` is an error, and so is a file with an ending yamldom does not know. One file holds one thing: one Component, one Feature, one Page.

Inside a standard folder you may group files in subfolders as you like:

```text
components/
├─ cards/
│  ├─ productCard.comp.yaml
│  └─ teaserCard.comp.yaml
└─ siteHeader.comp.yaml
```

## Where a page ends up

| Source | Written to | Address |
|---|---|---|
| `index.yaml` | `dist/index.html` | `/` |
| `pages/about.page.yaml` | `dist/about/index.html` | `/about/` |
| a Page with `$path: shop/sale` | `dist/shop/sale/index.html` | `/shop/sale/` |
| a Page with `$each` | one folder per item, named by its `$path` | one address per item |

All stylesheets of the Components in use are merged into `dist/styles.css`.

<!-- pane -->

## What is built

- The Index and every Page in `pages/` are where a build starts. Nothing has to import them.
- Every other file takes part only when something imports it.
- A `.yaml` file that nothing imports is reported as a warning: it is not part of the site.

## Paths are read from the top

Every path in a Project is written from the folder that holds `index.yaml`, whichever file it is written in:

```yaml
$import:
  card: components/cards/productCard.comp.yaml
  products: data/products.data.yaml
```

There are no `../` paths between files of one Project. A file outside the Project is reached by importing its folder as a Package.

## The rules, and what breaking them says

**Exactly one `index.yaml`.** A second one anywhere below is an error:

```text
error: `blog/index.yaml` is a second index.yaml, and a Project has exactly one
  --> blog/index.yaml
help: index.yaml is the main page of the whole Project. Another page is a Page file in pages/; a separate site is a Project in its own folder, outside this one.
   |
   |   pages/blog.page.yaml
```

**Each kind of file in its folder.**

```text
error: `features/card.comp.yaml` is a Component, and those live in `components/`
  --> index.yaml:2:9
   |
 2 |   card: features/card.comp.yaml
   |         ^^^^^^^^^^^^^^^^^^^^^^^ outside components/
   |
help: the folder a file is in is part of what it is. Move the file into `components/` and point here at its new place.
   |
 2 |   card: components/card.comp.yaml
```

**Folders nest at most ten deep.** The limit keeps a Project easy to find your way in. It can be changed with `depth` in `yamldom.config.yaml`, or for one run with the `YAML_DOM_PROJ_DEPTH` environment variable.

**`dist/` belongs to the compiler.** It is replaced as a whole by every build, and only when the build succeeds: a failed build leaves the last good site in place.

## A Project inside a Project

A folder with its own `exports.yaml` is a **Package**. It follows the same layout inside, and the surrounding Project does not look into it except through what it exports.
