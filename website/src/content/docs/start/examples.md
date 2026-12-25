---
title: Live examples
summary: Four complete sites written in yamldom, built by yamldom when this documentation is built, and served here so you can click through them.
order: 4
---

Each example is a whole Project in the repository's [`examples/`](https://github.com/rufreakde/yaml-dom/tree/main/examples) folder. Open one, look around, then read its source: every page you see is a few YAML files.

All four are invented: the shops, products, videos and titles do not exist.

## Fjord Goods, a small shop

<a href="../../examples/shop/"><img src="../../examples/shop.png" alt="The front page of the Fjord Goods shop" loading="lazy" /></a>

A product catalogue read from a SQLite database, one page per product, a cart badge with an inline SVG icon, and a newsletter form.

<p class="next"><a class="go" href="../../examples/shop/">Open the shop</a> <a class="go alt" href="https://github.com/rufreakde/yaml-dom/tree/main/examples/shop-prototype">Read its source</a></p>

## Kontor, a deals page

<a href="../../examples/deals/"><img src="../../examples/deals.png" alt="The deals page with a grid of offers" loading="lazy" /></a>

A grid of offers with filters, a search box and countdowns. The data is one file; the number of deals comes from `${deals.length}`.

<p class="next"><a class="go" href="../../examples/deals/">Open the deals page</a> <a class="go alt" href="https://github.com/rufreakde/yaml-dom/tree/main/examples/deals-prototype">Read its source</a></p>

## Tidepane, a video site

<a href="../../examples/video/"><img src="../../examples/video.png" alt="The video site's front page with a grid of videos" loading="lazy" /></a>

A front page with topic chips, a watch page per video with an "up next" list, and channel pages.

<p class="next"><a class="go" href="../../examples/video/">Open the video site</a> <a class="go alt" href="https://github.com/rufreakde/yaml-dom/tree/main/examples/video-prototype">Read its source</a></p>

## Quirefold, a comics library

<a href="../../examples/manga/"><img src="../../examples/manga.png" alt="The comics library's front page" loading="lazy" /></a>

A catalogue with a carousel, a page per title with its chapters, a reader, and a light and dark theme.

<p class="next"><a class="go" href="../../examples/manga/">Open the library</a> <a class="go alt" href="https://github.com/rufreakde/yaml-dom/tree/main/examples/manga-prototype">Read its source</a></p>

## One thing to know

An example is written to be served from the top of its own site. Here each sits in a subfolder, so the links in its pages are adjusted when the documentation is built. A few links that a script puts together while you use the page are not, and may lead nowhere. Run an example on your own computer to see it exactly as written:

```sh
yamldom watch examples/shop-prototype
```
