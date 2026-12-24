package compiler

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/rufreakde/yaml-dom/internal/stdlib"
)

// AttrSpec is the declared type of one attribute.
type AttrSpec struct {
	Type     string // string, number, boolean, any, enum
	Enum     []string
	Required bool
	// Name is the attribute's real spelling when it is not the kebab-case of
	// the key: viewBox, xlink:href.
	Name string
}

// Spec is the definition of one Element.
type Spec struct {
	Tag        string
	Void       bool
	Categories map[string]bool
	Content    []string // categories and element tags; see allows
	Attrs      map[string]AttrSpec
	lib        *library
}

// library is one Standard library package: html5, svg or mathml.
type library struct {
	name    string
	specs   map[string]*Spec
	globals map[string]AttrSpec
}

// The element that switches into each optional package.
var packageRoots = map[string]string{"svg": "svg", "mathml": "math"}

var (
	stdOnce sync.Once
	std     map[string]*library
	stdErr  error
)

// standardLibrary loads the embedded packages once.
func standardLibrary() (map[string]*library, error) {
	stdOnce.Do(func() {
		libs := map[string]*library{}
		for _, pkg := range []string{"html5", "svg", "mathml"} {
			lib := &library{name: pkg, specs: map[string]*Spec{}}
			entries, err := fs.ReadDir(stdlib.FS, pkg+"/specs")
			if err != nil {
				stdErr = err
				return
			}
			for _, e := range entries {
				name := pkg + "/specs/" + e.Name()
				var root yaml.Node
				raw, _ := fs.ReadFile(stdlib.FS, name)
				if stdErr = yaml.Unmarshal(raw, &root); stdErr != nil {
					return
				}
				s, err := parseSpec(root.Content[0])
				if err != nil {
					stdErr = fmt.Errorf("%s: %w", name, err)
					return
				}
				s.lib = lib
				lib.specs[strings.TrimSuffix(e.Name(), ".spec.yaml")] = s
			}
			var g yaml.Node
			raw, _ := fs.ReadFile(stdlib.FS, pkg+"/globals.yaml")
			if stdErr = yaml.Unmarshal(raw, &g); stdErr != nil {
				return
			}
			if lib.globals, stdErr = parseAttrs(get(g.Content[0], "$attributes")); stdErr != nil {
				stdErr = fmt.Errorf("%s/globals.yaml: %w", pkg, stdErr)
				return
			}
			libs[pkg] = lib
		}
		std = libs
	})
	return std, stdErr
}

// findSpec resolves an Element name. A custom Spec the file imports comes
// first. Otherwise the position decides: inside <svg> or <math> a name means
// that package's Element (so `a` and `title` there are the SVG ones); elsewhere
// it is HTML. svg and math themselves switch packages, if the Project has
// enabled them in its config.
func (p *Project) findSpec(f *File, ns, key string) (*Spec, error) {
	if s := f.Specs[key]; s != nil {
		return s, nil
	}
	if ns != "" {
		if s := p.libs[ns].specs[key]; s != nil {
			return s, nil
		}
		return nil, fmt.Errorf("unknown Element %q inside <%s>: it is not in the %s package", key, packageRoots[ns], ns)
	}
	for pkg, rootName := range packageRoots {
		if key == rootName {
			if !p.enabled[pkg] {
				return nil, fmt.Errorf("<%s> needs the %s package: add it to stdlib in yamldom.config.yaml", key, pkg)
			}
			return p.libs[pkg].specs[key], nil
		}
	}
	if s := p.lib.specs[key]; s != nil {
		return s, nil
	}
	return nil, fmt.Errorf("unknown Element %q: it is not in the Standard library and no Spec is imported for it", key)
}

// childPackage is the package the content of an Element belongs to.
func (s *Spec) childPackage(current string) string {
	if s.lib == nil {
		return current
	}
	switch {
	case s.Tag == "foreignObject" && s.lib.name == "svg":
		return "" // HTML again
	case s.Tag == packageRoots[s.lib.name]:
		return s.lib.name
	}
	return current
}

