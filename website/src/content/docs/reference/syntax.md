---
title: Syntax
summary: A yamldom file is an ordinary YAML file. This page says how yamldom reads its maps, lists and values, which words belong to yamldom, and where quotes are needed.
order: 2
pane: Example
---

## Plain YAML

Every yamldom file is YAML and nothing else: there is no dialect and no special parser, so any YAML editor, formatter or linter works on it. If you have not written YAML before, three shapes are all there is:

| Shape | Written | yamldom uses it for |
|---|---|---|
| A **map**: names with values | `title: Oak Stool`, one pair per line, indented under what it belongs to | The top of every file, the attributes of an Element, the Inputs of a use |
| A **list**: items in order | each item on its own line after `- ` | What is inside an Element, what a page shows, the items of a Data file |
| A single **value** | `Oak Stool`, `129`, `true` | Text, numbers and switches |

Indentation is what puts one thing inside another. Use spaces, two per level; YAML does not accept tabs.

## Words with `$` and words of yours

A key that starts with `$` is a **Reserved keyword**: a word of the yamldom language. Every other key is a name: of an Element, an attribute, a Component, a Feature, an Input, a Slot, a State entry or an import. The two can never be confused, which is why you may call an Input `content` or a Component `head`.

- Reserved keywords are lowercase: `$import`, `$body`, `$each`.
- Names are written in camelCase: `productCard`, `ariaLabel`, `siteName`.
- Element and attribute names are turned into their HTML spelling for you. `ariaLabel` becomes `aria-label`, `dataUserId` becomes `data-user-id`, `httpEquiv` becomes `http-equiv`. Attributes that HTML writes as one word stay one word: `readonly`, `maxlength`, `colspan`. A spelling the rule gets wrong is corrected with [`names`](../files/config/) in the config file.
- An import name may not contain a dot. The dot is what separates a Package from one of its members, as in `ui.button`.

A key that starts with `$` and is not in the table below is an error, and so is a Reserved keyword in a place it does not belong.

## The Reserved keywords

| Keyword | Where it is written | What it is |
|---|---|---|
| [`$import`](../keywords/import/) | Index, Page, Feature, Component | Names the files and Packages this file uses |
| [`$preview`](../keywords/preview/) | Component | The sets of Inputs the Component is shown with in previews |
| [`$export`](../keywords/export/) | `exports.yaml` | Lists what a Package offers to others |
| [`$state`](../keywords/state/) | Index | Values every file of the Project can read |
| [`$head`](../keywords/head/) | Index, Page | What goes into `<head>` |
| [`$body`](../keywords/body/) | Index, Page | What the page shows |
| [`$each`](../keywords/each/) | Index, Page, Feature, Component; also at the top of a Page | Repeats its content once per item of a list |
| [`$key`](../keywords/key/) | beside `$each` | The value that tells the items of a loop apart |
| [`$if`](../keywords/if/) | Index, Page, Feature, Component | Keeps its content only when a test holds |
| [`$else`](../keywords/else/) | beside `$if` | What is shown when the test does not hold |
| [`$path`](../keywords/path/) | Page | The address a Page is written to |
| [`$inputs`](../keywords/inputs/) | Component, Feature | The values a user of the file must or may pass |
| [`$root`](../keywords/root/) | Component | The one Element everything else is inside |
| [`$style`](../keywords/style/) | Component | The Component's stylesheet |
| [`$script`](../keywords/script/) | Component, Feature | A script loaded on every page that uses the file |
| [`$content`](../keywords/content/) | on an Element, under `$if` and `$each`, at the top of a Feature, under `$body`; in a Spec | What is inside; in a Spec, what is allowed inside |
| [`$slot`](../keywords/slot/) | Component, Feature | Leaves a named opening for the user to fill |
| [`$slots`](../keywords/slots/) | on a use, in an Index, Page or Feature | Fills the Slots of a Component or Feature |
| [`$id`](../keywords/id/) | on a use of a Component | Sets the id of that use by hand |
| [`$comment`](../keywords/comment/) | Component | Writes an HTML comment |
| [`$db`](../keywords/db/) | Query file | The SQLite database to read |
| [`$query`](../keywords/query/) | Query file | The `SELECT` whose rows are the data |
| [`$name`](../keywords/spec-keywords/) | Spec | The tag of an Element of your own |
| [`$void`](../keywords/spec-keywords/) | Spec | Says the Element has no content and no closing tag |
| [`$categories`](../keywords/spec-keywords/) | Spec | Where the Element may be placed |
| [`$attributes`](../keywords/spec-keywords/) | Spec | The attributes the Element takes |

