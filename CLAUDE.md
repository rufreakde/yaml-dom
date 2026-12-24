# yamldom

A YAML authoring format that compiles to HTML5, with a Go compiler. `SPEC.md` is the format, `GLOSSARY.md` the vocabulary, `docs/adr/` the reasoning.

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

## Checks

```
gofmt -l internal cmd
go vet ./...
go test ./...
```

## Ports

`yamldom watch` defaults to port 8000. The preview in `.claude/launch.json` runs `yamldom watch --port 8765 ./examples/...`, which serves the examples in alphabetical order: deals on 8765, manga on 8766, shop on 8767, video on 8768.
