---
title: Work with an AI assistant
summary: yamldom is built so that an AI assistant can ask the Project what it holds, create correct files, and fix its own mistakes from the compiler's answers.
order: 11
pane: What the assistant sees
---

## Why it works well

An assistant fails on an unfamiliar format in two ways: it guesses the syntax, and it cannot tell that it guessed wrong. yamldom closes both:

- **The layout is fixed.** Every Project has the same folders and the same few kinds of file, so there is nothing to discover.
- **The program answers questions.** An assistant asks what a Component takes instead of reading the file and inferring it.
- **Every mistake comes back with its fix**, as data: the file, the line, the column, and the text to put there.

## Give the assistant the skill

A new Project already has it. `yamldom init` writes two files:

- `.claude/skills/yamldom/SKILL.md`, a short skill that Claude Code loads on its own when you work in the Project;
- `AGENTS.md`, which most assistants read. It names the commands and points at the skill.

For a Project that existed before:

```sh
yamldom skill --install
```

The skill is deliberately short. It teaches the layers, the loop below, and a handful of things that cannot be looked up; everything else the assistant gets by asking the program. Nothing runs on its own: there are no hooks, and the assistant runs `yamldom check` itself.

## Have `yq` installed

The files are plain YAML, so [`yq`](https://github.com/mikefarah/yq) works on them, and an assistant with a terminal makes good use of it: it reads or changes one value without rewriting the rest of a file.

```sh
yq '.["$inputs"]' components/card.comp.yaml
yq -i '.["$state"].siteName = "Fjord Goods"' index.yaml
```

A key that starts with `$` is written in brackets and quotes, because `$` means a variable to `yq`.

## The loop

1. **Ask.** `yamldom describe` for the Project at a glance, `yamldom describe <name>` for one Component, Feature or Data file, `yamldom describe element <name>` for an Element.
2. **Create.** `yamldom create component card title:string price:number` writes a valid file in the right folder and prints the lines that use it.
3. **Edit** the YAML.
4. **Check.** `yamldom check --json` until it says `"ok": true`.
5. **Look.** `yamldom snapshot` writes a picture of every page and Component; `--compare` names the ones that changed. An assistant that can read pictures sees its own work without a browser. See [See what a change did](../previews-and-snapshots/).

Before changing a Component, `yamldom describe <name> --impact` shows which pages the change reaches.

## `--json`

`build`, `check`, `describe` and `create` print data in place of text when given `--json`. For `check` and `build` it is one object: whether it worked, the counts, and every Problem.

A Problem with a `replace` can be fixed without thinking: put that text in place of the `length` characters at `line` and `column`. A Problem without one has an `example` to follow.

## The documentation as text

The whole documentation is published as plain text for assistants that can fetch a page:

- [`llms.txt`](../../llms.txt) lists every page with a one-line summary.
- [`llms-full.txt`](../../llms-full.txt) is the documentation in one file.

## What it does not do

There is no command that edits a file for you. An assistant edits YAML with its own tools, which it is good at, and the program stays the judge of whether the result is right.

<!-- pane -->

## It asks what the Project holds

```sh
yamldom describe
```

```text
project front
pages
  /  index.yaml
components
  card  title:string price:number
data
  products  2 items: id, name, price
```

## It asks about one Component

```sh
yamldom describe card
```

```text
component card  components/card.comp.yaml
inputs
  title  string  required
  price  number  required
used in
  index.yaml:10
```

## It creates a file

```sh
yamldom create component priceTag amount:number label:string --style
```

```text
wrote components/priceTag.comp.yaml
wrote styles/priceTag.css

to use it:

$import:
  priceTag: components/priceTag.comp.yaml
$body:
  - priceTag:
      amount: 12
      label: some text
```

## It makes a mistake

@file front-broken index.yaml

## And is told exactly how to fix it

```sh
yamldom check --json
```

```json
{
  "ok": false,
  "errors": 1,
  "warnings": 0,
  "problems": [
    {
      "kind": "unknown-name",
      "severity": "error",
      "message": "there is no value named `prodcut` here",
      "file": "index.yaml",
      "line": 11,
      "column": 20,
      "length": 7,
      "label": "unknown name",
      "help": "these values can be read here. Did you mean `product`?",
      "replace": "product",
      "values": [
        { "name": "product", "value": "map with id, name, price" },
        { "name": "products", "value": "list of 2 items" }
      ]
    }
  ]
}
```
