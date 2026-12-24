# Deals page reference

![The home page of this example](assets/preview.png)

A deals page for an invented shop, "Kontor", built to answer one question: **can yamldom reproduce the core of a real, busy e-commerce page?** The model was the kind of page a large marketplace uses for its daily deals. Only the structure and features were taken as a reference. The brand, every product, every text, the pictures, the colours and the layout details are invented here.

```
yamldom watch examples/deals-prototype
```

## What it covers

| Feature of such a page | How it is done here |
|---|---|
| Header with brand, delivery location, search with a department selector, account, orders, cart | `siteHeader` with three Slots, filled by the `topBar` Feature |
| Section strip under the header, current section marked | `stripLink`, looped over `data/site.data.yaml` |
| Department chips above the grid | `categoryChips`, looped over a database query |
| Filter sidebar: department, discount, price, rating | `dealFilters`: four `filterGroup`s of `filterOption`s |
| Deal grid: picture, discount badge, deal label, price and old price, title, stars, claimed bar, countdown | `dealCard`, looped over the deals query |
| Live filtering, search, result count, "no results" | `scripts/dealFilter.js`, reading `data-` attributes the Components write |
| Running countdowns | `scripts/countdown.js` |
| A page per deal, with add to cart | `pages/deal.page.yaml`, one Document per row; `scripts/addToCart.js` |
| Footer with link columns and back to top | `pageFooter`: two nested loops |
| Narrow screens | Media queries inside the Component stylesheets |

The project is 20 Components, 6 Features, one Index and one looped Page, and builds to 17 Documents. The catalogue is a SQLite database (`data/shop.sqlite`, rebuilt from `data/shop.seed.sql`).

## How it went

It built on the first run and every feature above was checked in a browser: each filter, the chips, the search, the empty state, the countdown, the cart count across pages, and the narrow layout.

What worked well:

- **The Index is 53 lines** and reads as the page outline: heading, chips, then a layout with filters on one side and results on the other.
- **Data from a database fits naturally.** Three query files feed the header's department selector, the chips, the sidebar and the grid. A `NULL`-free schema meant no special cases.
- **Interactivity without a runtime.** Components write `data-department`, `data-discount`, `data-price` and `data-rating`; a small script filters by them. yamldom stays build-time only and the page is still fully interactive.
- **Scoped styles held up.** Twenty stylesheets use bare selectors such as `img`, `button` and `h2` with no clashes.

Where the format struggled:

1. **No way to count a list.** The "16 deals" figure comes from a `SELECT COUNT(*)` query, and reading its single row takes an `$each` loop (`features/dealList.feature.yaml`).
2. **The page-wide reset has no home.** With no global styles, `margin: 0` sits in a `style` attribute on `$body`, repeated in the Index and the Page. A Page does not inherit `$body` attributes the way it inherits `$head`.
3. **Resets are repeated per Component.** Border-box sizing and link styling come from a shared Sass mixin that most stylesheets include.
4. **A Component cannot style what is put in its Slots.** `footerColumn` could not colour its links, because they belong to `footerLink`. This is the scoping rule working as designed, but it was the one visual bug in the first build.
5. **Very small Components multiply.** `searchOption` is a single `<option>` and `footerLink` a single `<li>`, each a file of its own, because a Feature may not contain Elements.
6. **Behaviour that spans Components has no natural owner.** `dealFilter.js` touches the sidebar, the chips, the search box and the grid; it is attached to `dealGrid` because a script must belong to one Component.
7. **Filtering is in the browser only.** A build-time page per department would need one query file per department, since `$if` cannot compare values.
8. **No inline SVG.** The brand mark is a letter in a circle and the product pictures are separate `.svg` files.
9. **Deep nesting.** The footer's two nested loops put a use 15 levels in (`features/pageFooter.feature.yaml`).

Not exercised: TypeScript (esbuild is not installed here, so the scripts are plain JavaScript), fonts, Packages.

## Added to the format since

Three of the struggles above led to changes in yamldom, and this project now uses them:

- **Counting a list**: `${deals.length}` replaced the `SELECT COUNT(*)` query and the one-row loop.
- **A page-wide baseline**: `reset: true` in the Index's `$head` replaced the `margin: 0` on every `$body`.
- **Equality in `$if`** (`==` and `!=`) now exists, so a build-time page per department no longer needs a query file each.

A Feature may also own a script now, which gives `dealFilter.js` a more natural home than `dealGrid`.
