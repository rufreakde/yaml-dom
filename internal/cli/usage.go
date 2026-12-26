// Package cli holds what the yamldom command and its documentation share.
package cli

// Usage is printed when the command is called wrongly. The documentation site
// shows the same text.
const Usage = `usage:
  yamldom init [dir]                        write a new Project
  yamldom init <git-url[@version]> [dir]    copy a Boilerplate
  yamldom build [--release] [dir]           yamldom to html5, into dist/
  yamldom watch [--port N] [--direct] [dir ...]
                                            serve the site and rebuild on every change;
                                            --direct serves without writing dist/;
                                            several Projects get one port each, counting
                                            up from N. A folder stands for the Projects
                                            directly inside it; dir/... for all below it
  yamldom check [dir]                       validate without writing anything
  yamldom describe [name]                   what the Project holds; with a name, a Component,
                                            Feature or Data file: its Inputs, Slots, fields
  yamldom describe element <name>           an Element: its attributes and content
  yamldom create <kind> <name> [in:type ..] write a new component, feature, page or data
                                            file in its folder; --style adds a stylesheet
  yamldom skill [--install]                 print the skill that teaches an AI assistant
                                            yamldom, or write it into this Project
  yamldom import <file.html> [dir]          html5 to yamldom
  yamldom lsp                               serve an editor: Problems as you type,
                                            completion, hover, go to definition
  yamldom version                           print the version

options:
  --json       print data in place of text (build, check, describe, create)
  --dir <dir>  the Project to work in (describe, create, skill); default: here`
