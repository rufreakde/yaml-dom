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
				s, err := parseSpec(nil, root.Content[0])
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
			if lib.globals, stdErr = parseAttrs(nil, get(g.Content[0], "$attributes")); stdErr != nil {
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
	if f.Broken[key] {
		return nil, errReported
	}
	if ns != "" {
		if s := p.libs[ns].specs[key]; s != nil {
			return s, nil
		}
		return nil, prob("unknown-element", "`%s` is not an Element of the %s package", key, ns).label("unknown Element").
			help("inside `%s`, a name means an Element of the %s package.", packageRoots[ns], ns).
			suggest(key, keys(p.libs[ns].specs), "- %s:")
	}
	for _, pkg := range keys(packageRoots) {
		if key == packageRoots[pkg] {
			if !p.enabled[pkg] {
				return nil, prob("package-off", "`%s` belongs to the %s package, which this Project has not switched on", key, pkg).label("needs %s", pkg).
					help("list the package under `stdlib` in yamldom.config.yaml, next to index.yaml.").
					example("# yamldom.config.yaml\nstdlib: [html5, %s]", pkg)
			}
			return p.libs[pkg].specs[key], nil
		}
	}
	if s := p.lib.specs[key]; s != nil {
		return s, nil
	}
	names := append(keys(p.lib.specs), keys(f.Specs)...)
	return nil, prob("unknown-element", "`%s` is not an Element", key).label("unknown Element").
		help("it is not in the Standard library, and this file imports no Spec under that name.").
		suggest(key, names, "- %s:")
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

// at places a Problem at a node when the file is known. The Specs embedded in
// the compiler have no file.
func at(f *File, n *yaml.Node, pr *Problem) *Problem {
	if f != nil {
		return pr.in(f, f.span(n))
	}
	return pr
}

var specKeys = []string{"$name", "$void", "$categories", "$attributes", "$content"}

const specExample = "$name: my-widget\n$attributes:\n  size: number\n  tone: { enum: [calm, loud] }"

func parseSpec(f *File, n *yaml.Node) (*Spec, error) {
	if n.Kind != yaml.MappingNode {
		return nil, at(f, n, prob("spec-shape", "a Spec must be a map").label("not a map").
			help("a Spec defines one Element: its name and the attributes it takes.").example(specExample))
	}
	s := &Spec{Categories: map[string]bool{}}
	hasCategories := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		kn, v := n.Content[i], n.Content[i+1]
		k := kn.Value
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
			s.Attrs, err = parseAttrs(f, v)
			if err != nil {
				return nil, err
			}
		default:
			return nil, at(f, kn, prob("spec-key", "`%s` is not something a Spec can say", k).label("unknown keyword").
				help("a Spec may hold %s.", nameList(k, specKeys)).suggest(k, specKeys, "%s:"))
		}
		if err != nil {
			return nil, at(f, v, prob("spec-value", "`%s` of the Spec has the wrong form", k).label("wrong form").
				help("`$void` is true or false; `$categories` and `$content` are lists of names.").
				example("$name: my-widget\n$void: false\n$categories: [flow]\n$content: [phrasing]"))
		}
	}
	if s.Tag == "" {
		return nil, at(f, n, prob("spec-name", "a Spec needs `$name`: the name of the Element in HTML").label("no $name").
			help("the name is what ends up in the page as the tag.").example(specExample))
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

var attrTypes = []string{"string", "number", "boolean", "any"}

func parseAttrs(f *File, n *yaml.Node) (map[string]AttrSpec, error) {
	out := map[string]AttrSpec{}
	if n == nil {
		return out, nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, v := n.Content[i].Value, n.Content[i+1]
		a := AttrSpec{Type: v.Value}
		typeN := v
		if v.Kind == yaml.MappingNode {
			var m struct {
				Type     string   `yaml:"type"`
				Enum     []string `yaml:"enum"`
				Required bool     `yaml:"required"`
				Name     string   `yaml:"name"`
			}
			if err := v.Decode(&m); err != nil {
				return nil, at(f, v, prob("spec-attr-form", "the attribute `%s` has the wrong form", name).label("wrong form").
					help("the long form of an attribute may hold `type`, `enum`, `required` and `name`.").
					example("%s: { type: string, required: true }", name))
			}
			a = AttrSpec{Type: m.Type, Enum: m.Enum, Required: m.Required, Name: m.Name}
			if m.Enum != nil {
				a.Type = "enum"
			}
			if t := get(v, "type"); t != nil {
				typeN = t
			}
		}
		switch a.Type {
		case "string", "number", "boolean", "any", "enum":
		default:
			pr := at(f, typeN, prob("spec-attr-type", "`%s` is not a type an attribute can have", a.Type).label("unknown type").
				help("the types are %s. For a fixed set of texts, use `enum`.", nameList(a.Type, attrTypes)).
				suggest(a.Type, attrTypes, name+": %s"))
			if !pr.HasReplace && pr.Example == "" {
				pr.example("%s: string", name)
			}
			return nil, pr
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
// the text, and whether the attribute is bare. key and tag are for the message.
func attrValue(tag, key string, a AttrSpec, v any) (string, bool, error) {
	b, isBool := v.(bool)
	switch a.Type {
	case "boolean":
		if !isBool {
			return "", false, prob("attr-type", "`%s` on `<%s>` is either on or off, and this is %s", key, tag, kindWord(v)).label("not true or false").
				help("write true to set the attribute; false, or nothing at all, leaves it out.").replace("true")
		}
	case "number":
		if _, err := strconv.ParseFloat(text(v), 64); err != nil || isBool {
			return "", false, prob("attr-type", "`%s` on `<%s>` must be a number, and this is %s", key, tag, kindWord(v)).label("not a number").
				help("write the number on its own, without a unit.").example("%s: 3", key)
		}
	case "string":
		if isBool {
			return "", false, prob("attr-type", "`%s` on `<%s>` must be text, and YAML reads `%v` as true or false", key, tag, b).label("read as true or false").
				help("put the word in quotes to make it text.").replace(strconv.Quote(strconv.FormatBool(b)))
		}
	case "enum":
		s := text(v)
		for _, e := range a.Enum {
			if strings.EqualFold(e, s) {
				return s, false, nil // true and false are written out for enums
			}
		}
		if s != "" && !isBool {
			return "", false, prob("attr-enum", "`%s` on `<%s>` cannot be `%s`", key, tag, s).label("not one of the allowed values").
				help("it takes %s.", nameList(s, a.Enum)).suggest(s, a.Enum, key+": %s")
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
