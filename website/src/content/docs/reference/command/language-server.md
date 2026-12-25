---
title: Language server
summary: yamldom lsp lets an editor show Problems as you type, complete names, show values on hover and jump to definitions. It is the compiler itself answering, so the editor and the build never disagree.
order: 82
group: Command
---

## What it is

`yamldom lsp` speaks the Language Server Protocol over standard input and output. An editor starts it in the background and asks it about the files you have open. There is no second implementation of the language for editors: the answers come from the same code that builds the site.

You do not run the command yourself. The VS Code extension starts it; any other editor with a Language Server Protocol client can be set up to.

## What it provides

| Feature | What it does |
|---|---|
| **Problems** | The same Problems a build reports, shown on the line as you type, about a third of a second after the last keystroke. The text in the editor counts, saved or not |
| **Completion** | Reserved keywords that fit the kind of file; the Components and Features the file imports; the Inputs and Slots of a use; Elements and their attributes in a Component; the allowed values of an enum; file paths in an import; and, inside `${…}`, the names that can be read there, each with a sample of its value |
| **Hover** | On a use: the Inputs and Slots of its Component. On an Input or attribute: its type. On a `${…}`: the real value. Inside a loop that is the first item's value and the number of items; for text with several parts, the whole text as it will read; for an Input inside its own Component, the values its uses pass |
| **Go to definition** | From a use to its file; from an Input to its declaration; from a Slot being filled to where it is left open; from a name in `${…}` to its import, Input or loop; from a path to the file |
| **Quick fix** | When the Help of a Problem has one mechanical correction, it is offered as a one-click change |

## Which files it looks at

- **A file belongs to the nearest Project above it**: the closest folder upwards that holds an `index.yaml`. A YAML file that is in no Project is left alone.
- **Only yamldom Projects.** A folder counts as one when its `index.yaml` has a line starting with `$body`, `$head`, `$import` or `$state`, or when a `yamldom.config.yaml` lies beside it. The `index.yaml` of some other tool is left alone, so the server can be on for all YAML files without getting in the way.

## What it never does

Serving an editor has no side effects.

- It never downloads a remote Package. One that is not on the computer yet is shown as a Problem that says to build once.
- It never runs a `preprocess` command.
- It never writes a Pin.
- It never writes output: no `dist/`.

## A file being typed

A file in the middle of an edit is rarely valid YAML. Completion, hover and go to definition therefore read the text around the cursor instead of relying on a parsed file, and keep working while the file is broken.

## Credentials

A value whose name looks like a credential (`password`, `token`, `apiKey` and the like) is shown as `******` in completion and hover, exactly as it is in Problems.

## The VS Code extension

The extension is a thin wrapper around `yamldom lsp`. It contains no compiler; it starts the `yamldom` it finds.

- It uses the `yamldom` on your PATH. The setting `yamldom.path` names another one.
- Files stay plain YAML. The extension adds no language of its own, so other YAML tooling keeps working beside it.
- The command **yamldom: Restart the language server** starts it afresh, for instance after installing a newer yamldom.
- Each release of yamldom carries the extension as `yamldom-vscode-<version>.vsix`.

Because the extension only starts the program, updating yamldom updates what the editor knows. [Set up your editor](../../../start/editor/) walks through the installation.

## Other editors

Any editor with a Language Server Protocol client can use the server:

- start `yamldom lsp` for YAML files;
- treat the folder that holds `index.yaml` as the workspace root.
