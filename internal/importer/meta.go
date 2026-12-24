package importer

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"gopkg.in/yaml.v3"
)

// Reading Round-trip metadata (the reverse of the compiler's expand.go).

const (
	featureStart = "yd:"
	featureEnd   = "/yd"
	slotStart    = "yd-slot:"
	slotEnd      = "/yd-slot"
)

func hasMetadata(n *html.Node) bool {
	if n.Type == html.CommentNode && strings.HasPrefix(n.Data, featureStart) {
		return true
	}
	if _, ok := attr(n, "data-yd-in"); ok && n.Type == html.ElementNode {
		return true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if hasMetadata(c) {
			return true
		}
	}
	return false
}

// unwrapImplied removes attribute-less <tbody> and <colgroup> elements. The
// parser inserts them between a start marker and its end marker, which must be
// siblings; only markers and Component roots matter here.
func unwrapImplied(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		unwrapImplied(c)
		if (c.DataAtom == atom.Tbody || c.DataAtom == atom.Colgroup) && len(c.Attr) == 0 {
			for c.FirstChild != nil {
				g := c.FirstChild
				c.RemoveChild(g)
				n.InsertBefore(g, c)
			}
			n.RemoveChild(c)
		}
		c = next
	}
}

// matchEnd returns the index of the sibling closing the marker at nodes[i], or
// len(nodes) if there is none.
func (im *importer) matchEnd(nodes []*html.Node, i int, start, end string) int {
	depth := 0
	for j := i; j < len(nodes); j++ {
		if nodes[j].Type != html.CommentNode {
			continue
		}
		switch {
		case strings.HasPrefix(nodes[j].Data, start):
			depth++
		case nodes[j].Data == end:
			if depth--; depth == 0 {
				return j
			}
		}
	}
	im.warn("marker <!--%s--> has no matching <!--%s--> beside it", nodes[i].Data, end)
	return len(nodes)
}

// uses rebuilds a list of Component and Feature uses from sibling nodes.
func (im *importer) uses(nodes []*html.Node) *yaml.Node {
	list := sequence()
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		switch {
		case n.Type == html.TextNode && strings.Trim(n.Data, spaces) == "":
		case n.Type == html.CommentNode && strings.HasPrefix(n.Data, featureStart):
			end := im.matchEnd(nodes, i, featureStart, featureEnd)
			name, inputs, _ := strings.Cut(strings.TrimPrefix(n.Data, featureStart), " ")
			list.Content = append(list.Content,
				im.use(name, "features/"+name+".feature.yaml", inputs, nodes[i+1:end]))
			i = end
		case n.Type == html.ElementNode && hasAttr(n, "data-yd-in"):
			name, _ := attr(n, "data-yd")
			if name == "" {
				im.warn("<%s> has data-yd-in but no data-yd; skipped", n.Data)
				continue
			}
			inputs, _ := attr(n, "data-yd-in")
			im.checkID(n, name, inputs)
			list.Content = append(list.Content,
				im.use(name, "components/"+name+".comp.yaml", inputs, []*html.Node{n}))
		default:
			im.warn("skipped %s: not produced by a Component or Feature use", describe(n))
		}
	}
	return list
}

func hasAttr(n *html.Node, key string) bool {
	_, ok := attr(n, key)
	return ok
}

func describe(n *html.Node) string {
	switch n.Type {
	case html.ElementNode:
		return "<" + n.Data + ">"
	case html.CommentNode:
		return "comment <!--" + n.Data + "-->"
	}
	return "text " + strconv.Quote(strings.Trim(n.Data, spaces))
}

type fill struct {
	name string
	list *yaml.Node
	ids  map[string]int // lowest occurrence number per generated id prefix
}

// use writes one use: its Inputs, $id and the Slot fills found in its region.
func (im *importer) use(name, path, inputs string, region []*html.Node) *yaml.Node {
	im.addImport(name, path)
	val, err := inputsNode(inputs)
	if err != nil {
		im.warn("%s: unreadable inputs %q: %v", name, inputs, err)
		val = mapping()
	}
	var fills []fill
	im.fills(region, &fills)
	if len(fills) > 0 {
		slots := mapping()
		for _, f := range orderFills(fills) {
			add(slots, f.name, f.list)
		}
		add(val, "$slots", slots)
	}
	return single(name, val)
}

