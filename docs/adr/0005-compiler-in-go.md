# The compiler is written in Go

The yamldom compiler is written in Go. It ships as one self-contained binary with no runtime to install, its HTML parser follows the HTML5 parsing rules that html5 → yamldom depends on, and its main YAML library keeps comments and layout, which the rule "append the hash to one import line and change nothing else" requires.

## Considered options

- **TypeScript**: where web developers already work, with Sass and esbuild native to it. Rejected because it needs a runtime on every machine; a Go binary can still be distributed through npm.
