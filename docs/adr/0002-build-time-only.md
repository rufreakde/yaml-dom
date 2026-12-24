# Build-time only, including state

yamldom expands everything (Components, Features, Inputs, `$if`, `$each`, `$state`) at build time and emits plain HTML with no runtime and no JavaScript of its own. `$state` was proposed in the spirit of a Zustand-style store, but we limited it to build-time shared values: that removes long chains of passed-down Inputs, which was the actual problem, without committing to an emitted runtime, event handling and a re-render model.

## Considered options

- **Reactive runtime state**: the page updates in the browser when state changes. Rejected for now as a much larger feature that would reverse the build-time-only rule. If it is ever added, it should be a separate, explicit decision and not an extension of `$state`.

## Consequences

- Browser-side behaviour is written in a Component's own `$script` file, which yamldom never parses.
- `$state` is readable only within the Project that declares it; an imported Package is limited to its Inputs, so it carries no hidden requirements.
