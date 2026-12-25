# The documentation site is not built with yamldom

yamldom compiles YAML to HTML, so building its own documentation with it looks like the obvious proof that it works. We build the documentation with a documentation generator instead, from Markdown, and publish it to GitHub Pages. Documentation is mostly long prose, and yamldom deliberately has no Markdown, puts every piece of text into a Component, and offers no search, sidebar or table of contents; making it a pleasant tool for prose would mean building a documentation system, not documenting yamldom.

## Considered options

- **Build the docs with yamldom.** Rejected: every paragraph would be a use of a text Component, and search, navigation and code highlighting would have to be written first.
- **Add Markdown support to yamldom so it can.** Rejected: it would change what the format is for the sake of one site, against the rule that nothing is hidden and everything is a Component.
- **A documentation generator for the prose, yamldom for what it is good at.** Chosen.

## Consequences

- yamldom is still shown working on the site: the example projects are built by yamldom in the same workflow and served live beside the docs.
- The reference pages for Elements, Problems and the command line are generated from the compiler's own data, so they cannot drift from it.
- Every complete example in the docs is a real Project that is compiled when the site is built; a page whose example no longer builds fails the build.
- The site is the single description of the format. `SPEC.md` is carved up into it rather than kept alongside.
- If yamldom ever gains what long prose needs, this decision should be revisited rather than worked around.
