// Package stdlib embeds the Standard library: one Spec per HTML5 element, and
// the optional svg and mathml packages.
//
// It ships inside the compiler and is versioned with it. html5 also holds
// whatwg-index.json, the snapshot of the HTML standard the Specs are tested against.
package stdlib

import "embed"

//go:embed html5 svg mathml
var FS embed.FS
