---
title: Commands
summary: Everything the yamldom program can do, command by command, with its options, what it prints and how it ends.
order: 80
group: Command
---

@usage

yamldom is one program with no further parts to install. Every command takes the folder of a Project as `dir`; without it, the current folder is the Project.

## init

```sh
yamldom init my-site
```

Writes a new Project into the folder, creating it if needed:

- the standard folders: `components/`, `features/`, `pages/`, `data/`, `specs/`, `styles/`, `scripts/`, `assets/`;
- `index.yaml`, with one Component in use, a `$state` entry and a head;
- `components/hello.comp.yaml` and its stylesheet `styles/hello.css`;
- `yamldom.config.yaml`, with every setting spelled out;
- a `.gitignore` that leaves out `dist/`.

`init` never overwrites. A folder that already has an `index.yaml` is refused, and any other file that already exists is left as it is.

## init from a Boilerplate

```sh
yamldom init https://example.com/starter.git@v1.0.0 my-site
```

When the first name is an address, that git repository is copied whole as the starting point. Such a repository is a **Boilerplate**: an ordinary Project with its `index.yaml` at the top. After the copy it is yours; nothing links back to where it came from. `@version` is a tag or branch and may be left out.

## build

```sh
yamldom build
yamldom build --release
```

Turns the Project into HTML in `dist/`: one page for the Index, one for each Page, the merged `styles.css`, the scripts in use and a copy of `assets/`. [Generated HTML](../../output/generated-html/) describes the result.

| Option | Effect |
|---|---|
| `--release` | Leaves out the Round-trip metadata: `data-yd-in`, `data-yd-gen` and the marker comments. Use it for the site you publish |

- Every file written is listed, followed by `built N files`.
- All Problems are reported, not only the first. With an error, nothing is written: `dist/` is replaced only when the whole build succeeds, so the last good site stays in place.
- Warnings are printed and do not stop the build.
- A remote Package without a Pin is pinned: the build adds the hash to that import line. This is the only time yamldom changes a source file. See [Package](../../files/package/).
- Commands under `preprocess` in the config file are run.

## check

```sh
yamldom check
```

Finds every Problem a build would find, and writes nothing: not `dist/`, and not a Pin. It prints `ok` when there is nothing to report. It is the command for a commit hook or a CI job.

- `check` does a whole build into a temporary folder, so `preprocess` commands run here too.
- A remote import without a Pin is an error under `check`, because adding it would change a file. Build once, and commit the line.

## watch

```sh
yamldom watch
yamldom watch --port 3000 --direct
```

Builds the Project, serves it at `http://localhost:8000`, rebuilds on every change and reloads the pages open in a browser. It runs until you stop it with Ctrl+C.

| Option | Effect |
|---|---|
| `--port N` | Serve on port `N` instead of 8000. `--port 0` takes any free port. Also written `--port=N` |
| `--direct` | Serve without writing a `dist/` folder into the Project |
| several `dir`, or `dir/...` | Watch several Projects at once, each on its own port |

[Watch](../watch/) has the details.

## import

```sh
yamldom import page.html my-site
```

Turns an HTML file into a yamldom Project in the folder named, or in the current folder. A page built by yamldom without `--release` comes back as its Index; any other page becomes one Component per Element of its body. It never overwrites a file. See [Importing HTML](../../output/importing-html/).

## lsp

```sh
yamldom lsp
```

Starts the language server, which an editor talks to over standard input and output. You do not run it yourself; the editor's extension does. See [Language server](../language-server/).

## version

```sh
yamldom version
```

Prints the version of the program. The Standard library is part of the program and has the same version.

## How a command ends

| Exit status | Meaning |
|---|---|
| `0` | Done. There may have been warnings |
| `1` | At least one error was reported |
| `2` | The command line itself was wrong: an unknown command or option. The usage text is printed |

Problems go to the error stream; the list of written files and the closing line go to standard output.

In a terminal the output is coloured and the closing line carries a mark. When the output goes to a file or another program, or when `NO_COLOR` is set, colours and marks are left out and the layout alone carries the meaning. [Reading a Problem](../../../problems/reading-a-problem/) explains the parts of a Problem.

## Environment variables

| Variable | Effect |
|---|---|
| `YAML_DOM_PROJ_DEPTH` | Overrides `depth` from the config file: how deep folders may nest |
| `YAMLDOM_CACHE` | The folder where downloaded Packages are kept, in place of the user cache folder |
| `NO_COLOR` | Set to anything, it switches off colours and marks |
