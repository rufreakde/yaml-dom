# Sample online shop

![The home page of this example](assets/preview.png)

A small shop, "Fjord Goods", and the first project written in yamldom. It began as a paper exercise to test the format in [SPEC.md](../../SPEC.md) before a compiler existed, and its findings shaped the spec; the history is below. It now builds and runs:

```
yamldom watch examples/shop-prototype
```

Everything in it is invented, including the pictures, which are drawn as SVG.

## What is here

```
index.yaml                 the shop front page, plus State and Design tokens for every page
pages/cart.page.yaml       the cart
pages/product.page.yaml    one Document per product, looped over the catalogue
data/                      the catalogue (a SQLite database read through products.query.yaml,
                           rebuilt from shop.seed.sql) and a sample cart (plain YAML)
components/                18 Components
features/                  6 Features, including the page frame (shell)
styles/  scripts/          one stylesheet per Component; three scripts
assets/                    the hero and product pictures
```

Read in this order: `index.yaml`, `pages/product.page.yaml`, `features/shell.feature.yaml`, `features/productGrid.feature.yaml`, `components/productCard.comp.yaml`.

The three scripts are TypeScript and need `esbuild` on the PATH; without it the build skips them with a warning and the page still works, minus the cart counter.

## History: what the first rebuilds settled

### What the first rebuild confirmed

| Gap in version 1 | Now |
|---|---|
| Two Projects for two pages; a Project per product | One Project. `product.page.yaml` is 26 lines and yields a Document per product. |
| State and tokens copied into each Index | Written once in `index.yaml`. |
| Catalogue inline in `$state` | In `data/products.data.yaml`. The Index went from about 90 lines to 55, none of them product data. |
| `hasBadge` + `badge`, `onSale` + `was` | One optional Input each, tested by `$if`. The data no longer carries booleans or empty placeholders. |
| No conditional attributes | `navLink` emits `aria-current` only on the current page. |
| A generated id in a link | `href: "#products"`, set through an `anchor` Input. |
| One stylesheet shared by two Components | One file each, sharing a mixin through the preprocessor. |
| Inputs passed down just to reach a Component | Features read `${state.…}` directly; `topBar` and `pageFooter` lost most of their Inputs. |

### Settled by the second rebuild

| Gap in version 2 | Now |
|---|---|
| Page frame repeated in every page | Written once in `shell.feature.yaml`, which leaves a `main` Slot. The cart page is 18 lines, the product page 20. |
| Unclear what a Page inherits from `$head` | A Page overrides the Index's `$head` key by key, so the pages state only title and meta. |
| `id` on a use looked like an Input | `$id`. |
| Passing on a missing value | A field absent from the data passes as a missing Input. |
| Unused-file warning on Sass partials | The warning covers only `.yaml` files. |

### Accepted costs

- Marking the current page takes one optional Input per link (`shopCurrent`, `cartCurrent`), because nothing compares a link with the page being built.
- Nesting is deep in `productGrid.feature.yaml`. This is the layer split working as designed.
- Prices arrive as ready-made text; there is no value formatting.
