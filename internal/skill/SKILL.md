---
name: yamldom
description: Work in a yamldom Project, a folder with index.yaml plus *.comp.yaml, *.feature.yaml, *.page.yaml and *.data.yaml files that compile to static HTML. Use when creating or editing those files or running the yamldom command.
---

# yamldom

`yamldom build` turns a Project of YAML files into static HTML. A key that starts with `$` is a keyword; every other key is a name the author chose.

## Layers

Each layer is built only from the one below it.

| File | Holds |
|---|---|
| `components/x.comp.yaml` | HTML Elements. The only place they are written. `$inputs`, `$root` (one Element), `$style`, `$slot` |
| `features/x.feature.yaml` | An arrangement of Components: `$inputs`, `$content`, `$slot` |
| `index.yaml`, `pages/x.page.yaml` | A page: `$import`, `$head`, `$body` listing Components and Features |
| `data/x.data.yaml` | Plain values, read as `${name.field}` |

Every path is written from the Project folder.

## Loop

1. **Ask.** `yamldom describe` lists pages, Components, Features and data. `yamldom describe <name>` gives a Component's Inputs and Slots or a Data file's fields with sample values; add `--impact` for the pages a change to it reaches. `yamldom describe element <name>` gives an Element's attributes.
2. **Create.** `yamldom create component|feature|page|data <name> [input:type …]` writes a valid file in the right folder and prints the lines that use it.
3. **Edit** the YAML.
4. **Check.** Run `yamldom check --json` until `"ok": true`. Each problem carries `file`, `line`, `column` and `help`. When it carries `replace`, put that text in place of the `length` characters at that position.
5. **Look.** `yamldom snapshot` writes a picture of every page and Component to `snapshots/`; `--compare` names the ones that changed. Read the pictures.

Done means `check` reports `"ok": true` with the warnings read.

## Shapes

```yaml
# index.yaml or a Page
$import:
  card: components/card.comp.yaml
  products: data/products.data.yaml
$body:
  - $each: product in ${products}
    $key: product.id            # a bare path, differs per item
    $content:
      - card:
          title: ${product.name}
          $slots:
            body:
              - badge: { label: New }
  - $if: ${products.length} == 0
    $content: [ emptyNote: ]
    $else: [ footer: ]
```

```yaml
# components/card.comp.yaml
$inputs:
  title: string
  kind: { enum: [calm, loud], default: calm }
$root:
  article:
    class: card card--${kind}
    $content:
      - h2: ${title}
      - $slot: body
```

## What describe cannot tell you

- Attributes are camelCase (`ariaLabel`, `viewBox`); a boolean attribute is `true`.
- Text and Elements go in a Component. A page lists only Components and Features.
- `${…}` inside `{ }` or `[ ]` is quoted: `{ title: "${name}" }`.
- `$if` tests presence, `==` and `!=`. Compute anything else in the data.
- A stylesheet belongs to one Component and reaches only it. Shared values are `tokens` in the Index's `$head`.
- A link starts with `/`.

Full reference: https://rufreakde.github.io/yaml-dom/llms.txt
