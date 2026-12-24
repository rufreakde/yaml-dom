package importer

import (
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"

	"github.com/rufreakde/yaml-dom/internal/stdlib"
)

// The compiler checks every Element against its Spec, and real HTML often
// breaks those rules (custom elements, SVG, <a> around the wrong thing). A
// Component may import its own Spec for an Element, so where the Standard
// library's would reject the markup, a relaxed copy is written to specs/.

type attrDecl struct {
	Type string   `yaml:"type"`
	Enum []string `yaml:"enum"`
}

func (a *attrDecl) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		a.Type = n.Value
		return nil
	}
	type plain attrDecl
	err := n.Decode((*plain)(a))
	if a.Enum != nil {
		a.Type = "enum"
	}
	return err
}

type elementSpec struct {
	Name       string              `yaml:"$name"`
	Void       bool                `yaml:"$void"`
	Categories []string            `yaml:"$categories"`
	Content    yaml.Node           `yaml:"$content"`
	Attributes map[string]attrDecl `yaml:"$attributes"`

	node  *yaml.Node // the Spec as written, edited when relaxed
	added []string   // attributes declared by relaxing
	open  bool       // content made transparent
}

// spec returns the Spec for a yamldom Element name. custom is true when the
// Standard library has none, so a Component has to import a generated one.
func (im *importer) spec(name, tag string) (s *elementSpec, custom bool) {
	if s := im.specs[name]; s != nil {
		return s, s.node == nil
	}
	s = &elementSpec{}
	raw, err := fs.ReadFile(stdlib.FS, "html5/specs/"+name+".spec.yaml")
	var doc yaml.Node
	if err == nil && yaml.Unmarshal(raw, &doc) == nil && doc.Decode(s) == nil && s.Name == tag {
		s.node = doc.Content[0]
	} else {
		// A generated Spec; without $categories it may sit wherever a div can.
		s = &elementSpec{Name: tag, Categories: []string{"flow", "phrasing"}, open: true}
	}
	if im.specs == nil {
		im.specs = map[string]*elementSpec{}
	}
	im.specs[name] = s
	return s, s.node == nil
}

func globalAttrs() map[string]attrDecl {
	var g struct {
		Attributes map[string]attrDecl `yaml:"$attributes"`
	}
	raw, err := fs.ReadFile(stdlib.FS, "html5/globals.yaml")
	if err == nil {
		err = yaml.Unmarshal(raw, &g)
	}
	if err != nil {
		panic("embedded globals.yaml: " + err.Error())
	}
	return g.Attributes
}

var globals = globalAttrs()

// accepts reports whether the compiler takes this text for the attribute.
func (s *elementSpec) accepts(name, val string) (attrDecl, bool) {
	d, ok := s.Attributes[name]
	if !ok {
		d, ok = globals[name]
	}
	if !ok {
		family := func(prefix string) bool {
			rest, found := strings.CutPrefix(name, prefix)
			return found && rest != "" && unicode.IsUpper([]rune(rest)[0])
		}
		ok = family("data") || family("aria") ||
			len(name) > 2 && strings.HasPrefix(name, "on") && name == strings.ToLower(name)
		return attrDecl{Type: "any"}, ok
	}
	switch d.Type {
	case "boolean":
		return d, val == ""
	case "number":
		_, err := strconv.ParseFloat(val, 64)
		return d, err == nil
	case "enum":
		return d, val == "" || slices.ContainsFunc(d.Enum, func(e string) bool { return strings.EqualFold(e, val) })
	}
	return d, true
}

func (s *elementSpec) declare(name string) {
	if s.Attributes == nil {
		s.Attributes = map[string]attrDecl{}
	}
	s.Attributes[name] = attrDecl{Type: "any"}
	s.added = append(s.added, name)
}

func (s *elementSpec) content() []string {
	var list []string
	switch {
	case s.Void:
		return nil
	case s.open:
		return []string{"transparent"}
	case s.Content.Kind == yaml.ScalarNode:
		return []string{s.Content.Value}
	case s.Content.Decode(&list) != nil || len(list) == 0:
		return []string{"flow"}
	}
	return list
}

func (s *elementSpec) allowsText() bool {
	return slices.ContainsFunc(s.content(), func(c string) bool {
		return c == "flow" || c == "phrasing" || c == "text" || c == "transparent"
	})
}

func (s *elementSpec) allows(child *elementSpec) bool {
	return slices.ContainsFunc(s.content(), func(c string) bool {
		return c == "transparent" || c == child.Name || slices.Contains(child.Categories, c)
	})
}

// attributes is the map of an Element's attributes, in source order. A value the
// Spec rejects relaxes it; where no Spec can be imported ($head and $body,
// relax false) the attribute is dropped instead.
func (im *importer) attributes(s *elementSpec, attrs []html.Attribute, relax bool) (m *yaml.Node, relaxed bool) {
	m = mapping()
	for _, a := range attrs {
		key := a.Key
		if a.Namespace != "" {
			key = a.Namespace + ":" + key
		}
		if strings.HasPrefix(key, "$") {
			im.warn("<%s>: attribute %q dropped: names starting with $ are reserved", s.Name, key)
			continue
		}
		name := im.name(key)
		decl, ok := s.accepts(name, a.Val)
		added := slices.Contains(s.added, name)
		switch {
		case ok:
			relaxed = relaxed || added
		case relax:
			s.declare(name)
			decl, relaxed = attrDecl{Type: "any"}, true
		case decl.Type == "boolean":
			im.warn("<%s>: %s=%q written as a bare boolean attribute", s.Name, key, a.Val)
		default:
			im.warn("<%s>: attribute %s=%q is not valid HTML5 and was dropped", s.Name, key, a.Val)
			continue
		}
		bare := decl.Type == "boolean" || decl.Type == "any" && a.Val == "" && booleanAttrs[key]
		if bare {
			add(m, name, boolean(true))
		} else {
			add(m, name, lit(a.Val))
		}
	}
	return m, relaxed
}

// writeSpec writes specs/<file>.spec.yaml for an Element that needed one.
func (im *importer) writeSpec(name, rel string) error {
	s := im.specs[name]
	n := s.node
	if n == nil {
		n = mapping()
		add(n, "$name", str(s.Name))
	}
	set := func(key string, v *yaml.Node) {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				n.Content[i+1] = v
				return
			}
		}
		add(n, key, v)
	}
	if s.open {
		set("$content", str("transparent"))
	}
	if len(s.added) > 0 {
		attrs := mapping()
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == "$attributes" {
				attrs = n.Content[i+1]
			}
		}
	declare:
		for _, a := range s.added {
			for i := 0; i+1 < len(attrs.Content); i += 2 {
				if attrs.Content[i].Value == a {
					attrs.Content[i+1] = str("any")
					continue declare
				}
			}
			add(attrs, a, str("any"))
		}
		set("$attributes", attrs)
	}
	return im.addYAML(rel, n)
}

func specPath(name string) string {
	return "specs/" + strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			return r
		}
		return '_'
	}, name) + ".spec.yaml"
}
