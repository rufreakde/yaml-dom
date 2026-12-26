# yamldom

A YAML authoring format that compiles to HTML5, with a Go compiler. The documentation site in `website/` is the description of the format (`SPEC.md` only points there), `GLOSSARY.md` the vocabulary, `docs/adr/` the reasoning. A change to the format is made in the Reference pages under `website/src/content/docs/reference/` in the same change.

## After changing the compiler

The user runs a globally installed `yamldom` (in the Go bin folder, on PATH). It is a snapshot of the source, so after any change under `cmd/` or `internal/`, reinstall it from the repository root once the tests pass:

```
go install ./cmd/yamldom
```

Otherwise the user's `yamldom` keeps running the old code.

## Error messages

Every error and warning the compiler reports must be written for the person fixing it, in the manner of Rust's compiler: say what is wrong in plain words, point at the exact place, and always show an example of how to fix it. A message without a fix example is not finished.

## The VS Code extension

`editors/vscode` is a thin wrapper that starts `yamldom lsp`; it holds no logic of its own, so editor features are changed in `internal/lsp` and `internal/compiler/editor.go`. To package it: `npm ci`, copy the root `LICENSE` beside it, then `npx vsce package`. `test/run.js` checks it inside a real VS Code and says how to run it.

## The documentation site

`website/` is the documentation, published to https://rufreakde.github.io/yaml-dom/ by `.github/workflows/docs.yml`. It is an Astro site that looks like an editor (VS Code's dark colours); `docs/adr/0007` says why it is not built with yamldom.

- Pages are Markdown under `website/src/content/docs/<part>/`. The front matter gives `title`, `summary`, `order`; the layout prints title and summary, so a page does not repeat them. A line `<!-- pane -->` splits a page into an explanation on the left and a result on the right.
- Sidebar entries are page titles, never file names.
- Examples shown on the site are real Projects under `website/examples/`, built by `website/scripts/examples.mjs` with the installed `yamldom` (or `YAMLDOM`). A folder ending in `-broken` must fail; any other must build. A page pulls them in with `@file`, `@output` and `@problems` lines; never type output by hand. `website/README.md` has the authoring rules.
- The Element, Problem, decision and glossary pages are written by `tools/docsgen` from the Standard library, the Problem catalogue, `docs/adr/` and `GLOSSARY.md`. They are not committed; change their source, not the pages.
- To check it: `npm run build` in `website/`, then the `docs` preview, which serves it at http://localhost:8791/yaml-dom/.

## For AI assistants

`yamldom describe` (with `--impact`), `yamldom create`, `--json`, `yamldom preview` and `yamldom snapshot` exist so an assistant can work in a Project without reading every file and can see its result without a browser; `internal/skill/SKILL.md` teaches them and is written into new Projects by `init`. Keep the skill short (a test caps it at 520 words and builds its two examples): put a fact there only if it cannot be had from `yamldom describe`. `init` also writes an `AGENTS.md` (`internal/skill/skill.go`). The user does not want hooks: nothing may be installed that runs on its own. The site publishes itself as `llms.txt` and `llms-full.txt` through `website/scripts/llms.mjs`.

## Checks

```
gofmt -l internal cmd
go vet ./...
go test ./...
```

## Ports

`yamldom watch` defaults to port 8000. The preview in `.claude/launch.json` runs `yamldom watch --port 8765 ./examples/...`, which serves the examples in alphabetical order: deals on 8765, manga on 8766, shop on 8767, video on 8768.
