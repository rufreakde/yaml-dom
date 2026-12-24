package importer

import (
	"bytes"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

func mapping() *yaml.Node  { return &yaml.Node{Kind: yaml.MappingNode} }
func sequence() *yaml.Node { return &yaml.Node{Kind: yaml.SequenceNode} }

func boolean(v bool) *yaml.Node {
	n := &yaml.Node{}
	n.Kind, n.Value = yaml.ScalarNode, "false"
	if v {
		n.Value = "true"
	}
	return n
}

// str is a string scalar, quoted by the encoder only when YAML requires it.
// Multi-line text becomes a block string where that is lossless.
func str(s string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
	switch {
	case strings.ContainsAny(s, "\t\r\u0085\u2028\u2029\uFEFF"):
		n.Style = yaml.DoubleQuotedStyle
	case strings.Contains(s, "\n"):
		n.Style = yaml.DoubleQuotedStyle
		if blockSafe(s) {
			n.Style = yaml.LiteralStyle
		}
	}
	return n
}

func blockSafe(s string) bool {
	return s[0] != ' ' && s[0] != '\n' && !strings.HasSuffix(s, "\n\n") &&
		!strings.Contains(s, " \n") && !strings.HasSuffix(s, " ")
}

// lit is a string the compiler interpolates, so a literal ${ is written $${.
func lit(s string) *yaml.Node { return str(escape(s)) }

func escape(s string) string { return strings.ReplaceAll(s, "${", "$${") }

func add(m *yaml.Node, key string, v *yaml.Node) {
	m.Content = append(m.Content, str(key), v)
}

func single(key string, v *yaml.Node) *yaml.Node {
	m := mapping()
	add(m, key, v)
	return m
}

func encode(n *yaml.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// kebab mirrors the compiler's mapping from a yamldom name to its HTML spelling.
func kebab(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// camel turns an HTML name into a yamldom name. A name camelCase cannot express
// is kept as written; ok is false when the compiler would still change it.
func camel(name string) (out string, ok bool) {
	parts := strings.Split(name, "-")
	for i := 1; i < len(parts); i++ {
		if p := parts[i]; p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if c := strings.Join(parts, ""); kebab(c) == name {
		return c, true
	}
	return name, kebab(name) == name
}

func (im *importer) name(htmlName string) string {
	n, ok := camel(htmlName)
	if !ok {
		im.warn("name %q cannot be written in yamldom: SVG and MathML are not supported yet", htmlName)
	}
	return n
}

var booleanAttrs = map[string]bool{}

func init() {
	for _, a := range strings.Fields("disabled checked required readonly multiple selected autofocus async defer " +
		"nomodule controls autoplay loop muted playsinline open reversed ismap novalidate formnovalidate " +
		"default allowfullscreen hidden inert itemscope") {
		booleanAttrs[a] = true
	}
}
