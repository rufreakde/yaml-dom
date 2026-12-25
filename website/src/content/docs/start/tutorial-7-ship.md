---
title: 7. Ship it
summary: Build the finished site and put it on a web server.
order: 16
group: Tutorial
---

## Last touches

Two things belong in the `<head>` of a public site: a description for search engines and an icon. The icon is a file in a new folder `assets/`, which is copied into the built site as it is.

@file cafe-7 index.yaml

`meta` is a map of name and content. `link` is a list, one entry per `<link>`, and the icon's address starts with `/assets/`.

A Page can replace single entries. The item pages get a description of their own, and keep everything else:

@file cafe-7 pages/item.page.yaml

## Build

`yamldom watch` is for working. For the files to publish:

```sh
yamldom build --release cafe
```

```text
wrote dist/assets/
wrote dist/hours/index.html
wrote dist/index.html
wrote dist/menu/cardamom-bun/index.html
wrote dist/menu/flat-white/index.html
wrote dist/menu/plum-cake/index.html
wrote dist/menu/rye-toast/index.html
wrote dist/styles.css
built 8 files
```

## What was built

```text
dist/
├─ index.html                      the Index
├─ hours/index.html                pages/hours.page.yaml
├─ menu/
│  ├─ flat-white/index.html        pages/item.page.yaml, once per item
│  ├─ cardamom-bun/index.html
│  ├─ rye-toast/index.html
│  └─ plum-cake/index.html
├─ styles.css                      the stylesheets of all Components in use
└─ assets/icon.svg                 copied as it is
```

Plain HTML and CSS. There is no JavaScript, because no Component named a script, and nothing of yamldom that would have to run in the browser. This is the finished main page:

@output cafe-7

Without `--release`, a build also writes notes into the HTML (a `data-yd-in` attribute on every Component and a few comments) that let `yamldom import` turn the page back into yamldom. `--release` leaves them out. The `id` and `data-yd` attributes stay; the styles depend on `data-yd`.

`dist/` is replaced as a whole by every build, and only when the build succeeds. Do not edit it by hand, and do not commit it.

## Put it on a web server

Copy the contents of `dist/` to any server that delivers files. There is nothing to install or run on it.

One thing to know: the links in this site start with `/`, as in `/hours/`. They are right when the site is at the top of its address, such as `https://kilnandcrumb.example/`. In a subfolder, such as `https://example.com/cafe/`, they would point outside it. yamldom writes the links exactly as you wrote them.

To try the built site on your own machine, serve the folder with any static server, for example:

```sh
python -m http.server --directory cafe/dist
```

## Where to go from here

You have learned to build a release, what it contains, and that publishing is copying one folder. That is the whole tutorial: Components, Inputs, Data files, loops, Slots, Features, Pages and styles.

- The [guides](../../guides/loop-over-data/) each solve one task, such as [reading from a database](../../guides/sqlite/) or [adding a script](../../guides/scripts/).
- [Project structure](../../reference/project-structure/) describes the folders you made along the way.
