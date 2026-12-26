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
