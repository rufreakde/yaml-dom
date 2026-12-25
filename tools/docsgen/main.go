// Command docsgen writes the pages of the documentation site that are made
// from the compiler's own data, so they cannot drift from it:
//
//   - every Element of the Standard library with its attributes,
//   - every kind of Problem with the exact message the compiler prints,
//   - the decision records in docs/adr and the glossary,
//   - the usage text of the command.
//
// Run it from the repository root: go run ./tools/docsgen
// Its output is not committed; the site's build runs it first.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/rufreakde/yaml-dom/internal/cli"
	"github.com/rufreakde/yaml-dom/internal/compiler"
)

const docs = "website/src/content/docs"

func main() {
	if _, err := os.Stat("go.mod"); err != nil {
		fail("run docsgen from the repository root: go run ./tools/docsgen")
	}
	elements()
	problems()
	decisions()
	glossary()
	write("website/src/generated/usage.txt", cli.Usage+"\n")
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "docsgen: "+format+"\n", a...)
	os.Exit(1)
}

func write(path, text string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fail("%v", err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		fail("%v", err)
	}
}

// page starts a Markdown page with its front matter.
func page(title, summary string, order int, group string) *strings.Builder {
	var sb strings.Builder
	fmt.Fprintf(&sb, "---\ntitle: %q\nsummary: %q\norder: %d\n", title, summary, order)
	if group != "" {
		fmt.Fprintf(&sb, "group: %q\n", group)
	}
	sb.WriteString("generated: true\n---\n\n")
	return &sb
}

// ---- Elements ----

var contentWords = map[string]string{
	"flow": "block and inline Elements", "phrasing": "inline Elements", "text": "text",
	"transparent": "whatever its parent may contain", "none": "nothing",
}

func words(list []string) string {
	var out []string
	for _, c := range list {
		if w, ok := contentWords[c]; ok {
			out = append(out, w)
		} else {
			out = append(out, "`"+c+"`")
		}
	}
	if len(out) == 0 {
		return "nothing"
	}
	return strings.Join(out, ", ")
}

func attrTable(sb *strings.Builder, attrs []compiler.AttrDoc) {
	sb.WriteString("| Attribute | In HTML | Type |\n|---|---|---|\n")
	for _, a := range attrs {
		typ := a.Type
		if a.Type == "enum" {
			typ = "`" + strings.Join(a.Enum, "` `") + "`"
		}
		if a.Required {
			typ += ", required"
		}
		html := ""
		if a.HTML != a.Name {
			html = "`" + a.HTML + "`"
		}
		fmt.Fprintf(sb, "| `%s` | %s | %s |\n", a.Name, html, typ)
	}
	sb.WriteString("\n")
}

func elements() {
	info := map[string]struct {
		title, summary, intro string
	}{
		"html5":  {"HTML Elements", "Every HTML Element yamldom knows, with its attributes. Checked against the HTML standard.", "These are available in every Component. Each Element is checked when you build: its name, its attributes and their types, and what it may contain."},
		"svg":    {"SVG Elements", "The Elements for inline SVG, available inside an svg Element once the package is switched on.", "Switch the package on with `stdlib: [html5, svg]` in `yamldom.config.yaml`. Inside `svg`, a name means the SVG Element: `a` and `title` there are the SVG ones. Nesting inside SVG is not checked."},
		"mathml": {"MathML Elements", "The Elements for inline MathML, available inside a math Element once the package is switched on.", "Switch the package on with `stdlib: [html5, mathml]` in `yamldom.config.yaml`. Nesting inside MathML is not checked."},
	}
	for i, pkg := range compiler.Packages() {
		list, globals, err := compiler.Library(pkg)
		if err != nil {
			fail("%v", err)
		}
		meta := info[pkg]
		sb := page(meta.title, meta.summary, 90+i, "Elements")
		fmt.Fprintf(sb, "%s\n\nAttributes are written in camelCase; the second column shows the HTML spelling where it differs. An attribute of type `boolean` is written with `true`, and left out with `false`.\n\n", meta.intro)
		var names []string
		for _, e := range list {
			names = append(names, "[`"+e.Name+"`](#"+anchor(e.Name)+")")
		}
		fmt.Fprintf(sb, "## All %d\n\n%s\n\n", len(list), strings.Join(names, " "))
		sb.WriteString("## On every Element\n\nThese attributes are allowed on every Element of this package")
		if pkg == "html5" {
			sb.WriteString(", along with any `data…`, `aria…` and `on…` attribute")
		}
		sb.WriteString(".\n\n")
		attrTable(sb, globals)
		for _, e := range list {
			fmt.Fprintf(sb, "## `%s`\n\n", e.Name)
			line := "Written `<" + e.Tag + ">` in HTML."
			if e.Void {
				line += " It has no content and no closing tag."
			} else {
				line += " May contain " + words(e.Content) + "."
			}
			sb.WriteString(line + "\n\n")
			if len(e.Attrs) > 0 {
				attrTable(sb, e.Attrs)
			} else {
				sb.WriteString("It takes only the attributes every Element takes.\n\n")
			}
		}
		write(filepath.Join(docs, "reference", "elements", strings.TrimSuffix(pkg, "5")+".md"), sb.String())
	}
}

