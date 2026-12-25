---
title: First project
summary: Five minutes from an empty folder to a page in your browser that reloads as you type.
order: 2
---

## Create it

```sh
yamldom init my-site
```

```text
wrote .gitignore
wrote components/hello.comp.yaml
wrote index.yaml
wrote styles/hello.css
wrote yamldom.config.yaml
```

A yamldom **Project** is a folder with an `index.yaml`. `init` also makes the folders a Project can have, each for one kind of file:

| Folder | Holds |
|---|---|
| `components/` | Components: the only place HTML Elements are written |
| `features/` | Features: arrangements of Components |
| `pages/` | Pages: every page besides the main one |
| `data/` | Data files and database queries |
| `styles/`, `scripts/`, `assets/` | Stylesheets, scripts, images and fonts |
| `specs/` | Definitions of your own Elements |

## Look at the two files that matter

The main page, `index.yaml`, says what it uses and what it shows:

```yaml
$import:
  hello: components/hello.comp.yaml

$state:
  siteName: My site

$head:
  title: ${state.siteName}
  lang: en
  charset: utf-8
  meta:
    viewport: width=device-width, initial-scale=1
  tokens:
    colorText: "#1a1a1a"
    space: 1.5rem

$body:
  - hello:
      title: Hello from yamldom
```

Everything that starts with `$` is a word of yamldom; everything else is a name of yours. Here `hello` is the name this file gives to a Component, and `title` is a value it passes to it.

The Component, `components/hello.comp.yaml`, is where the HTML is:

```yaml
$style: styles/hello.css
$inputs:
  title: string
$root:
  main:
    class: hello
    $content:
      - h1: ${title}
      - p: Edit index.yaml and components/hello.comp.yaml, then run yamldom build.
```

- `$inputs` says what a user of the Component must pass: a `title`, which is text.
- `$root` is the one Element everything sits inside, here a `<main>`.
- `${title}` puts the passed value into the page.
- `$style` names the Component's stylesheet. Its rules reach this Component and nothing else.

A page such as `index.yaml` can only use Components. It cannot contain a `div` or an `h1` itself. That one rule is what keeps a yamldom Project readable as it grows.

## See it

```sh
yamldom watch my-site
```

```text
watching /home/you/my-site
serving  http://localhost:8000
[10:42:07] built 3 files in 12ms
```

Open [http://localhost:8000](http://localhost:8000). Leave the command running.

## Change it

In `index.yaml`, change the title and save:

```yaml
$body:
  - hello:
      title: Hello from my first site
```

The page in the browser reloads on its own.

## Break it on purpose

Now misspell `title` as `titel` and save:

```text
error: `hello` has no Input named `titel`
  --> index.yaml:19:7
   |
19 |       titel: Hello from my first site
   |       ^^^^^ unknown Input
   |
help: `hello` takes `title`. Did you mean `title`?
   |
19 |       title: Hello from my first site
```

Every message has the same three parts: what is wrong, the exact place, and how to fix it. The browser keeps showing the last page that built, so a typo never leaves you with a blank screen. Correct the word, save, and the page is back.

## Build it for real

`watch` is for working. To get the files you put on a web server:

```sh
yamldom build --release my-site
```

The site is now in `my-site/dist/`: plain HTML and CSS, with nothing of yamldom left in it to run.

## Next

Set up [your editor](../editor/) so that mistakes show up as you type, before you save.
