package importer

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"gopkg.in/yaml.v3"
)

// Converting HTML without Round-trip metadata: one Component per element of <body>.

const spaces = " \t\n\f\r" // HTML white space; a no-break space is text

var inlineTags = tagSet("a abbr b bdi bdo br button cite code data dfn em i img input kbd label mark q s samp " +
	"select small span strong sub sup textarea time u var wbr")

var verbatimTags = tagSet("pre textarea script style")

func tagSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, t := range strings.Fields(s) {
		m[t] = true
	}
	return m
}

// collapse turns every run of white space into one space.
func collapse(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if strings.ContainsRune(spaces, r) {
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	if space {
		b.WriteByte(' ')
	}
	return b.String()
}

// normalize applies the white space rules to the tree below n, in place.
func normalize(n *html.Node) {
	if n.Type == html.ElementNode && verbatimTags[n.Data] {
		return
	}
	// Comments do not separate words, so they are looked past.
	neighbour := func(c *html.Node, next func(*html.Node) *html.Node) bool {
		for c = next(c); c != nil && c.Type == html.CommentNode; c = next(c) {
		}
		return c != nil && (c.Type == html.TextNode || c.Type == html.ElementNode && inlineTags[c.Data])
	}
	var drop []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.TextNode {
			normalize(c)
			continue
		}
		data := collapse(c.Data)
		if data == " " && !(neighbour(c, func(x *html.Node) *html.Node { return x.PrevSibling }) &&
			neighbour(c, func(x *html.Node) *html.Node { return x.NextSibling })) {
			drop = append(drop, c)
			continue
		}
		if n.Type == html.ElementNode && !inlineTags[n.Data] {
			if c.PrevSibling == nil {
				data = strings.TrimPrefix(data, " ")
			}
			if c.NextSibling == nil {
				data = strings.TrimSuffix(data, " ")
			}
		}
		c.Data = data
	}
	for _, c := range drop {
		n.RemoveChild(c)
	}
}

// foreign writes a Component per element child of <body> and returns the list
// of uses, along with the text of <style> elements found directly in <body>.
func (im *importer) foreign(body *html.Node) (*yaml.Node, []string, error) {
	nodes := children(body)
	for i, n := range nodes {
		// Spaces between inline elements of <body> have nowhere to go.
		if i > 0 && i+1 < len(nodes) && n.Type == html.TextNode && strings.Trim(n.Data, spaces) == "" &&
			inlineTags[nodes[i-1].Data] && inlineTags[nodes[i+1].Data] {
			im.warn("white space between inline elements directly in <body> was dropped")
		}
	}
	normalize(body)

	list := sequence()
	var css []string
	count := map[string]int{}
	names, ids := map[string]bool{}, map[string]bool{}
	for _, n := range children(body) {
		switch {
		case n.Type != html.ElementNode:
			im.warn("dropped %s directly in <body>", describe(n))
			continue
		case n.DataAtom == atom.Style:
			css = append(css, textOf(n))
			continue
		}
		base := componentName(n.Data)
		var name string
		for name == "" || names[name] {
			count[base]++
			name = base
			if count[base] > 1 {
				name += strconv.Itoa(count[base])
			}
		}
		names[name] = true

		// The compiler gives the root its own id and data-yd attributes.
		n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool {
			switch {
			case a.Key == "data-yd" || a.Key == "data-yd-in":
				im.warn("<%s>: %s is replaced by the generated Component's own", n.Data, a.Key)
			case a.Key == "id" && a.Val == "":
				im.warn("<%s>: empty id dropped", n.Data)
			case a.Key == "id" && ids[a.Val]:
				im.warn("<%s>: duplicate id %q dropped, the compiler rejects it", n.Data, a.Val)
			default:
				if a.Key == "id" {
					ids[a.Val] = true
				}
				return false
			}
			return true
		})

		im.needs = map[string]bool{}
		root, _ := im.element(n)
		if root == nil {
			continue
		}
		comp := mapping()
		if len(im.needs) > 0 {
			imports := mapping()
			for _, element := range slices.Sorted(maps.Keys(im.needs)) {
				add(imports, element, str(specPath(element)))
				if !slices.Contains(im.imported, element) {
					im.imported = append(im.imported, element)
				}
			}
			add(comp, "$import", imports)
		}
		add(comp, "$root", root)
		rel := "components/" + name + ".comp.yaml"
		if err := im.addYAML(rel, comp); err != nil {
			return nil, nil, err
		}
		im.addImport(name, rel)
		list.Content = append(list.Content, single(name, mapping()))
	}
	for _, element := range im.imported {
		if err := im.writeSpec(element, specPath(element)); err != nil {
			return nil, nil, err
		}
	}
	if len(im.imported) > 0 {
		im.warn("custom or non-conforming Elements; Specs written to specs/ for: %s", strings.Join(im.imported, ", "))
	}
	return list, css, nil
}