var notWord = regexp.MustCompile(`[^a-z0-9]+`)

func anchor(s string) string {
	return strings.Trim(notWord.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// ---- Problems ----

// groups sorts the kinds of Problem into pages. A kind not listed here goes
// onto the last page, so a new Problem is never left out.
var groups = []struct {
	file, title, summary string
	ids                  []string
}{
	{"values", "Values and names", "Problems with ${…}: a name that does not exist, a value that is always empty, a credential on its way into a page.",
		[]string{"unknown-name", "unknown-field", "unknown-state", "unclosed-interp", "credential-published", "state-in-package", "state-not-a-map"}},
	{"loops", "Loops, conditions and pages", "Problems with $each, $key, $if and the addresses of Pages.",
		[]string{"if-operator", "each-form", "each-not-list", "key-missing", "key-duplicate", "page-loop-path", "output-clash", "body-missing"}},
	{"uses", "Using Components", "Problems where a Component or Feature is used: an unknown name, a wrong Input, an unknown Slot.",
		[]string{"unknown-use", "keyword-as-item", "unknown-member", "element-in-layer", "text-in-layer", "use-shape", "uses-shape", "use-inputs-shape", "use-keyword",
			"unknown-input", "input-missing", "input-type-mismatch", "input-enum", "unknown-slot", "slot-outside", "duplicate-id", "id-on-feature"}},
	{"elements", "Elements and attributes", "Problems inside a Component: an unknown Element or attribute, a wrong type, content that does not belong.",
		[]string{"unknown-element", "package-off", "unknown-attribute", "attr-type", "attr-enum", "attribute-required", "text-not-allowed",
			"element-not-allowed", "element-keyword", "element-shape", "content-shape", "content-item", "root-shape"}},
	{"inputs", "Declaring Inputs", "Problems in $inputs.",
		[]string{"inputs-shape", "input-type", "input-setting", "input-setting-value"}},
	{"files", "Files and folders", "Problems with a file as a whole: its place, its name, its shape, what imports it.",
		[]string{"no-index", "second-index", "wrong-folder", "unknown-file-kind", "file-not-found", "empty-file", "file-shape", "top-key", "yaml-syntax",
			"too-deep", "depth-env", "unused-file", "import-shape", "import-name-dot", "import-outside", "import-cycle", "import-page",
			"component-uses-component", "spec-outside-component"}},
	{"packages", "Packages", "Problems with exports.yaml and with importing a Package.",
		[]string{"not-a-package", "exports-shape", "export-page", "export-not-found", "import-package-index", "remote-no-version"}},
	{"head", "Head, styles and scripts", "Problems in $head, with fonts, stylesheets and scripts.",
		[]string{"head-key", "head-index-only", "reset-value", "stylesheet-in-head", "font-shape", "font-incomplete", "font-outside-assets", "font-not-found",
			"asset-not-found", "style-shared", "tool-missing"}},
	{"other", "Config, queries and Specs", "Problems in yamldom.config.yaml, in Query files and in Specs.", nil},
}

type problemCase struct {
	id     string
	files  map[string]string
	expect string
}

func readCases() []problemCase {
	paths, _ := filepath.Glob("internal/compiler/testdata/problems/*.txt")
	if len(paths) == 0 {
		fail("no Problem catalogue found under internal/compiler/testdata/problems")
	}
	var out []problemCase
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			fail("%v", err)
		}
		c := problemCase{id: strings.TrimSuffix(filepath.Base(path), ".txt"), files: map[string]string{}}
		name := ""
		var body []string
		flush := func() {
			text := strings.TrimRight(strings.Join(body, "\n"), "\n")
			switch name {
			case "":
			case "expect":
				c.expect = text
			case "env":
			default:
				c.files[name] = text
			}
			body = nil
		}
		for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
			if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") {
				flush()
				name = strings.TrimSuffix(strings.TrimPrefix(line, "-- "), " --")
				continue
			}
			body = append(body, line)
		}
		flush()
		out = append(out, c)
	}
	return out
}

