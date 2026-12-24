# yamldom for VS Code

Editor support for [yamldom](https://github.com/rufreakde/yaml-dom), a YAML format that compiles to HTML5.

- **Problems as you type**, with the same messages as a build: what is wrong, where, and how to fix it. Where the fix is mechanical it is one click away.
- **Completion** of keywords, Components, Inputs, Slots, Elements and attributes, and of data names inside `${…}`, each with a sample of its value.
- **Hover** that shows what a `${…}` will actually say.
- **Go to definition** from a use to its Component, from an Input to its declaration.

## Requirements

The extension is a thin wrapper around the `yamldom` program and does not contain it. Install yamldom first, so that `yamldom` is on your PATH:

```
go install github.com/rufreakde/yaml-dom/cmd/yamldom@latest
```

or take a binary from the [releases](https://github.com/rufreakde/yaml-dom/releases).

## Install

Download `yamldom-vscode-<version>.vsix` from the [releases](https://github.com/rufreakde/yaml-dom/releases), then:

```
code --install-extension yamldom-vscode-<version>.vsix
```

## How it decides what is a yamldom file

Files stay plain YAML: there is no new language to pick. A file gets help when it lies in a yamldom Project, which is the nearest folder above it that holds an `index.yaml` with a `$body`, `$head`, `$import` or `$state`, or a `yamldom.config.yaml`. Every other YAML file is left alone.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `yamldom.path` | `yamldom` | The program to start. Set it if yamldom is not on your PATH. |

## Commands

- **yamldom: Restart the language server**

## What it never does

While serving the editor, yamldom does not go online, run a preprocess command, write a Pin or build into `dist/`.
