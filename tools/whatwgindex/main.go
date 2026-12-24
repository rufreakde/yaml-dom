// Command whatwgindex extracts the element and attribute tables from the index
// of the WHATWG HTML Living Standard and prints them as JSON. The result is
// checked in as internal/stdlib/html5/whatwg-index.json, and a test compares
// the html5 Specs with it.
//
//	go run ./tools/whatwgindex > internal/stdlib/html5/whatwg-index.json
//	go run ./tools/whatwgindex saved-indices.html > …
//
// The standard is © WHATWG, licensed CC BY 4.0. Only facts are taken from it:
// names, categories, and which attributes go where.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

const source = "https://html.spec.whatwg.org/multipage/indices.html"

type element struct {
	Name       string   `json:"name"`
	Categories []string `json:"categories"`
	Children   []string `json:"children"`
	Attributes []string `json:"attributes"`
}

type attribute struct {
	Name     string   `json:"name"`
	Elements []string `json:"elements"` // "*" stands for every HTML element
	Kind     string   `json:"kind"`     // boolean, enum, number or text
	Enum     []string `json:"enum,omitempty"`
	Value    string   `json:"value"` // the standard's wording
}

type index struct {
	Source     string      `json:"source"`
	Updated    string      `json:"updated"`
	Licence    string      `json:"licence"`
	Elements   []element   `json:"elements"`
	Attributes []attribute `json:"attributes"`
}

func main() {
	var in io.Reader
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		check(err)
		defer f.Close()
		in = f
	} else {
		resp, err := http.Get(source)
		check(err)
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			check(fmt.Errorf("%s: %s", source, resp.Status))
		}
		in = resp.Body
	}
	doc, err := html.Parse(in)
	check(err)

	out := index{Source: source, Licence: "Facts extracted from the HTML Living Standard, © WHATWG, CC BY 4.0"}
	walk(doc, func(n *html.Node) {
		switch {
		case n.Data == "span" && attr(n, "class") == "pubdate":
			out.Updated = clean(text(n))
		case n.Data == "table":
			switch caption := tableCaption(n); {
			case caption == "List of elements":
				out.Elements = elements(n)
			case strings.HasPrefix(caption, "List of attributes"):
				out.Attributes = attributes(n)
			}
		}
	})
	if len(out.Elements) < 100 || len(out.Attributes) < 150 {
		check(fmt.Errorf("the index page has changed shape: %d elements, %d attribute rows", len(out.Elements), len(out.Attributes)))
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	check(enc.Encode(out))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "whatwgindex:", err)
		os.Exit(1)
	}
}

func elements(table *html.Node) []element {
	var out []element
	for _, row := range rows(table) {
		cells := cellsOf(row)
		if len(cells) < 6 {
			continue
		}
		names := codes(cells[0]) // the h1–h6 row names six elements
		for _, name := range names {
			out = append(out, element{
				Name:       name,
				Categories: list(cells[2]),
				Children:   list(cells[4]),
				Attributes: without(codes(cells[5]), "globals"),
			})
		}
	}
	return out
}

var quoted = regexp.MustCompile(`"([^"]*)"`)

func attributes(table *html.Node) []attribute {
	var out []attribute
	for _, row := range rows(table) {
		cells := cellsOf(row)
		if len(cells) < 4 {
			continue
		}
		names := codes(cells[0])
		if len(names) == 0 {
			continue
		}
		a := attribute{Name: names[0], Elements: codes(cells[1]), Value: clean(text(cells[3]))}
		if strings.Contains(text(cells[1]), "HTML elements") {
			a.Elements = []string{"*"}
		}
		a.Kind, a.Enum = kindOf(a.Value)
		out = append(out, a)
	}
	return out
}

// kindOf reads the standard's "Value" wording. A value is an enum when it is
// nothing but a list of quoted keywords.
func kindOf(value string) (string, []string) {
	v := strings.ReplaceAll(value, "*", "")
	if strings.Contains(v, "Boolean attribute") {
		return "boolean", nil
	}
	// "Valid floating-point number greater than zero, or "any"" is not a number.
	plainNumber := strings.HasPrefix(v, "Valid integer") || strings.HasPrefix(v, "Valid non-negative integer") ||
		strings.HasPrefix(v, "Valid floating-point number")
	if plainNumber && !strings.Contains(v, " or ") && !strings.Contains(v, `"`) {
		return "number", nil
	}
	if m := quoted.FindAllStringSubmatch(v, -1); len(m) > 0 {
		rest := quoted.ReplaceAllString(v, "")
		for _, filler := range []string{";", ",", " or ", "the empty string", " "} {
			rest = strings.ReplaceAll(rest, filler, "")
		}
		if rest == "" || rest == "or" {
			var values []string
			for _, q := range m {
				values = append(values, q[1])
			}
			if strings.Contains(v, "the empty string") {
				values = append(values, "")
			}
			return "enum", values
		}
	}
	return "text", nil
}

// --- small HTML helpers

func walk(n *html.Node, visit func(*html.Node)) {
	if n.Type == html.ElementNode {
		visit(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, visit)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(text(c))
	}
	return sb.String()
}

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func tableCaption(table *html.Node) string {
	for c := table.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "caption" {
			return clean(text(c))
		}
	}
	return ""
}

func rows(table *html.Node) []*html.Node {
	var out []*html.Node
	for c := table.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "tbody" {
			for r := c.FirstChild; r != nil; r = r.NextSibling {
				if r.Type == html.ElementNode && r.Data == "tr" {
					out = append(out, r)
				}
			}
		}
	}
	return out
}

func cellsOf(row *html.Node) []*html.Node {
	var out []*html.Node
	for c := row.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.Data == "th" || c.Data == "td") {
			out = append(out, c)
		}
	}
	return out
}

// codes is the text of every <code> in a cell.
func codes(cell *html.Node) []string {
	var out []string
	walk(cell, func(n *html.Node) {
		if n.Data == "code" {
			out = append(out, clean(text(n)))
		}
	})
	return out
}

// list splits a cell such as "flow; phrasing*; interactive" into its items,
// without the footnote marks.
func list(cell *html.Node) []string {
	var out []string
	for _, item := range strings.Split(text(cell), ";") {
		item = strings.TrimRight(clean(item), "*†")
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func without(items []string, drop string) []string {
	var out []string
	for _, it := range items {
		if it != drop {
			out = append(out, it)
		}
	}
	return out
}
