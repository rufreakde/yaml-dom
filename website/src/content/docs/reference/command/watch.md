---
title: Watch
summary: yamldom watch is the command to work with - it builds the Project, serves it on your computer, and rebuilds and reloads the browser whenever a file changes.
order: 81
group: Command
---

## What it does

```sh
yamldom watch
```

1. Builds the Project into `dist/`.
2. Serves `dist/` at `http://localhost:8000`.
3. Follows the Project's files. When one changes, it builds again.
4. After a build that succeeded, every page of the site that is open in a browser reloads.

It prints the folder it watches and the address it serves, then one line per changed file and one per build, with the time. It runs until you press Ctrl+C.

## The server

- It listens on this computer only. Other machines on the network cannot reach it.
- The port is 8000. `--port N` chooses another, and `--port 0` takes any free one; the address printed at the start says which. If the port is taken, usually by an earlier `yamldom watch`, the command stops and says so.
- An address that names a folder is answered with its `index.html`, as a web server would, so `/about/` works as it will when published.
- Nothing is cached by the browser, so a reload always shows the new build.

## Live reload

The reload is done by one line of script that the server adds to each HTML page as it sends it. That line is never written to `dist/`: the files on disk are exactly what `yamldom build` writes, and can be published as they are, although for publishing you would normally run `yamldom build --release`.

## What is followed

- Every file of the Project, whatever its kind: YAML, stylesheets, scripts, data, the config file, assets.
- Not `dist/`, not `node_modules/`, and not folders whose name starts with a dot.
- The folders of local Packages the Project imports, even when they lie outside the Project.

Any change starts a build, including a change to a file that only another file pulls in: a stylesheet partial, a script helper. A file being saved in several steps is waited for until it stops changing.

## A build under watch is a normal build

It does what `yamldom build` does, without `--release`. In particular the `preprocess` commands for SCSS, TypeScript and the like run. To keep saves fast, their output is kept between builds, and a command runs again only when a file in its source's top folder (`styles/`, `scripts/`) has changed.

A missing Pin is added, as in any build.

## When a build fails

The Problems are printed, each with its file and line, and nothing else happens: **the last good build keeps being served**, and the browser does not reload. `dist/` is replaced only when a whole build succeeds, so a half-written page never appears. Fix the file, save, and the next build takes over.

Warnings do not stop a build. They are printed once, and again only when they change, not on every save.

## `--direct`

```sh
yamldom watch --direct
```

Serves the build from a temporary folder and writes no `dist/` into the Project. Everything else is the same, including the `preprocess` commands. Use it when the Project folder should stay free of build output, for example while it is open in another tool that would pick `dist/` up.

## Several Projects

One command can watch more than one Project. There are three ways to name them:

| Written | Watches |
|---|---|
| `yamldom watch shop blog` | Each folder named |
| `yamldom watch examples` | When `examples` is not itself a Project: every Project directly inside it |
| `yamldom watch examples/...` | Every Project at any depth below `examples` |

- Each Project gets **its own server on its own port**, counting up from `--port` in the order listed: 8000, 8001, 8002. A Project's links assume it is served from the root of a site, so several cannot share one address.
- Folders found by the second and third form are taken in alphabetical order.
- A Project matched twice is watched once.
- Every line of output starts with the Project's folder name in brackets, so the lines of different Projects can be told apart.
- The search does not look inside a Project for further Projects, nor into `dist/`, `node_modules/` or hidden folders.
- If one of the Projects cannot start, for instance because its port is taken, all of them stop.

A folder that is no Project and contains none is an error that suggests the `dir/...` form.