func parseSpec(n *yaml.Node) (*Spec, error) {
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("a Spec must be a map")
	}
	s := &Spec{Categories: map[string]bool{}}
	hasCategories := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		var err error
		switch k {
		case "$name":
			s.Tag = v.Value
		case "$void":
			err = v.Decode(&s.Void)
		case "$categories":
			hasCategories = true
			var list []string
			err = v.Decode(&list)
			for _, c := range list {
				s.Categories[c] = true
			}
		case "$content":
			if v.Kind == yaml.ScalarNode {
				s.Content = []string{v.Value}
			} else {
				err = v.Decode(&s.Content)
			}
		case "$attributes":
			s.Attrs, err = parseAttrs(v)
		default:
			err = fmt.Errorf("%q is not a Spec key", k)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
	}
	if s.Tag == "" {
		return nil, fmt.Errorf("$name is required")
	}
	if !hasCategories { // a custom element can go wherever a span or a div can
		s.Categories["flow"], s.Categories["phrasing"] = true, true
	}
	if s.Content == nil {
		s.Content = []string{"flow"}
	}
	if s.Void {
		s.Content = []string{"none"}
	}
	return s, nil
}

func parseAttrs(n *yaml.Node) (map[string]AttrSpec, error) {
	out := map[string]AttrSpec{}
	if n == nil {
		return out, nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, v := n.Content[i].Value, n.Content[i+1]
		a := AttrSpec{Type: v.Value}
		if v.Kind == yaml.MappingNode {
			var m struct {
				Type     string   `yaml:"type"`
				Enum     []string `yaml:"enum"`
				Required bool     `yaml:"required"`
				Name     string   `yaml:"name"`
			}
			if err := v.Decode(&m); err != nil {
				return nil, fmt.Errorf("attribute %q: %w", name, err)
			}
			a = AttrSpec{Type: m.Type, Enum: m.Enum, Required: m.Required, Name: m.Name}
			if m.Enum != nil {
				a.Type = "enum"
			}
		}
		switch a.Type {
		case "string", "number", "boolean", "any", "enum":
		default:
			return nil, fmt.Errorf("attribute %q: unknown type %q", name, a.Type)
		}
		out[name] = a
	}
	return out, nil
}

// hasPrefixWord reports whether name is prefix followed by an upper-case letter,
// as in dataUserId and ariaLabel.
func hasPrefixWord(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	return ok && rest != "" && unicode.IsUpper(rune(rest[0]))
}

// attrSpec finds the declaration of an attribute on an Element: its own, a
// global one, or the open families data*, aria* and on* event handlers.
func (l *library) attrSpec(s *Spec, name string) (AttrSpec, bool) {
	if a, ok := s.Attrs[name]; ok {
		return a, true
	}
	if a, ok := l.globals[name]; ok {
		return a, true
	}
	if hasPrefixWord(name, "data") || hasPrefixWord(name, "aria") ||
		(strings.HasPrefix(name, "on") && len(name) > 2 && name == strings.ToLower(name)) {
		return AttrSpec{Type: "any"}, true
	}
	return AttrSpec{}, false
}

// attrValue checks a value against its declaration and returns how to write it:
// the text, and whether the attribute is bare.
func attrValue(a AttrSpec, v any) (string, bool, error) {
	b, isBool := v.(bool)
	switch a.Type {
	case "boolean":
		if !isBool {
			return "", false, fmt.Errorf("is a boolean attribute; use true or false")
		}
	case "number":
		if _, err := strconv.ParseFloat(text(v), 64); err != nil || isBool {
			return "", false, fmt.Errorf("must be a number, got %q", text(v))
		}
	case "string":
		if isBool {
			return "", false, fmt.Errorf("must be text, got %v", b)
		}
	case "enum":
		s := text(v)
		for _, e := range a.Enum {
			if strings.EqualFold(e, s) {
				return s, false, nil // true and false are written out for enums
			}
		}
		if s != "" && !isBool {
			return "", false, fmt.Errorf("must be one of %v, got %q", a.Enum, s)
		}
	}
	if isBool {
		return "", true, nil
	}
	return text(v), false, nil
}

// allows reports whether a child Element fits the parent's content model. A
// child is allowed if its tag is listed, or it belongs to a listed category;
// "transparent" allows anything.
func (s *Spec) allows(child *Spec) bool {
	for _, c := range s.Content {
		if c == "transparent" || c == child.Tag || child.Categories[c] {
			return true
		}
	}
	return false
}

func (s *Spec) allowsText() bool {
	for _, c := range s.Content {
		switch c {
		case "flow", "phrasing", "text", "transparent":
			return true
		}
	}
	return false
}
