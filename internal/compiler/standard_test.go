package compiler

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/rufreakde/yaml-dom/internal/stdlib"
)

// The html5 Specs are checked against the index of the WHATWG HTML Living
// Standard, extracted by tools/whatwgindex into whatwg-index.json. When the
// standard changes, regenerate that file and this test says what to update.

type standardIndex struct {
	Updated  string `json:"updated"`
	Elements []struct {
		Name       string   `json:"name"`
		Categories []string `json:"categories"`
		Children   []string `json:"children"`
		Attributes []string `json:"attributes"`
	} `json:"elements"`
	Attributes []struct {
		Name     string   `json:"name"`
		Elements []string `json:"elements"`
		Kind     string   `json:"kind"`
		Enum     []string `json:"enum"`
	} `json:"attributes"`
}

// Attributes the Specs accept although the HTML index does not list them.
var beyondTheIndex = map[string][]string{
	"meta": {"property"},                    // RDFa and Open Graph, in universal use
	"*":    {"role", "part", "exportparts"}, // ARIA and CSS Shadow Parts
}

// Content models the index states too briefly to follow literally.
var contentKeptByHand = map[string]string{
	"div":      "the index says flow; inside dl a div holds dt and dd",
	"map":      "transparent already allows area",
	"noscript": "the index says it varies",
	"template": "the index says empty, because the content lives in the template contents; authors still write it inline",
}

var ourCategories = []string{"metadata", "flow", "sectioning", "heading", "phrasing", "embedded", "interactive"}

var hyphenLetter = regexp.MustCompile(`-([a-z])`)

func camelKey(name string) string {
	return hyphenLetter.ReplaceAllStringFunc(name, func(m string) string { return strings.ToUpper(m[1:]) })
}

func sortedSet(items []string) string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		if it != "" && !seen[it] {
			seen[it] = true
			out = append(out, it)
		}
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// contentOf turns the index's Children cell into a $content list, or reports
// false when it cannot be derived ("varies").
func contentOf(children []string) ([]string, bool) {
	var out []string
	for _, c := range children {
		switch c {
		case "flow", "phrasing", "transparent", "text":
			out = append(out, c)
		case "empty":
			out = append(out, "none")
		case "script-supporting elements":
			out = append(out, "script", "template")
		case "heading content":
			out = append(out, "h1", "h2", "h3", "h4", "h5", "h6", "hgroup")
		case "metadata content":
			out = append(out, "metadata")
		case "one img":
			out = append(out, "img")
		case "script, data, or script documentation":
			out = append(out, "text")
		default:
			if !regexp.MustCompile(`^[a-z][a-z0-9]*$`).MatchString(c) {
				return nil, false
			}
			out = append(out, c)
		}
	}
	return out, true
}

func TestHTML5SpecsMatchTheStandard(t *testing.T) {
	raw, err := fs.ReadFile(stdlib.FS, "html5/whatwg-index.json")
	if err != nil {
		t.Fatal(err)
	}
	var idx standardIndex
	if err := json.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	libs, err := standardLibrary()
	if err != nil {
		t.Fatal(err)
	}
	lib := libs["html5"]
	t.Logf("checked against the HTML Living Standard as of %s", idx.Updated)

	type row struct {
		kind string
		enum []string
	}
	rows := map[string]map[string]row{} // element (or "*") → attribute → declaration
	for _, a := range idx.Attributes {
		for _, el := range a.Elements {
			if rows[el] == nil {
				rows[el] = map[string]row{}
			}
			rows[el][a.Name] = row{a.Kind, a.Enum}
		}
	}
	checkAttr := func(where, name string, got AttrSpec, ok bool, want row, known bool) {
		t.Helper()
		if !ok {
			t.Errorf("%s: missing attribute %q", where, name)
			return
		}
		if !known || got.Type == "any" {
			return
		}
		switch want.kind {
		case "boolean", "number":
			if got.Type != want.kind {
				t.Errorf("%s: %q is %s in the standard, %s here", where, name, want.kind, got.Type)
			}
		case "enum":
			if got.Type != "enum" || sortedSet(got.Enum) != sortedSet(want.enum) {
				t.Errorf("%s: %q should be the enum [%s], here %s [%s]", where, name, sortedSet(want.enum), got.Type, sortedSet(got.Enum))
			}
		}
	}

	inStandard := map[string]bool{}
	for _, e := range idx.Elements {
		if e.Name == "svg" || e.Name == "math" {
			continue // their own packages
		}
		inStandard[e.Name] = true
		spec := lib.specs[e.Name]
		if spec == nil {
			t.Errorf("<%s> is in the standard and has no Spec", e.Name)
			continue
		}

		var want []string
		for _, c := range ourCategories {
			for _, sc := range e.Categories {
				if c == sc {
					want = append(want, c)
				}
			}
		}
		var got []string
		for c := range spec.Categories {
			got = append(got, c)
		}
		if sortedSet(got) != sortedSet(want) {
			t.Errorf("<%s>: categories [%s], the standard says [%s]", e.Name, sortedSet(got), sortedSet(want))
		}

		if content, ok := contentOf(e.Children); ok && contentKeptByHand[e.Name] == "" {
			if sortedSet(spec.Content) != sortedSet(content) {
				t.Errorf("<%s>: $content [%s], the standard says [%s]", e.Name, sortedSet(spec.Content), sortedSet(content))
			}
		}

		// The element table and the attribute table do not always agree; an
		// attribute named by either belongs to the element.
		listed := map[string]bool{}
		for _, a := range e.Attributes {
			listed[a] = true
		}
		for a := range rows[e.Name] {
			listed[a] = true
		}
		expected := map[string]bool{}
		for a := range listed {
			key := camelKey(a)
			expected[key] = true
			got, ok := spec.Attrs[key]
			want, known := rows[e.Name][a]
			checkAttr("<"+e.Name+">", key, got, ok, want, known)
		}
		for _, extra := range beyondTheIndex[e.Name] {
			expected[extra] = true
		}
		for key := range spec.Attrs {
			if !expected[key] {
				t.Errorf("<%s>: attribute %q is not in the standard", e.Name, key)
			}
		}
	}
	for name := range lib.specs {
		if !inStandard[name] {
			t.Errorf("<%s> has a Spec and is not in the standard", name)
		}
	}

	expected := map[string]bool{}
	for a, want := range rows["*"] {
		key := camelKey(a)
		expected[key] = true
		got, ok := lib.globals[key]
		checkAttr("globals", key, got, ok, want, true)
	}
	for _, extra := range beyondTheIndex["*"] {
		expected[extra] = true
	}
	for key := range lib.globals {
		if !expected[key] {
			t.Errorf("globals: attribute %q is not in the standard", key)
		}
	}
}
