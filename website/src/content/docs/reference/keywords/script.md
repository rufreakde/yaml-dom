---
title: "$script"
summary: Names the script file that belongs to a Component or Feature. It is loaded on every page that uses it, once.
order: 47
group: Keywords
pane: Example
tags: [keyword]
---

## Where it may be written

At the top of a Component and of a Feature. It is optional. A Feature is the natural owner of behaviour that spans several Components.

## The form

| Key | Value |
|---|---|
| `$script` | The path of one script file, usually in `scripts/` |

## Rules

- The path is read from the folder that holds `index.yaml`.
- The value is always a path. Script text cannot be written into the Component file.
- The script is loaded as a module: yamldom adds `<script type="module" src="scripts/counter.js">` to the `<head>` of each page that uses the Component. A module runs after the page has been read, so the script finds its Elements in place.
- **Loaded once per page**, however often the Component is used, and also when several Components name the same file. The script therefore looks for all its Elements itself, most simply by `[data-yd="name"]`, which every Component root carries.
- Pages that do not use the Component do not load the script.
- yamldom never reads inside a script. It copies it to `dist/` under the same path.
- **Neighbours are copied too.** A script may `import "./helper.js"`. Since yamldom does not read the script to find out, every file in the same top folder that needs no preprocessing is copied along.
- yamldom adds no JavaScript of its own, and passes no values to a script. A script reads what it needs from the page: attributes, `data…` attributes, text.

## Other languages

A file ending yamldom should not copy as it is gets a command in `yamldom.config.yaml`, under `preprocess`:

```yaml
preprocess:
  .ts: esbuild ${in} --outfile=${out}
```

`$script` then names the source, `scripts/counter.ts`. The build runs the command and points the page at the result, `scripts/counter.js`. The command is any program installed on the machine; yamldom ships none. A file whose ending has no command is copied and linked as it is.

## See also

- [`$style`](../style/) for the Component's stylesheet, which works the same way
- [`$root`](../root/) for `data-yd` and the id a script can find its Elements by
- [`$id`](../id/) for an id a script can rely on
- [Components](../../files/component/) and [Features](../../files/feature/)

<!-- pane -->

## You write

@file kw-script components/counter.comp.yaml

@file kw-script scripts/counter.js

@file kw-script scripts/words.js

The Component is used twice:

@file kw-script index.yaml

## You get

The script is linked once in `<head>`, and both files are copied:

@output kw-script scripts/counter.js

@output kw-script scripts/words.js

@output kw-script

## When it goes wrong

A path to a script that is not there:

@file kw-script-broken components/counter.comp.yaml

@problems kw-script-broken
