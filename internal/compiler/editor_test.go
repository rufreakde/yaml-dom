package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// editorProject is a small Project with a loop, a Component with Inputs and a
// Slot, and State.
var editorProject = map[string]string{
	"index.yaml": `$import:
  card: components/card.comp.yaml
  products: data/products.data.yaml
$state:
  siteName: Fjord Goods
$head:
  title: ${state.siteName}
$body:
  - $each: product in ${products}
    $key: product.id
    $content:
      - card:
          title: "${product.name} from ${product.brand}"
          kind: loud
          $slots:
            body:
              - card:
                  title: Inner
`,
	"components/card.comp.yaml": `$inputs:
  title: string
  kind: { enum: [calm, loud], default: calm }
$root:
  article:
    class: card
    $content:
      - h2: ${title}
      - $slot: body
`,
	"data/products.data.yaml": `- id: stool
  name: Oak Stool
  brand: Fjord
  apiKey: abc123
- id: mug
  name: Clay Mug
  brand: Fjord
`,
}

func analyzed(t *testing.T, files map[string]string) (*Analysis, string) {
	t.Helper()
	root := project(t, files)
	return Analyze(root, nil), root
}

// at finds the cursor: the position just after the first occurrence of marker
// in the file's text.
func cursor(t *testing.T, text, marker string) ([]string, int, int) {
	t.Helper()
	i := strings.Index(text, marker)
	if i < 0 {
		t.Fatalf("marker %q not in text", marker)
	}
	before := text[:i+len(marker)]
	line := strings.Count(before, "\n")
	col := len([]rune(before[strings.LastIndex(before, "\n")+1:]))
	return strings.Split(text, "\n"), line, col
}

func labels(items []Item) string {
	var out []string
	for _, it := range items {
		out = append(out, it.Label)
	}
	return strings.Join(out, " ")
}

func TestAnalyzeWritesNothingAndSeesUnsavedText(t *testing.T) {
	a, root := analyzed(t, editorProject)
	// The data holds an apiKey, but nothing publishes it.
	if n, w := a.Problems.Count(); n != 0 || w != 0 {
		t.Fatalf("a clean Project should have no Problems:\n%v", a.Problems)
	}
	if _, err := os.Stat(filepath.Join(root, "dist")); err == nil {
		t.Error("checking for an editor must not write dist")
	}
	index := filepath.Join(root, "index.yaml")
	broken := strings.Replace(editorProject["index.yaml"], "title: Inner", "titel: Inner", 1)
	a = Analyze(root, func(p string) ([]byte, bool) {
		if pathKey(p) == pathKey(index) {
			return []byte(broken), true
		}
		return nil, false
	})
	if len(a.Problems) != 1 || a.Problems[0].ID != "unknown-input" || !a.Problems[0].HasReplace || a.Problems[0].Replace != "title" {
		t.Fatalf("the unsaved typo should be the one Problem, with its fix:\n%v", a.Problems)
	}
}

func TestComplete(t *testing.T) {
	a, root := analyzed(t, editorProject)
	index, card := filepath.Join(root, "index.yaml"), filepath.Join(root, "components", "card.comp.yaml")
	cases := []struct {
		name, file, text, marker string
		want, not                []string
	}{
		{"top of an Index", index, "$import:\n  card: components/card.comp.yaml\n$", "\n$",
			[]string{"$body", "$head", "$state"}, []string{"$import", "$root"}},
		{"use names", index, editorProject["index.yaml"] + "  - ", "\n  - ",
			[]string{"card", "$if", "$each"}, []string{"div", "products"}},
		{"inputs of a use", index, "$body:\n  - card:\n      ", "card:\n      ",
			[]string{"title", "kind", "$slots", "$id"}, []string{"$content"}},
		{"inputs already given are left out", index, "$body:\n  - card:\n      title: A\n      ", "A\n      ",
			[]string{"kind"}, []string{"title"}},
		{"enum value of an input", index, "$body:\n  - card:\n      kind: ", "kind: ",
			[]string{"calm", "loud"}, nil},
		{"slot names", index, "$body:\n  - card:\n      $slots:\n        ", "$slots:\n        ",
			[]string{"body"}, nil},
		{"names in an expression", index, strings.Replace(editorProject["index.yaml"], "${product.name}", "${", 1), "title: \"${",
			[]string{"product", "products", "state"}, []string{"card"}},
		{"fields of a loop item", index, strings.Replace(editorProject["index.yaml"], "${product.name}", "${product.", 1), "${product.",
			[]string{"name", "brand", "id", "apiKey"}, []string{"siteName"}},
		{"state entries", index, "$head:\n  title: ${state.", "${state.", []string{"siteName"}, nil},
		{"import paths", index, "$import:\n  x: ", "x: ",
			[]string{"components/card.comp.yaml", "data/products.data.yaml"}, nil},
		{"elements in a Component", card, "$root:\n  article:\n    $content:\n      - ", "$content:\n      - ",
			[]string{"div", "h2", "span", "$slot", "$if"}, []string{"card"}},
		{"attributes of an Element", card, "$root:\n  article:\n    ", "article:\n    ",
			[]string{"class", "id", "hidden", "$content"}, []string{"href"}},
		{"keys beside $each", index, "$body:\n  - $each: p in ${products}\n    ", "${products}\n    ",
			[]string{"$key", "$content"}, []string{"card"}},
		{"input types", card, "$inputs:\n  size: ", "size: ", []string{"string", "number", "boolean"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lines, line, col := cursor(t, c.text, c.marker)
			got := " " + labels(a.Complete(c.file, lines, line, col)) + " "
			for _, w := range c.want {
				if !strings.Contains(got, " "+w+" ") {
					t.Errorf("want %q among:%s", w, got)
				}
			}
			for _, n := range c.not {
				if strings.Contains(got, " "+n+" ") {
					t.Errorf("%q should not be offered:%s", n, got)
				}
			}
		})
	}

	// A completion shows a sample value, and masks a credential.
	lines, line, col := cursor(t, strings.Replace(editorProject["index.yaml"], "${product.name}", "${product.", 1), "${product.")
	for _, it := range a.Complete(index, lines, line, col) {
		switch it.Label {
		case "name":
			if it.Detail != `"Oak Stool"` {
				t.Errorf("name should show its sample, got %q", it.Detail)
			}
		case "apiKey":
			if it.Detail != "******" {
				t.Errorf("a credential must be masked, got %q", it.Detail)
			}
		}
	}
	// Typing narrows the list and replaces from the start of the word.
	lines, line, col = cursor(t, "$body:\n  - card:\n      ti", "      ti")
	items := a.Complete(index, lines, line, col)
	if labels(items) != "title" || items[0].Start != 6 || items[0].Insert != "title:" {
		t.Errorf("typing ti should leave title, replacing from column 6: %+v", items)
	}
}

