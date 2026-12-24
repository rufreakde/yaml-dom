package importer

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"gopkg.in/yaml.v3"
)

// head builds the $head map and collects the text of hand-written <style>
// elements, which yamldom cannot attach to the Document.
func (im *importer) head(root, head *html.Node) (*yaml.Node, []string) {
	var title, charset, base *string
	var metas []*html.Node
	links, scripts, tokens, fonts := sequence(), sequence(), mapping(), sequence()
	var css []string
	reset := false

	var nodes []*html.Node
	if head != nil {
		nodes = children(head)
		if len(head.Attr) > 0 {
			im.warn("attributes of <head> were dropped")
		}
	}
	for _, n := range nodes {
		if n.Type == html.CommentNode {
			if !strings.HasPrefix(n.Data, "yd") {
				im.warn("comments in <head> were dropped")
			}
			continue
		}
		if n.Type != html.ElementNode {
			continue
		}
		_, gen := attr(n, "data-yd-gen")
		if n.DataAtom == atom.Style {
			if gen && strings.HasPrefix(textOf(n), "*,*::before") {
				reset = true
			} else if gen && strings.HasPrefix(textOf(n), "@font-face{") {
				parseFonts(fonts, textOf(n))
			} else if gen {
				parseTokens(tokens, textOf(n))
			} else {
				css = append(css, textOf(n))
			}
			continue
		}
		if gen {
			continue
		}
		switch n.DataAtom {
		case atom.Title:
			v := strings.Trim(collapse(textOf(n)), " ")
			if title == nil {
				title = &v
			}
		case atom.Meta:
			if v, ok := attr(n, "charset"); ok && len(n.Attr) == 1 && charset == nil {
				charset = &v
				if !strings.EqualFold(v, "utf-8") {
					im.warn("charset %q is declared, but the file was read as UTF-8", v)
				}
				continue
			}
			metas = append(metas, n)
		case atom.Base:
			if v, ok := attr(n, "href"); ok && base == nil {
				base = &v
			}
			if len(n.Attr) != 1 {
				im.warn("<base> keeps only its href")
			}
		case atom.Link:
			// The compiler rejects any rel containing "stylesheet".
			if rel, _ := attr(n, "rel"); strings.Contains(strings.ToLower(rel), "stylesheet") {
				href, _ := attr(n, "href")
				im.warn("stylesheet link %q dropped: yamldom has no global styles", href)
				continue
			}
			links.Content = append(links.Content, im.headElement(n))
		case atom.Script:
			m := im.headElement(n)
			if t := textOf(n); t != "" {
				add(m, "$content", lit(t))
			}
			scripts.Content = append(scripts.Content, m)
		default:
			im.warn("<%s> in <head> cannot be represented and was dropped", n.Data)
		}
	}

	out := mapping()
	scalar := func(key string, v *string) {
		if v != nil {
			add(out, key, lit(*v))
		}
	}
	scalar("title", title)
	for _, key := range []string{"lang", "dir"} {
		if v, ok := attr(root, key); ok && v != "" {
			add(out, key, lit(v))
		}
	}
	for _, a := range root.Attr {
		if a.Key != "lang" && a.Key != "dir" {
			im.warn("attribute %q of <html> was dropped: only lang and dir are supported", a.Key)
		}
	}
	scalar("charset", charset)
	if len(metas) > 0 {
		add(out, "meta", im.meta(metas))
	}
	scalar("base", base)
	if len(links.Content) > 0 {
		add(out, "link", links)
	}
	if len(scripts.Content) > 0 {
		add(out, "script", scripts)
	}
	if reset {
		add(out, "reset", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	}
	if len(fonts.Content) > 0 {
		add(out, "fonts", fonts)
	}
	if len(tokens.Content) > 0 {
		add(out, "tokens", tokens)
	}
	return out, css
}

// headElement is the attribute map of a $head entry.
func (im *importer) headElement(n *html.Node) *yaml.Node {
	s, _ := im.spec(n.Data, n.Data)
	m, _ := im.attributes(s, n.Attr, false)
	return m
}

// meta is a name → content map when every entry fits one, otherwise a list of
// attribute maps.
func (im *importer) meta(metas []*html.Node) *yaml.Node {
	short := mapping()
	seen := map[string]bool{}
	for _, n := range metas {
		name, hasName := attr(n, "name")
		content, hasContent := attr(n, "content")
		if len(n.Attr) != 2 || !hasName || !hasContent || seen[name] {
			list := sequence()
			for _, n := range metas {
				list.Content = append(list.Content, im.headElement(n))
			}
			return list
		}
		seen[name] = true
		add(short, name, lit(content))
	}
	return short
}

var fontURL = regexp.MustCompile(`url\("([^"]*)"\)`)

// parseFonts reads the compiler's "@font-face{font-family:"X";src:url("…") …;…}"
// rules back into fonts entries, one map per rule, keys in the order written.
func parseFonts(list *yaml.Node, css string) {
	css = strings.TrimSuffix(strings.TrimPrefix(css, "@font-face{"), "}")
	for _, rule := range strings.Split(css, "}@font-face{") {
		entry := mapping()
		for _, decl := range strings.Split(rule, ";") {
			name, value, ok := strings.Cut(decl, ":")
			if !ok {
				continue
			}
			switch name {
			case "font-family":
				add(entry, "fontFamily", str(strings.Trim(value, `"`)))
			case "src":
				files := sequence()
				for _, m := range fontURL.FindAllStringSubmatch(value, -1) {
					files.Content = append(files.Content, str(m[1]))
				}
				if len(files.Content) == 1 {
					add(entry, "src", files.Content[0])
				} else {
					add(entry, "src", files)
				}
			default:
				key, _ := camel(name)
				add(entry, key, str(value))
			}
		}
		list.Content = append(list.Content, entry)
	}
}

// parseTokens reads the compiler's ":root{--a-b:value;…}". The compiler writes
// token values without interpolating them, so they are not escaped.
func parseTokens(m *yaml.Node, css string) {
	body, ok := strings.CutPrefix(css, ":root{")
	body, closed := strings.CutSuffix(body, "}")
	body, dashed := strings.CutPrefix(body, "--")
	if !ok || !closed || !dashed {
		return
	}
	for _, decl := range strings.Split(body, ";--") {
		if name, value, ok := strings.Cut(decl, ":"); ok {
			key, _ := camel(name)
			add(m, key, str(value))
		}
	}
}
