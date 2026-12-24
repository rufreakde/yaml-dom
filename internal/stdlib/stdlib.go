// Package stdlib embeds the Standard library: one Spec per HTML5 element.
//
// It is built into the compiler until the Standard library has a home of its own
// and can be pinned from yamldom.config.yaml.
package stdlib

import "embed"

//go:embed html5
var FS embed.FS