func TestHover(t *testing.T) {
	a, root := analyzed(t, editorProject)
	index, card := filepath.Join(root, "index.yaml"), filepath.Join(root, "components", "card.comp.yaml")
	hover := func(file, text, marker string) string {
		t.Helper()
		lines, line, col := cursor(t, text, marker)
		info := a.Hover(file, lines, line, col-1)
		if info == nil {
			return ""
		}
		return info.Text
	}
	text := editorProject["index.yaml"]
	got := hover(index, text, "${product.name")
	for _, want := range []string{`"Oak Stool"`, "item 1 of 2", `"Clay Mug"`, `the whole value: "Oak Stool from Fjord"`, "$each: product in ${products}"} {
		if !strings.Contains(got, want) {
			t.Errorf("hover on product.name lacks %q:\n%s", want, got)
		}
	}
	if got := hover(index, text, "${state.siteName"); !strings.Contains(got, `"Fjord Goods"`) {
		t.Errorf("hover on a State entry should show its value:\n%s", got)
	}
	if got := hover(index, text, "      - card"); !strings.Contains(got, "components/card.comp.yaml") || !strings.Contains(got, "`title`: string, required") || !strings.Contains(got, "Slots: `body`") {
		t.Errorf("hover on a use should describe the Component:\n%s", got)
	}
	if got := hover(index, text, "          kind"); !strings.Contains(got, "calm | loud, default \"calm\"") {
		t.Errorf("hover on an Input should show its type and default:\n%s", got)
	}
	// Inside the Component an Input has no value of its own: show how it is used.
	got = hover(card, editorProject["components/card.comp.yaml"], "h2: ${title")
	if !strings.Contains(got, "string, required") || !strings.Contains(got, `used as "Oak Stool from Fjord" in index.yaml:13`) {
		t.Errorf("hover on an Input inside its Component should show uses:\n%s", got)
	}
	if got := hover(card, editorProject["components/card.comp.yaml"], "    class"); !strings.Contains(got, "Attribute `class` of `<article>`") {
		t.Errorf("hover on an attribute:\n%s", got)
	}
	masked := strings.Replace(text, "${product.brand}", "${product.apiKey}", 1)
	if got := hover(index, masked, "${product.apiKey"); strings.Contains(got, "abc123") || !strings.Contains(got, "******") {
		t.Errorf("a credential must be masked on hover:\n%s", got)
	}
}

func TestDefinition(t *testing.T) {
	a, root := analyzed(t, editorProject)
	index, card := filepath.Join(root, "index.yaml"), filepath.Join(root, "components", "card.comp.yaml")
	text := editorProject["index.yaml"]
	def := func(marker string) *Location {
		t.Helper()
		lines, line, col := cursor(t, text, marker)
		return a.Definition(index, lines, line, col-1)
	}
	if loc := def("      - card"); loc == nil || pathKey(loc.Path) != pathKey(card) {
		t.Errorf("a use should lead to its Component, got %+v", loc)
	}
	if loc := def("          kind"); loc == nil || pathKey(loc.Path) != pathKey(card) || loc.Line != 2 || loc.Col != 2 {
		t.Errorf("an Input should lead to its declaration, got %+v", loc)
	}
	if loc := def("            body"); loc == nil || pathKey(loc.Path) != pathKey(card) || loc.Line != 8 {
		t.Errorf("a Slot fill should lead to the $slot line, got %+v", loc)
	}
	if loc := def("card: components/card"); loc == nil || pathKey(loc.Path) != pathKey(card) {
		t.Errorf("an import path should lead to the file, got %+v", loc)
	}
	if loc := def("${product.name"); loc == nil || pathKey(loc.Path) != pathKey(index) || loc.Line != 8 {
		t.Errorf("a loop variable should lead to its $each, got %+v", loc)
	}
	if loc := def("title: ${state.siteName"); loc == nil || loc.Line != 4 {
		t.Errorf("a State entry should lead to $state in the Index, got %+v", loc)
	}
	if loc := def("in ${products"); loc == nil || loc.Line != 2 {
		t.Errorf("an imported name should lead to its import line, got %+v", loc)
	}
}
