---
title: Why yamldom
summary: What yamldom is for, the few rules everything else follows from, and what it deliberately leaves out.
order: 1
---

## What it is for

yamldom is a way to write a website as plain YAML files and turn them into plain HTML. It aims at three things:

- **Readable.** A page says what it shows, in words, top to bottom. There is no markup to scan and no template language to learn beside it.
- **The same everywhere.** Every Project has the same folders and the same few kinds of file, so anyone who has seen one Project can find their way in another.
- **Nothing hidden.** What a build does is written in the Project: which files exist, what each one uses, which program handles which file ending. There are no global styles, no implicit imports and no magic names.

## The rules everything follows from

**Elements are written only in Components.** A page cannot contain a `div`. It can only use Components, and a Component is the one place where HTML is spelled out. This keeps pages short and makes every piece of HTML belong to something with a name. See [why a Component may not use a Component](../decisions/0001-components-may-not-use-components/).

**Four layers, each built from the one below.** A Spec defines an Element. A Component is made of Elements. A Feature arranges Components. The Index and the Pages use Components and Features. A layer never reaches past the one below it.

**Everything happens when you build.** yamldom writes HTML and CSS and is then gone. It adds no script of its own to a page and nothing runs in the browser on its behalf. See [build time only](../decisions/0002-build-time-only/).

**A stylesheet belongs to one Component.** Its rules reach that Component and nothing else, so styles cannot leak and cannot be broken from elsewhere. What the whole site shares goes into Design tokens. See [no global styles](../decisions/0004-no-global-styles/).

**Reserved words start with `$`.** Every word of yamldom itself, and only those, begins with a dollar sign. Everything else in a file is a name you chose. See [the dollar prefix](../decisions/0003-dollar-prefix-for-reserved-keywords/).

**It stays YAML.** A yamldom file is an ordinary YAML file. There is no dialect and no parser of its own, so every YAML tool keeps working on it.

## What it leaves out, on purpose

- **A programming language.** `$if` tests whether a value is present or whether two values are equal, and `${list.length}` counts a list. There is no arithmetic, no `and` or `or`, no functions. Sorting, slicing and formatting belong in the data, where a database does them well. See [equality and length only](../decisions/0006-equality-and-length-only/).
- **Raw HTML.** Every value put into a page is escaped. There is no way to inject markup.
- **Global and third-party stylesheets.**
- **State in the browser.** `$state` is a set of values known when the site is built, not something that changes while a page is open. Behaviour in the browser is a script that a Component brings along.

## Both directions

yamldom also reads HTML. `yamldom import` turns an HTML page back into a Project, and for pages yamldom built itself it recovers the original uses and their Inputs. How far that goes is described under [the round trip](../round-trip/).

## How decisions are recorded

Choices that were hard to make and would be costly to reverse are written down, each with the alternatives that were turned down. They are the pages under Decisions in this part, and the words yamldom uses are in the [Glossary](../glossary/).
