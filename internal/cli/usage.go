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
  yamldom import <file.html> [dir]          html5 to yamldom
  yamldom lsp                               serve an editor: Problems as you type,
                                            completion, hover, go to definition
  yamldom version                           print the version`