// fills finds the Slot fills written in the Index within a region, without
// descending into a fill: what is marked there belongs to the uses inside it.
func (im *importer) fills(nodes []*html.Node, out *[]fill) {
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		if n.Type == html.CommentNode && strings.HasPrefix(n.Data, slotStart) {
			end := im.matchEnd(nodes, i, slotStart, slotEnd)
			f := fill{name: strings.TrimPrefix(n.Data, slotStart), list: im.uses(nodes[i+1 : end]), ids: map[string]int{}}
			for _, c := range nodes[i+1 : end] {
				collectIDs(c, f.ids)
			}
			i = end
			if j := slices.IndexFunc(*out, func(o fill) bool { return o.name == f.name }); j < 0 {
				*out = append(*out, f)
			} else if a, b := yamlText((*out)[j].list), yamlText(f.list); a != b {
				im.warn("Slot %q renders differently in two places; kept the first", f.name)
			}
			continue
		}
		if n.Type == html.ElementNode {
			im.fills(children(n), out)
		}
	}
}

func yamlText(n *yaml.Node) string {
	b, _ := encode(n)
	return string(b)
}

// generatedID splits an id of the form prefix-name-N.
func generatedID(n *html.Node) (prefix string, num int, ok bool) {
	id, _ := attr(n, "id")
	name, _ := attr(n, "data-yd")
	i := strings.LastIndex(id, "-")
	if i < 0 || !strings.HasSuffix(id[:i], "-"+name) {
		return "", 0, false
	}
	num, err := strconv.Atoi(id[i+1:])
	return id[:i], num, err == nil
}

func collectIDs(n *html.Node, ids map[string]int) {
	if n.Type == html.ElementNode && hasAttr(n, "data-yd-in") {
		if p, num, ok := generatedID(n); ok {
			if old, seen := ids[p]; !seen || num < old {
				ids[p] = num
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		collectIDs(c, ids)
	}
}

// orderFills restores the order $slots was written in where it matters: the
// compiler numbers ids in that order, which need not be the order Slots render.
func orderFills(fills []fill) []fill {
	before := func(a, b fill) bool {
		for p, n := range a.ids {
			if m, ok := b.ids[p]; ok && n < m {
				return true
			}
		}
		return false
	}
	var out []fill
	for len(fills) > 0 {
		next := 0
		for i, f := range fills {
			if !slices.ContainsFunc(fills, func(o fill) bool { return before(o, f) }) {
				next = i
				break
			}
		}
		out = append(out, fills[next])
		fills = slices.Delete(fills, next, next+1)
	}
	return out
}

// checkID warns about an id that came from a loop key, which the flat list of
// uses cannot reproduce.
func (im *importer) checkID(n *html.Node, name, inputs string) {
	id, _ := attr(n, "id")
	if _, _, ok := generatedID(n); ok || strings.Contains(inputs, `"$id":`) {
		return
	}
	if strings.HasPrefix(id, "index-"+name+"-") {
		im.warn("id %q came from a $each/$key loop; the rebuilt use gets a numbered id (set $id to keep it)", id)
	}
}

// inputsNode converts a data-yd-in object to YAML, keeping key order.
func inputsNode(s string) (*yaml.Node, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	n, err := jsonNode(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("trailing data")
	}
	if n.Kind != yaml.MappingNode {
		return nil, errors.New("not a JSON object")
	}
	return n, nil
}

func jsonNode(dec *json.Decoder) (*yaml.Node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		n := sequence()
		if v == '{' {
			n = mapping()
		}
		for dec.More() {
			if v == '{' {
				key, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, _ := key.(string)
				n.Content = append(n.Content, str(k))
			}
			c, err := jsonNode(dec)
			if err != nil {
				return nil, err
			}
			n.Content = append(n.Content, c)
		}
		_, err := dec.Token() // the closing delimiter
		return n, err
	case string:
		return lit(v), nil
	case json.Number:
		return &yaml.Node{Kind: yaml.ScalarNode, Value: v.String()}, nil
	case bool:
		return boolean(v), nil
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Value: "null"}, nil
}
