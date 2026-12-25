---
title: Install
summary: yamldom is one program with no dependencies. Put it on your PATH and you are done.
order: 1
---

## Download a release

Each [release](https://github.com/rufreakde/yaml-dom/releases) has a ready-made program for Windows, macOS and Linux, on both Intel/AMD and ARM processors.

1. Download the archive for your system, for example `yamldom_0.1.0_windows_amd64.zip`.
2. Unpack it.
3. Move `yamldom` (on Windows `yamldom.exe`) into a folder that is on your PATH.

## Or build it with Go

If you have [Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/rufreakde/yaml-dom/cmd/yamldom@latest
```

Go puts the program into its `bin` folder, usually `~/go/bin`. That folder has to be on your PATH.

## Check that it works

```sh
yamldom version
```

It prints the version, such as `yamldom v0.1.0`. If your shell answers that it does not know `yamldom`, the folder the program is in is not on your PATH yet.

## What else you may want

yamldom needs nothing else to turn plain YAML, CSS and JavaScript into a site. Two things are optional:

| If you want | Install | Why |
|---|---|---|
| Sass stylesheets (`.scss`) | [`sass`](https://sass-lang.com/install/) | yamldom hands `.scss` files to it |
| TypeScript scripts (`.ts`) | [`esbuild`](https://esbuild.github.io/getting-started/) | yamldom hands `.ts` files to it |

Without them, a `.scss` or `.ts` file is left out of the site and the build tells you so. Which program handles which file ending is written in the Project's own `yamldom.config.yaml`; nothing is built in.

## Next

Make your [first project](../first-project/), or set up [your editor](../editor/).
