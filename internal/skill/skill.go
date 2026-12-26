// Package skill holds the skill that teaches an AI assistant to work in a
// yamldom Project. It is kept short on purpose: it is loaded whole whenever it
// applies, and the yamldom command answers everything else on request.
package skill

import _ "embed"

// Text is the skill file.
//
//go:embed SKILL.md
var Text string

// Path is where the skill lives inside a Project.
const Path = ".claude/skills/yamldom/SKILL.md"

// AgentsPath is the file most AI assistants read on their own.
const AgentsPath = "AGENTS.md"

// Agents is a short note for any AI assistant: it points at the skill and
// names the commands, so that an assistant that does not load skills still
// finds its way.
const Agents = `# For AI assistants

This is a yamldom Project: YAML files that ` + "`yamldom build`" + ` turns into static HTML.

Read ` + "`" + Path + "`" + ` before changing anything. It is short, and it explains the layers and the commands.

## Commands

| To | Run |
|---|---|
| see what the Project holds | ` + "`yamldom describe`" + ` |
| see what a Component takes, or what a Data file holds | ` + "`yamldom describe <name>`" + ` |
| see which pages a change reaches | ` + "`yamldom describe <name> --impact`" + ` |
| create a file in the right place | ` + "`yamldom create component <name> [input:type …]`" + ` |
| check your work; apply each ` + "`replace`" + ` it gives | ` + "`yamldom check --json`" + ` |
| look at the result | ` + "`yamldom snapshot`" + `, then read the pictures in ` + "`snapshots/`" + ` |

A change is done when ` + "`yamldom check`" + ` reports no errors.

## Tools

Have ` + "`yq`" + ` installed (https://github.com/mikefarah/yq). The files are plain YAML, and ` + "`yq`" + ` reads or changes one value without touching the rest of a file:

` + "```sh" + `
yq '.["$inputs"]' components/card.comp.yaml
yq -i '.["$state"].siteName = "Fjord Goods"' index.yaml
` + "```" + `
`
