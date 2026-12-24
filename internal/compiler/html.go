package compiler

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// Node is a piece of generated HTML.
type Node interface{ render(b *strings.Builder) }

type Attr struct {
	Name, Value string
	Bare        bool
}

type Element struct {
	Tag      string
	Attrs    []Attr
	Children []Node
	spec     *Spec
	src      *yaml.Node // where the Element is written, for messages
}

type Text string

type Comment string

// Void elements the compiler writes itself in <head>, without going through a Spec.
var voidTags = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

var rawTextTags = map[string]bool{"script": true, "style": true}

var textEsc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func (t Text) render(b *strings.Builder) { b.WriteString(textEsc.Replace(string(t))) }

func (c Comment) render(b *strings.Builder) {
	b.WriteString("<!--" + string(c) + "-->")
}

func (e *Element) attr(name string) (string, bool) {
	for _, a := range e.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

func (e *Element) render(b *strings.Builder) {
	b.WriteString("<" + e.Tag)
	for _, a := range e.Attrs {
		b.WriteString(" " + a.Name)
		if a.Bare {
			continue
		}
		v := strings.ReplaceAll(a.Value, "&", "&amp;")
		if strings.Contains(v, `"`) && !strings.Contains(v, "'") {
			b.WriteString("='" + v + "'")
		} else {
			b.WriteString(`="` + strings.ReplaceAll(v, `"`, "&quot;") + `"`)
		}
	}
	b.WriteString(">")
	if voidTags[e.Tag] || (e.spec != nil && e.spec.Void) {
		return
	}
	// The HTML parser drops a newline that directly follows <pre> or <textarea>,
	// so one that is meant to be there is written twice.
	if first, ok := firstText(e); ok && (e.Tag == "pre" || e.Tag == "textarea") && strings.HasPrefix(first, "\n") {
		b.WriteString("\n")
	}
	for _, c := range e.Children {
		if t, ok := c.(Text); ok && rawTextTags[e.Tag] {
			b.WriteString(string(t))
			continue
		}
		c.render(b)
	}
	b.WriteString("</" + e.Tag + ">")
}

func firstText(e *Element) (string, bool) {
	if len(e.Children) == 0 {
		return "", false
	}
	t, ok := e.Children[0].(Text)
	return string(t), ok
}

func renderAll(nodes []Node) string {
	var b strings.Builder
	for _, n := range nodes {
		n.render(&b)
	}
	return b.String()
}
