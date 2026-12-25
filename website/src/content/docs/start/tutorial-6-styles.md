---
title: 6. Styles
summary: Give each Component its own stylesheet, and share colours and sizes through Design tokens.
order: 15
group: Tutorial
---

## A stylesheet belongs to one Component

yamldom has no stylesheet for the whole site. Each Component names its own with `$style`, and the rules in it reach that Component and nothing else. Make a folder `styles`, and add a first line to three Components:

@file cafe-6 components/pageFrame.comp.yaml

The stylesheet is ordinary CSS:

@file cafe-6 styles/pageFrame.css

- `:scope` is the Component's root Element, here the outer `<div>`.
- Every other selector only finds Elements inside this Component. `header`, `a` and `footer` need no class to keep them apart from the rest of the site.

`menuItem` and `navLink` get theirs in the same way:

@file cafe-6 styles/menuItem.css
@file cafe-6 styles/navLink.css

## Why it cannot leak

Both `pageFrame.css` and `menuItem.css` have a rule for `a`, with different colours. They do not collide. This is the stylesheet yamldom builds from the three files:

@output cafe-6 styles.css

Each file is wrapped in a CSS `@scope` rule. It starts at the Element that carries the Component's `data-yd` name and stops at the next Element that has a `data-yd` of its own. So:

- the `a` rule of `menuItem` reaches the links in menu items only;
- the `a` rule of `pageFrame` reaches the café's name in the header, but not the two `navLink`s beside it and not the menu inside `<main>`. Those are other Components sitting in its Slots, and a Component's rules stop where another Component begins.

You can write short selectors and never think about the rest of the site.

One stylesheet cannot serve two Components:

@problems cafe-6-broken

## Design tokens

What the Components should share are values: colours, a font, a spacing. These are **Design tokens**, declared once in the `$head` of the Index:

@file cafe-6 index.yaml

Each token becomes a CSS custom property, with the name turned from camelCase into CSS spelling: `colorBrand` is `--color-brand`, used as `var(--color-brand)` in any stylesheet. This is what the build puts into the `<head>` of every page:

```html
<style>*,*::before,*::after{box-sizing:border-box}body{margin:0}</style>
<style>:root{--color-ink:#2b2622;--color-muted:#7a6f66;--color-line:#e6ddd3;--color-brand:#a4502a;--font-body:Georgia, serif;--space:1.5rem}</style>
<link rel="stylesheet" href="styles.css">
```

The first line is the **Reset**, switched on with `reset: true`: no margin on `<body>` and border-box sizing everywhere. It is fixed; you can switch it on, not change it. The second line is the tokens.

`tokens` and `reset` are written in the Index only and apply to every Page. Hex colours are in quotes because `#` starts a comment in YAML.

The remaining Components (`welcome`, `openingHours`, `itemDetail`) get their stylesheets the same way.

## Next

You have learned that `$style` gives a Component a stylesheet that reaches only itself, and that tokens carry the values all of them share. The site is finished; [7. Ship it](../tutorial-7-ship/) builds it for a web server.
