package importer

import (
	"io/fs"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"

	"github.com/rufreakde/yaml-dom/internal/stdlib"
)

// Inline SVG and MathML are written with the svg and mathml Standard library
// packages: Element names as those languages spell them, attributes under the
// camelCase key each Spec declares.

// foreignPackage maps real names back to the names authors write.
type foreignPackage struct {
	elements map[string]string            // tag → Element name
	attrs    map[string]map[string]string // tag → real attribute name → key
	globals  map[string]string
}

var foreignPackages = map[string]*foreignPackage{}

func attrNames(n *yaml.Node) map[string]string {
	out := map[string]string{}
	if n == nil {
		return out
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, v := n.Content[i].Value, n.Content[i+1]
		real := kebab(key)
		if v.Kind == yaml.MappingNode {
			for j := 0; j+1 < len(v.Content); j += 2 {
				if v.Content[j].Value == "name" {
					real = v.Content[j+1].Value
				}
			}
		}
		out[real] = key
	}
	return out
}

func field(doc *yaml.Node, key string) *yaml.Node {
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			return root.Content[i+1]
		}
	}
	return nil
}

func loadForeign(pkg string) *foreignPackage {
	if p := foreignPackages[pkg]; p != nil {
		return p
	}
	p := &foreignPackage{elements: map[string]string{}, attrs: map[string]map[string]string{}}
	entries, _ := fs.ReadDir(stdlib.FS, pkg+"/specs")
	for _, e := range entries {
		var doc yaml.Node
		raw, _ := fs.ReadFile(stdlib.FS, pkg+"/specs/"+e.Name())
		if yaml.Unmarshal(raw, &doc) != nil {
			continue
		}
		if name := field(&doc, "$name"); name != nil {
			p.elements[name.Value] = strings.TrimSuffix(e.Name(), ".spec.yaml")
			p.attrs[name.Value] = attrNames(field(&doc, "$attributes"))
		}
	}
	var doc yaml.Node
	raw, _ := fs.ReadFile(stdlib.FS, pkg+"/globals.yaml")
	if yaml.Unmarshal(raw, &doc) == nil {
		p.globals = attrNames(field(&doc, "$attributes"))
	}
	foreignPackages[pkg] = p
	return p
}

// packageOf names the Standard library package for a parser namespace.
func packageOf(namespace string) string {
	if namespace == "math" {
		return "mathml"
	}
	return namespace // "svg"
}

// foreignElement converts an SVG or MathML Element and everything in it. The
// returned Spec only tells the HTML parent that this may sit where an image can.
func (im *importer) foreignElement(n *html.Node) (*yaml.Node, *elementSpec) {
	pkg := packageOf(n.Namespace)
	p := loadForeign(pkg)
	name, known := p.elements[n.Data]
	if !known {
		im.warn("<%s> was dropped: it is not in the %s package", n.Data, pkg)
		return nil, nil
	}
	if im.packages == nil {
		im.packages = map[string]bool{}
	}
	im.packages[pkg] = true

	attrs := mapping()
	for _, a := range n.Attr {
		real := a.Key
		if a.Namespace != "" {
			real = a.Namespace + ":" + a.Key
		}
		key, ok := p.attrs[n.Data][real]
		if !ok {
			key, ok = p.globals[real]
		}
		if !ok && (strings.HasPrefix(real, "data-") || strings.HasPrefix(real, "aria-")) {
			key, ok = camel(real)
		}
		if !ok && strings.HasPrefix(real, "on") && real == strings.ToLower(real) && !strings.ContainsFunc(real, unicode.IsPunct) {
			key, ok = real, true
		}
		if !ok {
			im.warn("<%s>: attribute %q is not in the %s package and was dropped", n.Data, real, pkg)
			continue
		}
		add(attrs, key, lit(a.Val))
	}

	list := sequence()
	onlyText := false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.TextNode:
			if strings.TrimSpace(c.Data) == "" {
				continue // whitespace between SVG and MathML Elements carries nothing
			}
			onlyText = len(list.Content) == 0 && c.NextSibling == nil
			list.Content = append(list.Content, lit(c.Data))
		case html.ElementNode:
			if node, _ := im.element(c); node != nil { // HTML again inside foreignObject
				list.Content = append(list.Content, node)
			}
		case html.CommentNode:
			list.Content = append(list.Content, single("$comment", lit(c.Data)))
		}
	}

	spec := &elementSpec{Name: n.Data, Categories: []string{"flow", "phrasing", "embedded"}, open: true, node: mapping()}
	switch {
	case len(attrs.Content) == 0 && onlyText:
		return single(name, list.Content[0]), spec
	case len(attrs.Content) == 0 && len(list.Content) > 0:
		return single(name, list), spec
	case len(list.Content) > 0:
		add(attrs, "$content", list)
	}
	return single(name, attrs), spec
}

// config lists the Standard library packages the imported page needs.
func (im *importer) config() *yaml.Node {
	list := sequence()
	list.Content = append(list.Content, str("html5"))
	for _, pkg := range []string{"svg", "mathml"} {
		if im.packages[pkg] {
			list.Content = append(list.Content, str(pkg))
		}
	}
	cfg := mapping()
	add(cfg, "stdlib", list)
	return cfg
}
