---
title: See what a change did
summary: Previews show every Component on its own. Snapshots are pictures of every page and Component, and can tell you which ones a change altered.
order: 12
pane: What you get
---

## Preview a Component on its own

A Component is easier to work on when you can see it apart from the site. Give it a `$preview` block: each entry is a name and the Inputs to show it with.

```yaml
$preview:
  default: { name: Oak serving tray, href: /products/oak-tray/, image: /assets/oak-tray.svg, $width: 300 }
  withBadge: { name: Wool blanket, href: /products/wool-blanket/, image: /assets/wool-blanket.svg, badge: Sale, $width: 300 }
```

Then build the previews:

```sh
yamldom preview
```

This writes a small site into `previews/`: a list of all Components, and a page for each, showing it once per entry. The pages use the Project's own `$head`, so Design tokens, fonts and the Reset apply as they do on the real site.

- `$width`, in pixels, shows the Component no wider than that. Use it for a Component that normally sits in a column, such as a card.
- A Component without `$preview` is shown once, with values made up from the types of its Inputs. That is enough to see that it builds; real values make a useful preview.
- A mistake in `$preview`, such as an Input that does not exist, is a Problem like any other, and points into the Component file.

`$preview` has no effect on the site itself.

## Take pictures

```sh
yamldom snapshot
```

This builds the site and the previews in a temporary folder, opens each page in a browser without a window, and writes a picture of it to `snapshots/`:

```text
snapshots/
├─ pages/
│  ├─ index.desktop.png
│  ├─ index.phone.png
│  └─ products/oak-tray.desktop.png …
└─ components/
   ├─ productCard.desktop.png
   └─ productCard.phone.png …
```

Every page and every Component preview is pictured at two widths: `desktop` (1280 wide) and `phone` (500 wide).

The pictures are taken by a browser that is already on your computer: Chrome, Edge or Chromium. yamldom finds it on its own. If it is somewhere unusual, name it:

```sh
YAMLDOM_BROWSER="/usr/bin/chromium" yamldom snapshot
```

## Find out what changed

```sh
yamldom snapshot --compare
```

This takes the pictures again and holds them against the ones from last time:

```text
changed  pages/index.desktop.png
changed  pages/index.phone.png
2 changed, 0 new, 0 gone, 46 the same
before and after, side by side: snapshots/changes/
```

For each picture that changed, `snapshots/changes/` gets one image with the old picture on the left, the new one on the right, and a red frame around the area that differs.

Two pictures count as the same when fewer than one point in a thousand differs, which lets through the slight grain of text rendering. A page that shows something different every time, such as a clock or a countdown, will always count as changed.

## Know beforehand what a change reaches

Before changing a Component, ask which pages it ends up on:

```sh
yamldom describe price --impact
```

```text
components/price.comp.yaml
├─ features/cartSummary.feature.yaml
│  └─ pages/cart.page.yaml  ->  /cart/
├─ features/productDetail.feature.yaml
│  └─ pages/product.page.yaml  ->  /products/wool-blanket/ (+3 more)
└─ features/productGrid.feature.yaml
   └─ index.yaml  ->  /

a change reaches 6 of 6 pages
```

The tree reads from the file you named down to the pages: what imports it, what imports that, and the addresses written at the end. `--blast-radius` is another name for `--impact`.

## In a pull request

Pictures make a change reviewable by someone who does not want to check out the branch. This workflow takes the snapshots of a Project on every pull request and attaches them to the run:

```yaml
name: Snapshots
on: pull_request

jobs:
  snapshots:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - run: go install github.com/rufreakde/yaml-dom/cmd/yamldom@latest
      - run: yamldom snapshot
      - uses: actions/upload-artifact@v4
        with:
          name: snapshots
          path: snapshots/
```

GitHub's runners come with Chrome, so nothing else has to be installed. To report what changed, keep the pictures of the main branch (as an artifact or in a cache), put them into `snapshots/` before the step, and run `yamldom snapshot --compare`.

`snapshots/` and `previews/` are output, like `dist/`: a new Project's `.gitignore` leaves them out.

## For an AI assistant

An assistant that can read pictures does not need a browser of its own. It runs `yamldom snapshot`, reads the pictures, and sees what it built. After a change it runs `yamldom snapshot --compare` and looks only at what `changes/` holds.

<!-- pane -->

## A Component, previewed

The `productCard` of the [shop example](../../start/examples/), with the two entries of its `$preview`:

<img src="../../img/preview-productCard.png" alt="The preview page of productCard: the card shown twice, once plain and once with a Sale badge" loading="lazy" />

## A change, before and after

One line was changed in the shop's `index.yaml`:

```diff
           - hero:
               kicker: New this season
-              title: Simple things for the home
+              title: Plain things for the home
```

`yamldom snapshot --compare` reported the front page as changed and wrote this picture, the old page on the left and the new one on the right:

<img src="../../img/snapshot-compare.png" alt="The shop's front page before and after: the headline differs, and the new one is framed in red" loading="lazy" />
