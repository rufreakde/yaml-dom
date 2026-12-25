---
title: Reading a Problem
summary: Whatever yamldom reports is a Problem. Every one says what is wrong, points at the exact place, and shows how to fix it.
order: 1
pane: An example
---

## Errors and warnings

A **Problem** is either an **error**, which stops the build, or a **warning**, which does not. When a build fails, nothing is written: the last site that built stays in `dist/` as it was.

One run reports every Problem it can find, not only the first. Fix them in any order.

## The parts of a Problem

1. **What is wrong**, in one line of plain words.
2. **Where**: the file, the line and the column, then the line itself with a marker under the exact characters. Inside a value the marker points at the part concerned, such as one name within `"${product.nmae} from ${brand}"`.
3. **A Help that shows the fix.** Where the fix is mechanical, it is your own line, corrected. Otherwise it is a short example of the right form.

A Problem that does not show a fix is a bug in yamldom; please report it.

## What yamldom does to keep them useful

- **One Problem per cause.** A file that cannot be loaded is reported once, at the file. Everything that uses it stays quiet instead of failing in turn.
- **Unknown names come with what exists.** The closest valid name is suggested, and up to eight names are listed; the nearest ones when there are more.
- **Names from your data come with a sample value**, so you can recognise the right one by what it holds. Long values are cut at 40 characters.
- **A value no item has is a warning, not an error.** A field that some items of a list lack is simply missing; that is how an optional `badge` works. A field that no item has, anywhere the line is used, is nearly always a typo and is reported as always empty. Asking with `$if` whether a value is present is never reported.

## Credentials are masked

A value is shown as `******` wherever yamldom displays data, in Problems and in your editor, when one word of its name is on this list:

`password` `passwd` `pwd` `pass` `secret` `token` `credential` `auth` `session` `cookie` `pin` `iban` `ssn` `key` `private` `login` `jwt`

A name is split into words at capital letters, `_` and `-`, and a plural `s` is ignored: `apiKey`, `auth_token` and `sessions` match; `keyword`, `author` and `shipping` do not. The list is fixed.

Using such a value in a page is itself a warning, because everything in a built page is public.

## In a terminal, in a pipe, in your editor

- In a terminal the output is coloured, and a name and its sample value share a colour. Status lines carry one sign: ✅ built, ❌ failed, 👀 watching.
- When the output is piped into a file or another program, or the `NO_COLOR` variable is set, colours and signs are left out. The layout alone carries the meaning.
- In an [editor](../../start/editor/) the same Problems appear on the line as you type, with the fix one click away.

## Failures that are not about your files

A preprocess command that fails, a download that does not work, a port that is taken: these follow the same rule, without a source line. What the other program printed is shown untouched above the Problem.

## Find a message

Every message yamldom can print is listed in the pages of this part, grouped by what it is about, each with a small file that causes it. Search for a few words of a message to land on its entry.

<!-- pane -->

## A mistyped name

@file front-broken index.yaml

@problems front-broken

## What each part is

| Part | In this Problem |
|---|---|
| What is wrong | `there is no value named prodcut here` |
| Where | `index.yaml`, line 11, column 20, with `prodcut` marked |
| Help | the names that can be read there, each with a sample of what it holds |
| The fix | line 11 again, with `product` in place of `prodcut` |

## The same Project, corrected

@file front index.yaml

@output front