var (
	firstLine = regexp.MustCompile(`(?m)^(error|warning): (.*)$`)
	arrowLine = regexp.MustCompile(`(?m)^\s+--> ([^:\n]+)`)
)

// own returns the part of a case's output that is the Problem it is about: a
// case may print others around it.
func own(c problemCase) string {
	blocks := strings.Split(c.expect, "\n\n")
	if len(blocks) == 1 {
		return c.expect
	}
	// Prefer an error over the unused-file warnings that often accompany it.
	for _, b := range blocks {
		if strings.HasPrefix(b, "error: ") && c.id != "unused-file" {
			return b
		}
	}
	return blocks[0]
}

func problems() {
	cases := readCases()
	placed := map[string]bool{}
	byID := map[string]problemCase{}
	for _, c := range cases {
		byID[c.id] = c
	}
	for i, g := range groups {
		ids := g.ids
		if g.ids == nil {
			for _, c := range cases {
				if !placed[c.id] {
					ids = append(ids, c.id)
				}
			}
			sort.Strings(ids)
		}
		sb := page(g.title, g.summary, 10+i, "Every message")
		sb.WriteString("Each entry shows a small file with the mistake in it and exactly what yamldom prints for it. The texts are taken from the compiler's own tests.\n\n")
		for _, id := range ids {
			c, ok := byID[id]
			if !ok {
				continue
			}
			placed[id] = true
			text := own(c)
			m := firstLine.FindStringSubmatch(text)
			if m == nil {
				continue
			}
			fmt.Fprintf(sb, "## %s\n\n", strings.ReplaceAll(m[2], "|", "\\|"))
			if a := arrowLine.FindStringSubmatch(text); a != nil {
				if src, ok := c.files[a[1]]; ok && src != "" {
					fmt.Fprintf(sb, "<div class=\"file\"><span class=\"name\">%s</span>\n\n````yaml\n%s\n````\n\n</div>\n\n", a[1], src)
				}
			}
			fmt.Fprintf(sb, "````problem\n%s\n````\n\n", text)
		}
		write(filepath.Join(docs, "problems", "messages", g.file+".md"), sb.String())
	}
}

// ---- decisions and glossary ----

func decisions() {
	paths, _ := filepath.Glob("docs/adr/*.md")
	sort.Strings(paths)
	for i, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			fail("%v", err)
		}
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		title, body, _ := strings.Cut(strings.TrimPrefix(text, "# "), "\n")
		sb := page(strings.TrimSpace(title), "A decision record: why yamldom is the way it is.", 20+i, "Decisions")
		sb.WriteString(strings.TrimSpace(body) + "\n")
		write(filepath.Join(docs, "background", "decisions", strings.TrimSuffix(filepath.Base(path), ".md")+".md"), sb.String())
	}
}

var termLine = regexp.MustCompile(`(?m)^\*\*(.+?)\*\*:$`)

func glossary() {
	raw, err := os.ReadFile("GLOSSARY.md")
	if err != nil {
		fail("%v", err)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	_, body, _ := strings.Cut(strings.TrimPrefix(text, "# "), "\n")
	// The glossary's own sections become the page's sections.
	body = strings.Replace(body, "\n## Language\n", "\n", 1)
	body = strings.ReplaceAll(body, "\n### ", "\n## ")
	// Each term becomes a small headline, so it can be linked and searched.
	body = termLine.ReplaceAllString(body, "### $1\n")
	body = strings.ReplaceAll(body, "\n_Avoid_", "\n\n_Avoid_")
	sb := page("Glossary", "The words yamldom uses, each with one meaning.", 5, "")
	sb.WriteString(strings.TrimSpace(body) + "\n")
	write(filepath.Join(docs, "background", "glossary.md"), sb.String())
}
