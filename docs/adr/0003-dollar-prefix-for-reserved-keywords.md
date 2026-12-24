# Reserved keywords use a `$` prefix

Reserved keywords are lowercase with a `$` prefix (`$content`, `$if`, `$import`). We started with all-caps keywords (`CONTENT`), which read as dated, and wanted a sigil instead. `$` is the one candidate that is legal unquoted in plain YAML, and it already marks interpolation (`${title}`), so it consistently means "this belongs to yamldom".

## Considered options

- **`@content`**: the preferred look, matching Angular's `@if` / `@for`. Rejected because `@` is a reserved character in YAML and cannot start an unquoted key; every keyword would need quotes (`"@content":`), or yamldom would need its own dialect and parser and lose standard YAML tooling.
- **`#content`**: rejected because `#` starts a YAML comment, so the key silently disappears.
- **`_content`**: legal, but reads as "private" to most developers.
- **All caps**: legal, rejected on readability.

## Consequences

- Every yamldom file stays standard YAML, so existing parsers, linters, formatters and schema-based editor completion work unchanged.
- `${…}` must be quoted inside a YAML flow collection, where braces are syntax.
