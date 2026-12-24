# Components may not use components

A Component is built only from Elements; composing Components is the job of a separate file type, the Feature, which in turn may not contain Elements or define Components. We chose this strict split because allowing definition and composition in one place invites shortcuts: people stop designing a Component properly and scatter half-finished ones around instead. Keeping the layers apart forces every Component to be a complete, self-contained unit.

## Consequences

- Nesting one Component's output inside another's is done with Slots, filled by a Feature or the Index. The outer Component never knows what fills it.
- The Index contains no Elements either, so html5 → yamldom must always generate at least one Component.
- A layout wrapper, however small, is a Component. A Feature may not contain even a single wrapper `div`.
