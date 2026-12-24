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

`yamldom watch` defaults to port 8000. The preview in `.claude/launch.json` serves `examples/shop-prototype` on 8765.
