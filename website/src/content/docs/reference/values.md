---
title: "Values and ${…}"
summary: How a value from an Input, a Data file, a loop or State is put into a page, and what happens when the value is not there.
order: 4
pane: Example
---

## Inserting a value

`${name}` is replaced by the value called `name`. It can stand anywhere a value is written: as the text of an Element, in an attribute, in an Input passed to a Component, in `$head`.

| Written | Inserts |
|---|---|
| `${title}` | The value named `title` |
| `${plan.name}` | The entry `name` of the map `plan`. Dots reach as deep as the data goes: `${book.author.name}` |
| `${state.siteName}` | The State entry `siteName`, declared under `$state` in the Index |
| `${ui.prices}` | The Data file `prices` of the Package imported as `ui` |
| `${products.length}` | The number of items in the list `products` |
| `$${` | A literal `${`, for a page that has to show one |

Spaces just inside the braces are ignored: `${ title }` is `${title}`. A `${` that is never closed is an error.

## Alone, a value keeps its type

When a value consists of exactly one `${…}` and nothing else, what is passed on is the value itself, with its type:

```yaml
- pricing:
    plans: ${plans}             # the list
    count: ${state.cartCount}   # the number
    featured: ${plan.featured}  # true or false
```

This is how a whole Data file is handed to a Feature, and how a switch reaches a boolean attribute.

## Inside text, a value becomes text

As soon as there is anything around the `${…}`, or more than one of them, the result is text:

```yaml
class: card card--${variant}
label: ${count} items
```

| The value is | It is inserted as |
|---|---|
| text | itself |
| a number | the number in plain form: `129`, `9.5` |
| `true`, `false` | the words `true`, `false` |
| missing | nothing |

Lists and maps are not meant to be inserted into text; read one of their entries instead.

## `.length`

`${list.length}` is the number of items in a list, and `0` when the list is missing. It is the only thing that can be computed from a value. There are no sums, no formatting and no functions: a page that needs a price with a currency sign, or a count of something else, gets the finished text or number in its data.

## Values that are not there

yamldom tells three cases apart.

**A field that some item lacks is a missing value.** If one product has no `badge`, `${product.badge}` is simply nothing for that product: an attribute given it is left out, text built with it has a gap, and `$if: ${product.badge}` does not hold. Nothing is reported, because data with gaps is normal. An empty value in YAML and a `NULL` from a database are missing in the same way. Reading on from something that is missing, or from something that is not a map, is missing too. [Types](../types/) lists what a missing value does in each place.

**A field that no item has is still missing, but is reported as a warning.** If none of the products has a `bagde`, the line that reads `${product.bagde}` can never show anything, which is almost always a typing mistake. The warning says the value is always empty and lists the fields the items do have. Testing such a field with `$if` is not reported: asking whether something exists is not a mistake when it does not.

**A name that does not exist at all is an error.** `${prodcut.name}` where nothing is called `prodcut`, an Input that was never declared, a State entry that `$state` does not have: the build stops and the Problem lists the names that can be read at that point, each with a sample of its value.

## Which names can be read where

| In | `${…}` can read |
|---|---|
| the Index | Data files and Query files it imports, by their import name; State |
| a Page | the same, and the item of its own `$each` |
| a Feature | its Inputs; Data files it imports itself; State |
| a Component | its Inputs; Data files it imports itself; State |
| inside `$each: item in ${list}` | everything outside the loop, and `item` |
| a file of an imported Package | its Inputs and its own Data files, but **not** State |

- Names do not travel on their own. A Component cannot read a Data file that only the Index imports; the Index passes the data, or part of it, as an Input.
- State is the exception: every file of the Project can read `${state.name}` without it being passed. A Package cannot, because it must work in any Project. See [Package](../files/package/).
- A loop's item name hides an outer value of the same name while the loop runs.
- `state` is always State. Do not give an Input or an import that name.

## Everything inserted is escaped

A value is written into the page as text, never as markup. `<`, `>` and `&` become `&lt;`, `&gt;` and `&amp;`, and quotes inside an attribute are made safe. There is no way to insert raw HTML from a value, so data cannot break or take over a page.

The one place where text is written untouched is inside a `script` or `style` Element, where HTML itself does not read `<` and `&` as markup.

A value whose name looks like a credential (`password`, `token`, `apiKey` and the like) is reported as a warning when it is put into a page, since everything in a built page is public.

## Whitespace is yours

Text is written exactly as it stands in the source. yamldom never adds a space or a line break between two neighbouring items, because in HTML a space between inline Elements is visible. A space that is wanted has to be written, and since YAML drops spaces at the ends of unquoted text, it is written in quotes:

```yaml
- strong: ${book.title}
- " by ${book.author.name}"
```

<!-- pane -->

## State, a Data file and a loop

The Index reads State and the length of the Data file inside text, and passes the whole list on:

@file ref-values index.yaml

The second book has no `note`, and its title contains characters that mean something in HTML:

@file ref-values data/books.data.yaml

The Component reads its Inputs, the loop's item, and State:

@file ref-values components/shelf.comp.yaml

The title is escaped, the missing note leaves nothing behind, and `$${` came out as `${`:

@output ref-values

## Names that do not exist

@file ref-values-broken index.yaml

@problems ref-values-broken
