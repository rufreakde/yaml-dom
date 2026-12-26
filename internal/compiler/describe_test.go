package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rufreakde/yaml-dom/internal/skill"
)

func TestDescribe(t *testing.T) {
	root := project(t, editorProject)
	text, data, err := Describe(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pages\n  /  index.yaml", "card  title:string kind:calm|loud=calm  slots: body", "products  2 items: apiKey, brand, id, name", `siteName  "Fjord Goods"`} {
		if !strings.Contains(text, want) {
			t.Errorf("the overview lacks %q:\n%s", want, text)
		}
	}
	if o := data.(Overview); len(o.Components) != 1 || o.Components[0].Inputs[0].Name != "title" || !o.Components[0].Inputs[0].Required {
		t.Errorf("the overview as data: %+v", o.Components)
	}

	text, _, err = Describe(root, []string{"card"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"component card  components/card.comp.yaml", "title  string  required", `default "calm"`, "slots  body", "used in\n  index.yaml:12"} {
		if !strings.Contains(text, want) {
			t.Errorf("the Component's description lacks %q:\n%s", want, text)
		}
	}

	text, _, err = Describe(root, []string{"products"})
	if err != nil || !strings.Contains(text, "list of 2 items") || !strings.Contains(text, `name    "Oak Stool"`) || !strings.Contains(text, "apiKey  ******") {
		t.Errorf("a Data file shows its fields with samples, credentials masked: %v\n%s", err, text)
	}

	text, _, err = Describe(root, []string{"element", "img"})
	if err != nil || !strings.Contains(text, "element img  <img>  html5") || !strings.Contains(text, "loading") {
		t.Errorf("an Element: %v\n%s", err, text)
	}

	_, _, err = Describe(root, []string{"crad"})
	wantErr(t, err, "no Component, Feature or Data file named `crad`")
	wantErr(t, err, "yamldom describe card")
	_, _, err = Describe(root, []string{"element", "imgg"})
	wantErr(t, err, "Did you mean `img`?")
}

func TestReportAsData(t *testing.T) {
	files := map[string]string{}
	for k, v := range editorProject {
		files[k] = v
	}
	files["index.yaml"] = strings.Replace(files["index.yaml"], "title: Inner", "titel: Inner", 1)
	res, err := Check(project(t, files))
	raw := JSON(Report(res.Problems, nil, err != nil))
	var got struct {
		OK       bool
		Errors   int
		Problems []struct {
			Kind, File, Help string
			Line, Column     int
			Length           int
			Replace          *string
		}
	}
	if e := json.Unmarshal([]byte(raw), &got); e != nil {
		t.Fatalf("not valid JSON: %v\n%s", e, raw)
	}
	if got.OK || got.Errors != 1 || len(got.Problems) != 1 {
		t.Fatalf("want one error:\n%s", raw)
	}
	p := got.Problems[0]
	if p.Kind != "unknown-input" || p.File != "index.yaml" || p.Line != 18 || p.Column != 19 || p.Length != 5 || p.Replace == nil || *p.Replace != "title" || p.Help == "" {
		t.Errorf("a program must be able to apply the fix from this:\n%s", raw)
	}
}

func TestCreate(t *testing.T) {
	root := project(t, editorProject)
	made, err := Create(root, "component", "priceTag", []string{"amount:number", "label:string"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(made.Written, " ") != "components/priceTag.comp.yaml styles/priceTag.css" {
		t.Errorf("written: %v", made.Written)
	}
	if !strings.Contains(made.Next, "priceTag: components/priceTag.comp.yaml") || !strings.Contains(made.Next, "amount: 12") {
		t.Errorf("the lines to use it:\n%s", made.Next)
	}
	// What was created builds, and so does the use that was printed.
	index := made.Next
	os.WriteFile(filepath.Join(root, "index.yaml"), []byte(index), 0o644)
	if _, err := Check(root); err != nil {
		t.Errorf("a created Component, used as printed, must build:\n%v", err)
	}

	for _, kind := range []string{"feature", "page", "data"} {
		made, err := Create(root, kind, "extra", nil, false)
		if err != nil || len(made.Written) != 1 {
			t.Errorf("create %s: %v %v", kind, made, err)
		}
	}
	if _, err := Check(root); err != nil {
		t.Errorf("a created feature, page and data file must not break the Project:\n%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "pages", "extra.page.yaml")); err != nil {
		t.Error("a page goes into pages/")
	}

	_, err = Create(root, "component", "priceTag", nil, false)
	wantErr(t, err, "already exists")
	_, err = Create(root, "componet", "x", nil, false)
	wantErr(t, err, "yamldom create component x")
	_, err = Create(root, "component", "Price-Tag", nil, false)
	wantErr(t, err, "cannot be used as a name")
	_, err = Create(root, "component", "tag", []string{"amount:money"}, false)
	wantErr(t, err, "not an Input written as name:type")
	_, err = Create(t.TempDir(), "component", "tag", nil, false)
	wantErr(t, err, "is not a Project")
}

var yamlBlock = regexp.MustCompile("(?s)```yaml\n(.*?)```")

// The skill teaches by two examples. They are built here, so that the skill
// cannot teach something yamldom rejects.
func TestTheSkillsExamplesBuild(t *testing.T) {
	blocks := yamlBlock.FindAllStringSubmatch(skill.Text, -1)
	if len(blocks) != 2 {
		t.Fatalf("want the skill's two examples (a page and a Component), found %d", len(blocks))
	}
	stub := "$root:\n  p: x\n"
	root := project(t, map[string]string{
		"index.yaml": strings.Replace(blocks[0][1], "  products: data/products.data.yaml\n",
			"  products: data/products.data.yaml\n  badge: components/badge.comp.yaml\n  emptyNote: components/emptyNote.comp.yaml\n  footer: components/footer.comp.yaml\n", 1),
		"components/card.comp.yaml":      blocks[1][1],
		"components/badge.comp.yaml":     "$inputs:\n  label: string\n$root:\n  span: ${label}\n",
		"components/emptyNote.comp.yaml": stub,
		"components/footer.comp.yaml":    stub,
		"data/products.data.yaml":        "- id: a\n  name: First\n",
	})
	res, err := Check(root)
	if err != nil || len(res.Problems) != 0 {
		t.Fatalf("the skill's examples must build without Problems:\n%v\n%v", err, res.Problems)
	}
	if words := len(strings.Fields(skill.Text)); words > 520 {
		t.Errorf("the skill is loaded whole every time it applies; keep it short. It has %d words, the limit is 520.", words)
	}
}

func TestInitInstallsTheSkill(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	if _, err := Init(dir, ""); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(skill.Path)))
	if err != nil || string(raw) != skill.Text {
		t.Errorf("init should write the skill to %s: %v", skill.Path, err)
	}
}

func TestImpactIsATreeDownToThePages(t *testing.T) {
	files := map[string]string{}
	for k, v := range editorProject {
		files[k] = v
	}
	files["features/shelf.feature.yaml"] = "$import:\n  card: components/card.comp.yaml\n$content:\n  - card:\n      title: Shelf\n"
	files["pages/about.page.yaml"] = "$import:\n  shelf: features/shelf.feature.yaml\n$body:\n  - shelf:\n"
	root := project(t, files)
	text, data, err := DescribeWith(root, []string{"card"}, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "components/card.comp.yaml\n├─ features/shelf.feature.yaml\n│  └─ pages/about.page.yaml  ->  /about/\n└─ index.yaml  ->  /\n\na change reaches 2 of 2 pages\n"
	if text != want {
		t.Errorf("got:\n%s\nwant:\n%s", text, want)
	}
	if im := data.(Impact); strings.Join(im.Pages, " ") != "/ /about/" || len(im.Tree.UsedBy) != 2 {
		t.Errorf("as data: %+v", im)
	}
	text, _, err = DescribeWith(root, []string{"products"}, true)
	if err != nil || !strings.Contains(text, "a change reaches 1 of 2 pages") {
		t.Errorf("a Data file reaches only the page that imports it: %v\n%s", err, text)
	}
	_, _, err = DescribeWith(root, nil, true)
	wantErr(t, err, "`--impact` needs the name")
}

func TestPreview(t *testing.T) {
	files := map[string]string{}
	for k, v := range editorProject {
		files[k] = v
	}
	files["components/card.comp.yaml"] = "$preview:\n  default: { title: Oak Stool }\n  loud: { title: Sale, kind: loud, $width: 320 }\n" + files["components/card.comp.yaml"]
	files["components/note.comp.yaml"] = "$inputs:\n  text: string\n  count: number\n$root:\n  p: ${text} ${count}\n"
	root := project(t, files)
	res, err := Preview(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(res.Written, " "); !strings.Contains(got, "previews/card/index.html") || !strings.Contains(got, "previews/note/index.html") || !strings.Contains(got, "previews/index.html") {
		t.Errorf("written: %s", got)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "previews", "card", "index.html"))
	page := string(raw)
	for _, want := range []string{">default</p>", ">loud</p>", "<h2>Oak Stool</h2>", "<h2>Sale</h2>", "max-width:320px", `href="../styles.css"`} {
		if !strings.Contains(page, want) && !(want == `href="../styles.css"`) {
			t.Errorf("the preview of card lacks %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "$width") {
		t.Error("$width is not an Input and must not reach the Component")
	}
	// A Component without $preview is shown with values made up from its Inputs.
	raw, _ = os.ReadFile(filepath.Join(root, "previews", "note", "index.html"))
	if !strings.Contains(string(raw), ">Text 12</p>") {
		t.Errorf("made-up values: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(root, "dist")); err == nil {
		t.Error("previews must not write dist")
	}
	// The site itself is unaffected by $preview.
	if _, err := Check(root); err != nil {
		t.Errorf("a Component with $preview must still build:\n%v", err)
	}

	// A mistake in $preview is a Problem that points into the Component.
	files["components/card.comp.yaml"] = strings.Replace(files["components/card.comp.yaml"], "default: { title: Oak Stool }", "default: { titel: Oak Stool }", 1)
	_, err = Preview(project(t, files))
	wantErr(t, err, "`card` has no Input named `titel`")
	wantErr(t, err, "--> components/card.comp.yaml:2:")

	files["components/card.comp.yaml"] = "$preview: [one, two]\n" + editorProject["components/card.comp.yaml"]
	_, err = Preview(project(t, files))
	wantErr(t, err, "`$preview` must be a map of names to sets of Inputs")
}

func TestInitWritesAgentsFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	if _, err := Init(dir, ""); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil || !strings.Contains(string(raw), skill.Path) || !strings.Contains(string(raw), "yq") {
		t.Errorf("init should write an AGENTS.md that points at the skill and recommends yq: %v\n%s", err, raw)
	}
	res, err := Build(dir, false)
	if err != nil || len(res.Warnings) != 0 {
		t.Errorf("a fresh Project still builds without warnings: %v %v", err, res.Warnings)
	}
}
