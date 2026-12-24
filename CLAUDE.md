# yamldom

A YAML authoring format that compiles to HTML5, with a Go compiler. `SPEC.md` is the format, `GLOSSARY.md` the vocabulary, `docs/adr/` the reasoning.

## After changing the compiler

The user runs a globally installed `yamldom` (in `C:\Users\Admin\go\bin`, on PATH). It is a snapshot of the source, so after any change under `cmd/` or `internal/`, reinstall it from the repository root once the tests pass:

```
go install ./cmd/yamldom
```

Otherwise the user's `yamldom` keeps running the old code.

## Checks

```
gofmt -l internal cmd
go vet ./...
go test ./...
```

## Ports

`yamldom watch` defaults to port 8000. The preview in `.claude/launch.json` runs `yamldom watch --port 8765 ./examples/...`, which serves the examples in alphabetical order: deals on 8765, manga on 8766, shop on 8767, video on 8768.
