---
title: Add behaviour with a script
summary: Attach a JavaScript file to a Component, so that pages using the Component load it.
order: 8
pane: Example
---

## Steps

1. Write the script in `scripts/`, as plain JavaScript.
2. Name it in the Component with `$script`, as a path from the folder that holds `index.yaml`:

   ```yaml
   $script: scripts/counter.js
   ```

3. In the script, find the Component's Elements in the page and attach what they should do.

yamldom itself adds no JavaScript to a page. A page that uses no Component with a script has none.

## How the script is loaded

Every page that uses the Component gets one line in its `<head>`. For the example:

```html
<script type="module" src="scripts/counter.js"></script>
```

- It is a module, so it runs after the page has been read, and `import` works in it.
- It is loaded once per page, however often the Component is used there. The script is not started per use: it has to find all uses itself.
- A page that does not use the Component does not load it.

## Finding the Component in the page

Every use of a Component carries its name on its root Element, as `data-yd="counter"`, in release builds too. `document.querySelectorAll('[data-yd="counter"]')` finds them all, and from each root the script reaches inside with `querySelector`.

To hand a value from the page to the script, write it into a `data-` attribute in the Component: the key `dataStep: ${step}` becomes `data-step="…"`, which the script reads as `root.dataset.step`.

## Several files

A script may import its neighbours: `import { plural } from "./words.js"`. yamldom does not read scripts, so it cannot tell which files one needs. Instead it copies the plain files from the `scripts/` folder to `dist/scripts/` along with any script in use, as it did with `words.js` here.

## A script for several Components

A Feature can name a script with `$script` too. That is the place for behaviour that spans several Components, such as a button in one that opens a panel in another. A script that several Components or Features name is still loaded once.

## TypeScript

`$script` can name a file in another language, such as `scripts/counter.ts`. yamldom then runs a command of yours on it and loads the JavaScript that comes out. The command is set in `yamldom.config.yaml`:

```yaml
preprocess:
  .ts: esbuild ${in} --outfile=${out}
```

The program, here `esbuild`, must be installed on the machine that builds. If it is missing, the build goes on with a warning and the script is left out. If the `preprocess` line itself is missing, the `.ts` file is copied and loaded unchanged, which a browser cannot run. The example on the right uses plain JavaScript and needs neither.

## Scripts from elsewhere

A script that is not yours, such as an analytics snippet, is listed under `script` in `$head`: an entry with `src` for a file, or a block of text for an inline script.

## Related

- [`$script`](../../reference/keywords/script/) in the reference
- [Component files](../../reference/files/component/)

<!-- pane -->

## The Project

@file guide-script components/counter.comp.yaml
@file guide-script scripts/counter.js
@file guide-script scripts/words.js
@file guide-script index.yaml

## What is built

The page. Both counters are served by the one script.

@output guide-script

The script is copied as it is, with the file it imports:

@output guide-script scripts/counter.js

## When the file is not there

`$script` names `scripts/count.js`:

@problems guide-script-broken
