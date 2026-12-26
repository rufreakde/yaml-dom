package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Where an Element has to sit for an HTML5 parser to keep it as written. An
// Element not listed here is read inside a <div>.
var parserContext = map[string]string{
	"caption": "table", "colgroup": "table", "tbody": "table", "thead": "table", "tfoot": "table",
	"col": "colgroup", "tr": "tbody", "td": "tr", "th": "tr",
	"li": "ul", "dt": "dl", "dd": "dl", "option": "select", "optgroup": "select",
	"legend": "fieldset", "summary": "details", "figcaption": "figure", "rt": "ruby", "rp": "ruby",
	"source": "video", "track": "video", "area": "map",
}

var bodyRe = regexp.MustCompile(`(?s)<body[^>]*>(.*)</body>`)

// probeValue is a valid value for an attribute of the given declaration.
func probeValue(a AttrSpec) (yaml, want string, bare bool) {
	switch a.Type {
	case "boolean":
		return "true", "", true
	case "number":
		return "3", "3", false
	case "enum":
		return fmt.Sprintf("%q", a.Enum[0]), a.Enum[0], false
	}
	return "probe", "probe", false
}

// One test per Spec of the html5 package: a Component is built whose root is
// that Element with every attribute its Spec declares, and the page yamldom
// writes is read back with an HTML5 parser. The Element must come back as
// written: the same tag, every attribute under its HTML name with its value,
// and its text inside it. An attribute the parser drops, a tag it renames or
// content it moves elsewhere fails the test.
//
// This checks that what yamldom generates is well-formed HTML5 that a browser
// reads the way it was meant. It does not check the form of values, such as
// whether an href is a usable address.
func TestEveryHTML5SpecProducesHTML5(t *testing.T) {
	libs, err := standardLibrary()
	if err != nil {
		t.Fatal(err)
	}
	lib := libs["html5"]
	if len(lib.specs) < 110 {
		t.Fatalf("found only %d html5 Specs", len(lib.specs))
	}
	naming := &Project{}
	for _, name := range keys(lib.specs) {
		spec := lib.specs[name]
		t.Run(name, func(t *testing.T) {
			// html, head and body are the frame of every page: they are
			// checked on the page as a whole.
			if name == "html" || name == "head" || name == "body" {
				root := project(t, map[string]string{
					"components/c.comp.yaml": "$root:\n  p: probe\n",
					"index.yaml":             "$import:\n  c: components/c.comp.yaml\n$head:\n  lang: en\n  title: Probe\n$body:\n  class: probe\n  $content:\n    - c:\n",
				})
				if _, err := Build(root, false); err != nil {
					t.Fatalf("does not build:\n%v", err)
				}
				raw, _ := os.ReadFile(filepath.Join(root, "dist", "index.html"))
				doc, err := html.Parse(strings.NewReader(string(raw)))
				if err != nil {
					t.Fatal(err)
				}
				found := findElement(doc, name)
				if found == nil {
					t.Fatalf("the page has no <%s>:\n%s", name, raw)
				}
				if name == "html" && attrOf(found, "lang") != "en" {
					t.Errorf("<html> should carry lang=\"en\":\n%s", raw)
				}
				if name == "body" && attrOf(found, "class") != "probe" {
					t.Errorf("<body> should carry class=\"probe\":\n%s", raw)
				}
				if name == "head" && findElement(found, "title") == nil {
					t.Errorf("<head> should hold the <title>:\n%s", raw)
				}
				return
			}

			var comp strings.Builder
			fmt.Fprintf(&comp, "$root:\n  %s:\n    class: probe\n", name)
			type expect struct {
				name, value string
				bare        bool
			}
			want := []expect{{"class", "probe", false}}
			for _, key := range keys(spec.Attrs) {
				decl := spec.Attrs[key]
				yaml, value, bare := probeValue(decl)
				fmt.Fprintf(&comp, "    %s: %s\n", key, yaml)
				htmlName := decl.Name
				if htmlName == "" {
					htmlName = naming.htmlName(key)
				}
				want = append(want, expect{strings.ToLower(htmlName), value, bare})
			}
			text := !spec.Void && spec.allowsText()
			if text {
				comp.WriteString("    $content: probe text\n")
			}
			root := project(t, map[string]string{
				"components/c.comp.yaml": comp.String(),
				"index.yaml":             "$import:\n  c: components/c.comp.yaml\n$body:\n  - c:\n",
			})
			if _, err := Build(root, false); err != nil {
				t.Fatalf("a <%s> with every attribute of its Spec does not build:\n%v\n%s", spec.Tag, err, comp.String())
			}
			raw, _ := os.ReadFile(filepath.Join(root, "dist", "index.html"))
			m := bodyRe.FindStringSubmatch(string(raw))
			if m == nil {
				t.Fatalf("no <body> in the page:\n%s", raw)
			}
			written := m[1]

			context := parserContext[name]
			if context == "" {
				context = "div"
			}
			nodes, err := html.ParseFragment(strings.NewReader(written), &html.Node{Type: html.ElementNode, Data: context, DataAtom: atom.Lookup([]byte(context))})
			if err != nil {
				t.Fatal(err)
			}
			var elements []*html.Node
			for _, n := range nodes {
				if n.Type == html.ElementNode {
					elements = append(elements, n)
				} else if n.Type == html.TextNode && strings.TrimSpace(n.Data) != "" {
					t.Errorf("the parser found text outside the Element (%q): its content was moved out.\n%s", n.Data, written)
				}
			}
			if len(elements) != 1 {
				t.Fatalf("inside <%s>, an HTML5 parser reads %d Elements where one <%s> was written:\n%s", context, len(elements), spec.Tag, written)
			}
			el := elements[0]
			if el.Data != spec.Tag {
				t.Fatalf("written as <%s>, read back as <%s>:\n%s", spec.Tag, el.Data, written)
			}
			for _, w := range want {
				got, ok := lookupAttr(el, w.name)
				switch {
				case !ok:
					t.Errorf("the attribute %q is missing after parsing:\n%s", w.name, written)
				case got != w.value:
					t.Errorf("the attribute %q reads %q, want %q:\n%s", w.name, got, w.value, written)
				}
				if w.bare && !regexp.MustCompile(`\s`+regexp.QuoteMeta(w.name)+`[\s>]`).MatchString(written) {
					t.Errorf("the boolean attribute %q should be written bare, without a value:\n%s", w.name, written)
				}
			}
			if spec.Void {
				if el.FirstChild != nil || strings.Contains(written, "</"+spec.Tag+">") {
					t.Errorf("<%s> has no content and no closing tag:\n%s", spec.Tag, written)
				}
				return
			}
			if !strings.Contains(written, "</"+spec.Tag+">") {
				t.Errorf("<%s> must be closed:\n%s", spec.Tag, written)
			}
			if text && name != "template" && !strings.Contains(textOf(el), "probe text") {
				t.Errorf("the text written inside <%s> is not inside it after parsing:\n%s", spec.Tag, written)
			}
		})
	}
}

func findElement(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := findElement(c, tag); found != nil {
			return found
		}
	}
	return nil
}

func lookupAttr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		key := a.Key
		if a.Namespace != "" {
			key = a.Namespace + ":" + a.Key
		}
		if strings.EqualFold(key, name) {
			return a.Val, true
		}
	}
	return "", false
}

func attrOf(n *html.Node, name string) string {
	v, _ := lookupAttr(n, name)
	return v
}

func textOf(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}