Which keywords a file may hold at its top depends on what kind of file it is; each kind has its own page, starting with [the Index](../files/index-file/).

## The three forms of an Element

An Element is written as its name and a value, and the shape of the value says what the Element holds:

| The value is | The Element holds | Example |
|---|---|---|
| a single value | only text | `h1: Hello` |
| a list | only content: text, Elements, `$slot`, `$comment`, `$if`, `$each` | `ul:` followed by `- li: One` |
| a map | attributes, and `$content` for what is inside | `a:` with `href: /pricing` and `$content:` |
| nothing | nothing | `br:` |

As soon as an Element has an attribute it needs the map form, and its content moves under `$content`. Under `$content` you may again write a list or, for text only, a single value.

Elements are written only in Components. An Index, a Page and a Feature hold **uses** of Components and Features instead. A use looks like an Element in map form: its name, and beneath it the Inputs it is given, one per line. A use that takes no Inputs is the name alone: `- siteFooter:`.

## When quotes are needed

YAML decides what a value is before yamldom sees it. Four cases need quotes:

**A colon followed by a space inside text.** YAML reads `title: Sale: 20% off` as a key `title` whose value starts another key `Sale`, and gives up. Write `title: "Sale: 20% off"`.

**`${…}` inside `{ … }` or `[ … ]`.** On a line of its own, `title: ${title}` needs no quotes. Inside the short one-line forms, braces and brackets are YAML's own punctuation, so the value must be quoted: `{ title: "${title}" }`.

**Numbers and switches meant as text.** `5` is a number and `true` is a switch, not text. Where text is required, write `"5"` and `"true"`. The same holds for a date such as `2024-01-31`, which YAML turns into a timestamp: quote it. [Types](../types/) lists what YAML reads as what.

**Text that starts with a character YAML keeps for itself**, such as `@`, `%`, `&`, `*`, `!`, `|`, `>`, `#`, a backtick, or `- ` and `? `; and text with a space before a `#`, which starts a comment. Quote the value: `label: "@home"`, `colorBrand: "#0a5"`.

Text that begins or ends with a space must be quoted too, or YAML drops the space: `- " by "`.

Both `"double"` and `'single'` quotes work. In double quotes a backslash starts an escape (`"\n"` is a line break); in single quotes nothing is special.

## Long text

Text over several lines is written as a YAML block: `|` keeps the line breaks, `>` joins the lines with spaces. This is how the text of an inline `script` or a `pre` Element is written.

```yaml
- pre: |
    first line
    second line
```

## Comments

A `#` at the start of a line, or after a space, begins a comment that runs to the end of the line. Comments are for whoever reads the source and never reach the HTML. To put a comment into the page itself, use [`$comment`](../keywords/comment/) in a Component.

<!-- pane -->

## A Component with all three forms

@file ref-syntax components/note.comp.yaml

The Index that uses it. Its title is quoted because of the colon, and the comments stay behind:

@file ref-syntax index.yaml

@output ref-syntax

## A colon in text

@file ref-syntax-broken index.yaml

@problems ref-syntax-broken

## `${…}` between braces

@file ref-syntax-flow-broken index.yaml

YAML reports the place where it lost its way, which is one line further down; the Help says what to look for.

@problems ref-syntax-flow-broken