// componentName is "page" plus the capitalised tag, safe as a file name.
func componentName(tag string) string {
	name, _ := camel(tag)
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, name)
	if name == "" {
		return "page"
	}
	r := []rune(name)
	r[0] = unicode.ToUpper(r[0])
	return "page" + string(r)
}

// element converts an Element to one of the three forms of SPEC section 7.1,
// and returns its Spec. Both are nil if it cannot be written at all.
func (im *importer) element(n *html.Node) (*yaml.Node, *elementSpec) {
	name, _ := camel(n.Data)
	spec, custom := im.spec(name, n.Data)
	if strings.Contains(name, ".") {
		im.warn("<%s> was dropped: a Spec name cannot contain a dot", n.Data)
		return nil, nil
	}
	im.checkLimits(n)
	attrs, relaxed := im.attributes(spec, n.Attr, true)

	list := sequence()
	onlyText := false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.TextNode:
			if strings.TrimSpace(c.Data) != "" && !spec.allowsText() {
				spec.open = true
			}
			onlyText = len(list.Content) == 0 && c.NextSibling == nil
			list.Content = append(list.Content, lit(c.Data))
		case html.ElementNode:
			node, childSpec := im.element(c)
			if node == nil {
				continue
			}
			if !spec.allows(childSpec) {
				spec.open = true
			}
			list.Content = append(list.Content, node)
		case html.CommentNode:
			if strings.Contains(c.Data, "--") {
				im.warn(`comment %q: the compiler rewrites "--" as "- -"`, c.Data)
			}
			list.Content = append(list.Content, single("$comment", lit(c.Data)))
		}
	}
	// A Spec already relaxed elsewhere is only imported where it is needed.
	if custom || relaxed || spec.open && !spec.conforms(n, im) {
		im.needs[name] = true
	}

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

// conforms reports whether the content of n passes the Spec before relaxing.
func (s *elementSpec) conforms(n *html.Node, im *importer) bool {
	strict := *s
	strict.open = false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.TextNode:
			if strings.TrimSpace(c.Data) != "" && !strict.allowsText() {
				return false
			}
		case html.ElementNode:
			name, _ := camel(c.Data)
			if child, _ := im.spec(name, c.Data); !strict.allows(child) {
				return false
			}
		}
	}
	return true
}

// checkLimits warns about content the compiler cannot write back faithfully.
func (im *importer) checkLimits(n *html.Node) {
	first := n.FirstChild
	if first == nil || first.Type != html.TextNode {
		return
	}
	switch n.Data {
	case "pre", "textarea", "listing":
		if strings.HasPrefix(first.Data, "\n") {
			im.warn("<%s> starts with an empty line, which the compiler loses", n.Data)
		}
	case "iframe", "noembed", "noframes", "xmp", "plaintext":
		if strings.ContainsAny(first.Data, "<>&") {
			im.warn("<%s> holds raw text, which the compiler escapes", n.Data)
		}
	}
}
