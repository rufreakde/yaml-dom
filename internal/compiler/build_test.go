package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// project writes files into a temp dir and returns it.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func build(t *testing.T, files map[string]string, release bool) (string, string) {
	t.Helper()
	dir := project(t, files)
	if _, err := Build(dir, release); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	out, err := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(out), dir
}

func wantContains(t *testing.T, html string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(html, p) {
			t.Errorf("output is missing %q\n%s", p, html)
		}
	}
}

func wantAbsent(t *testing.T, html string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(html, p) {
			t.Errorf("output should not contain %q\n%s", p, html)
		}
	}
}

const cardComp = `
$inputs:
  title: string
  badge: { type: string, optional: true }
  kind: { enum: [plain, bold], default: plain }
$root:
  section:
    class: card card--${kind}
    $content:
      - h2: ${title}
      - $if: ${badge}
        $content:
          - span: ${badge}
        $else:
          - em: none
      - $slot: actions
`

const buttonComp = `
$inputs:
  label: string
  off: { type: boolean, default: false }
  tip: { type: string, optional: true }
$root:
  button:
    type: button
    disabled: ${off}
    title: ${tip}
    dataNote: ""
    $content:
      - ${label}
`

func TestComponentSlotsInputsAndMetadata(t *testing.T) {
	html, _ := build(t, map[string]string{
		"components/card.comp.yaml":   cardComp,
		"components/button.comp.yaml": buttonComp,
		"index.yaml": `
$import:
  card: components/card.comp.yaml
  button: components/button.comp.yaml
$state:
  brand: A & B
$head:
  title: ${state.brand}
$body:
  - card:
      title: <Pro>
      $slots:
        actions:
          - button: { label: Buy, off: true }
          - button: { label: Skip }
`}, false)
	wantContains(t, html,
		`<title>A &amp; B</title>`,
		`<section id="index-card-1" class="card card--plain" data-yd="card" data-yd-in='{"title":"\u003cPro\u003e"}'>`,
		`<h2>&lt;Pro&gt;</h2><em>none</em>`,
		`<button id="index-button-1" type="button" disabled data-note="" data-yd="button"`,
		`<button id="index-button-2" type="button" data-note="" data-yd="button"`,
	)
	wantAbsent(t, html, `title=""`, `disabled=`)
}

const listFeature = `
$import:
  card: components/card.comp.yaml
$inputs:
  items: list
  anchor: { type: string, optional: true }
$content:
  - $each: item in ${items}
    $key: item.slug
    $content:
      - card:
          title: ${item.name}
          badge: ${item.badge}
  - $slot: after
`

func TestFeatureLoopKeysTypedValuesAndRelease(t *testing.T) {
	files := map[string]string{
		"components/card.comp.yaml":  cardComp,
		"features/list.feature.yaml": listFeature,
		"data/items.data.yaml": `
- { slug: a, name: Alpha, badge: New }
- { slug: b, name: Beta }
`,
		"index.yaml": `
$import:
  items: data/items.data.yaml
  list: features/list.feature.yaml
  card: components/card.comp.yaml
$body:
  class: home
  $content:
    - list:
        items: ${items}
        $slots:
          after:
            - card: { title: Last, $id: end }
`}
	html, _ := build(t, files, false)
	wantContains(t, html,
		`<body class="home"><!--yd:list {"items":[`,
		`<section id="index-list-card-a" `, `<span>New</span>`,
		`<section id="index-list-card-b" `, `<h2>Beta</h2><em>none</em>`,
		`<section id="end" `, `<!--/yd-->`,
	)
	rel, _ := build(t, files, true)
	wantContains(t, rel, `<section id="index-list-card-a" class="card card--plain" data-yd="card">`)
	wantAbsent(t, rel, `data-yd-in`, `<!--yd`)
}

func TestPagesLoopPathsAndHeadMerge(t *testing.T) {
	_, dir := build(t, map[string]string{
		"components/card.comp.yaml": cardComp,
		"data/items.data.yaml":      "- { slug: a, name: Alpha }\n- { slug: b, name: Beta }\n",
		"index.yaml": `
$import:
  card: components/card.comp.yaml
$state: { brand: Shop }
$head:
  title: Home
  lang: en
  charset: utf-8
  meta: { description: Site, viewport: wide }
  tokens: { colorBrand: "#123" }
$body:
  - card: { title: Home }
`,
		"pages/item.page.yaml": `
$import:
  items: data/items.data.yaml
  card: components/card.comp.yaml
$each: item in ${items}
$path: items/${item.slug}
$head:
  title: ${item.name} · ${state.brand}
  meta: { description: "About ${item.name}" }
$body:
  - card: { title: "${item.name}" }
`}, false)
	raw, err := os.ReadFile(filepath.Join(dir, "dist", "items", "b", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	wantContains(t, string(raw),
		`<html lang="en">`, `<meta charset="utf-8">`, `<title>Beta · Shop</title>`,
		`<meta name="description" content="About Beta">`, `<meta name="viewport" content="wide">`,
		`:root{--color-brand:#123}`, `<section id="item-card-1" `,
	)
}

func TestBuildErrors(t *testing.T) {
	base := map[string]string{
		"components/card.comp.yaml":   cardComp,
		"components/button.comp.yaml": buttonComp,
	}
	index := func(imports, body string) string {
		return "$import:\n  card: components/card.comp.yaml\n" + imports + "$state: { brand: X }\n$body:\n" + body
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"element in index", map[string]string{"index.yaml": index("", "  - div: hello\n")}, "Elements are only written in Components"},
		{"text in index", map[string]string{"index.yaml": index("", "  - hello\n")}, "text is not allowed"},
		{"required input missing", map[string]string{"index.yaml": index("", "  - card: {}\n")}, "needs the Input `title`"},
		{"undeclared input", map[string]string{"index.yaml": index("", "  - card: { title: A, colour: red }\n")}, "has no Input named `colour`"},
		{"wrong type", map[string]string{"index.yaml": index("", "  - card: { title: 5 }\n")}, "must be text, and this is a number"},
		{"bad enum", map[string]string{"index.yaml": index("", "  - card: { title: A, kind: loud }\n")}, "cannot be `loud`"},
		{"unknown slot", map[string]string{"index.yaml": index("", "  - card:\n      title: A\n      $slots:\n        nope: []\n")}, "has no Slot named `nope`"},
		{"unknown state", map[string]string{"index.yaml": index("", "  - card: { title: \"${state.typo}\" }\n")}, "State has no entry named `typo`"},
		{"unknown name", map[string]string{"index.yaml": index("", "  - card: { title: \"${typo}\" }\n")}, "there is no value named `typo` here"},
		{"duplicate id", map[string]string{"index.yaml": index("", "  - card: { title: A, $id: x }\n  - card: { title: B, $id: x }\n")}, "the id `x` would be used twice"},
		{"component uses component", map[string]string{
			"components/bad.comp.yaml": "$import:\n  card: components/card.comp.yaml\n$root:\n  div: x\n",
			"index.yaml":               index("  bad: components/bad.comp.yaml\n", "  - bad: {}\n")}, "a Component may not use a Component"},
		{"misplaced file", map[string]string{
			"features/card.comp.yaml": cardComp,
			"index.yaml":              index("  other: features/card.comp.yaml\n", "  - other: { title: A }\n")}, "those live in `components/`"},
		{"unknown reserved key", map[string]string{"index.yaml": index("", "  - card: { title: A }\n$nope: 1\n")}, "`$nope` is not allowed at the top of an Index"},
		{"stylesheet in head", map[string]string{"index.yaml": "$import:\n  card: components/card.comp.yaml\n$head:\n  link:\n    - { rel: stylesheet, href: x.css }\n$body:\n  - card: { title: A }\n"}, "a stylesheet cannot be linked from `$head`"},
		{"content in void element", map[string]string{
			"components/bad.comp.yaml": "$root:\n  div:\n    - img: hello\n",
			"index.yaml":               index("  bad: components/bad.comp.yaml\n", "  - bad: {}\n")}, "`<img>` cannot contain text"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{}
			for k, v := range base {
				files[k] = v
			}
			for k, v := range c.files {
				files[k] = v
			}
			_, err := Build(project(t, files), false)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want error containing %q, got %v", c.want, err)
			}
		})
	}
}

func TestStylesAreScopedAndOwnedByOneComponent(t *testing.T) {
	files := map[string]string{
		"styles/card.css":             "h2 { color: red; }\n",
		"components/card.comp.yaml":   "$style: styles/card.css\n$inputs:\n  title: string\n$root:\n  section:\n    - h2: ${title}\n",
		"components/unused.comp.yaml": "$style: styles/unused.css\n$root:\n  div: x\n",
		"index.yaml":                  "$import:\n  card: components/card.comp.yaml\n  unused: components/unused.comp.yaml\n$body:\n  - card: { title: A }\n",
	}
	html, dir := build(t, files, false)
	wantContains(t, html, `<link rel="stylesheet" href="styles.css" data-yd-gen>`)
	css, _ := os.ReadFile(filepath.Join(dir, "dist", "styles.css"))
	want := "@scope ([data-yd=\"card\"]) to (:scope [data-yd]) {\nh2 { color: red; }\n}\n"
	if string(css) != want {
		t.Errorf("styles.css = %q, want %q", css, want)
	}

	files["components/twin.comp.yaml"] = "$style: styles/card.css\n$root:\n  div: x\n"
	files["index.yaml"] = "$import:\n  card: components/card.comp.yaml\n  twin: components/twin.comp.yaml\n$body:\n  - card: { title: A }\n  - twin: {}\n"
	if _, err := Build(project(t, files), false); err == nil || !strings.Contains(err.Error(), "exactly one Component") {
		t.Fatalf("want a one-owner error, got %v", err)
	}
}

func TestSpecValidation(t *testing.T) {
	comp := func(root string) map[string]string {
		return map[string]string{
			"components/c.comp.yaml": "$root:\n" + root,
			"index.yaml":             "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n",
		}
	}
	bad := []struct{ name, root, want string }{
		{"unknown element", "  blink: hi\n", "`blink` is not an Element"},
		{"unknown attribute", "  a:\n    hreff: /x\n", "`<a>` has no attribute `hreff`"},
		{"camelCase of a one-word attribute", "  input:\n    readOnly: true\n", "`<input>` has no attribute `readOnly`"},
		{"bad enum value", "  input:\n    type: emial\n", "cannot be `emial`"},
		{"boolean attribute given text", "  input:\n    disabled: yes please\n", "is either on or off"},
		{"number attribute given text", "  img:\n    width: wide\n", "must be a number"},
		{"block inside paragraph", "  p:\n    - div: x\n", "`<div>` is not allowed inside `<p>`"},
		{"text inside list", "  ul:\n    - loose text\n", "`<ul>` cannot contain text"},
		{"wrong list child", "  ul:\n    - p: x\n", "`<p>` is not allowed inside `<ul>`"},
		{"content in void element", "  div:\n    - br: x\n", "`<br>` cannot contain text"},
	}
	for _, c := range bad {
		t.Run(c.name, func(t *testing.T) {
			_, err := Build(project(t, comp(c.root)), false)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want error containing %q, got %v", c.want, err)
			}
		})
	}

	html, _ := build(t, comp(`  form:
    acceptCharset: utf-8
    novalidate: true
    $content:
      - label:
          - "Name "
          - input: { type: email, maxlength: 40, required: true, disabled: false, ariaLabel: Name, dataKind: "", onclick: "go()" }
      - ul:
          - li:
              - a: { href: /x, draggable: true, $content: [Link] }
      - table:
          - tr:
              - td: { colspan: 2, $content: [Cell] }
`), true)
	wantContains(t, html,
		`<form id="index-c-1" accept-charset="utf-8" novalidate data-yd="c">`,
		`<input type="email" maxlength="40" required aria-label="Name" data-kind="" onclick="go()">`,
		`<a href="/x" draggable="true">Link</a>`,
		`<td colspan="2">Cell</td>`,
	)
}

func TestCustomSpec(t *testing.T) {
	files := map[string]string{
		"specs/userCard.spec.yaml": "$name: user-card\n$attributes:\n  userId: { type: string, required: true }\n  size: { enum: [small, large] }\n$content: phrasing\n",
		"components/c.comp.yaml":   "$import:\n  userCard: specs/userCard.spec.yaml\n$root:\n  div:\n    - userCard: { userId: u1, size: large, $content: [Hi] }\n",
		"index.yaml":               "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n",
	}
	html, _ := build(t, files, true)
	wantContains(t, html, `<user-card user-id="u1" size="large">Hi</user-card>`)

	files["components/c.comp.yaml"] = "$import:\n  userCard: specs/userCard.spec.yaml\n$root:\n  div:\n    - userCard: { size: large }\n"
	if _, err := Build(project(t, files), false); err == nil || !strings.Contains(err.Error(), "requires the attribute `userId`") {
		t.Fatalf("want a required-attribute error, got %v", err)
	}
	files["components/c.comp.yaml"] = "$root:\n  div:\n    - userCard: { userId: u1 }\n"
	if _, err := Build(project(t, files), false); err == nil || !strings.Contains(err.Error(), "`userCard` is not an Element") {
		t.Fatalf("want an unknown-Element error without the import, got %v", err)
	}
}

func TestStandardLibraryLoads(t *testing.T) {
	libs, err := standardLibrary()
	if err != nil {
		t.Fatal(err)
	}
	lib := libs["html5"]
	if len(lib.specs) < 110 {
		t.Errorf("only %d Specs", len(lib.specs))
	}
	for name, s := range lib.specs {
		if s.Tag != name {
			t.Errorf("%s: $name is %q", name, s.Tag)
		}
		if s.Void != voidTags[name] {
			t.Errorf("%s: $void is %v", name, s.Void)
		}
		for _, c := range s.Content {
			switch c {
			case "flow", "phrasing", "transparent", "text", "none", "metadata":
			default:
				if lib.specs[c] == nil {
					t.Errorf("%s: $content names unknown Element %q", name, c)
				}
			}
		}
	}
}

func TestFeatureUsedTwiceAndTextEdgeCases(t *testing.T) {
	html, _ := build(t, map[string]string{
		"components/c.comp.yaml":  "$root:\n  div:\n    - pre: \"\\nkept\"\n    - $comment: \" a -- b --> c \"\n",
		"features/f.feature.yaml": "$import:\n  c: components/c.comp.yaml\n$content:\n  - c: {}\n",
		"index.yaml":              "$import:\n  f: features/f.feature.yaml\n$body:\n  - f: {}\n  - f: {}\n",
	}, true)
	wantContains(t, html, `<div id="index-f-c-1" `, `<div id="index-f-2-c-1" `, "<pre>\n\nkept</pre>", "<!-- a -- b -- > c -->")
}

func TestFonts(t *testing.T) {
	files := map[string]string{
		"assets/fonts/inter.woff2": "x",
		"assets/fonts/inter.woff":  "x",
		"components/c.comp.yaml":   "$root:\n  div: x\n",
		"pages/about.page.yaml":    "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n",
		"index.yaml": `$import:
  c: components/c.comp.yaml
$head:
  fonts:
    - fontFamily: Inter
      src: [assets/fonts/inter.woff2, assets/fonts/inter.woff]
      fontWeight: 100 900
      fontDisplay: swap
    - fontFamily: Remote
      src: https://example.com/r.ttf
      unicodeRange: U+0000-00FF
  tokens:
    fontBody: Inter, sans-serif
$body:
  - c: {}
`}
	html, dir := build(t, files, false)
	wantContains(t, html,
		`<style data-yd-gen>@font-face{font-family:"Inter";src:url("assets/fonts/inter.woff2") format("woff2"),url("assets/fonts/inter.woff") format("woff");font-weight:100 900;font-display:swap}`+
			`@font-face{font-family:"Remote";src:url("https://example.com/r.ttf") format("truetype");unicode-range:U+0000-00FF}</style>`,
		`:root{--font-body:Inter, sans-serif}`)
	// A Page gets the same fonts, with paths that still reach assets/.
	about, _ := os.ReadFile(filepath.Join(dir, "dist", "about", "index.html"))
	wantContains(t, string(about), `url("../assets/fonts/inter.woff2")`)
	if _, err := os.Stat(filepath.Join(dir, "dist", "assets", "fonts", "inter.woff2")); err != nil {
		t.Errorf("the font file should be copied to dist: %v", err)
	}

	bad := func(fonts, want string) {
		t.Helper()
		f := map[string]string{"assets/a.woff2": "x", "fonts/b.woff2": "x", "components/c.comp.yaml": "$root:\n  div: x\n",
			"index.yaml": "$import:\n  c: components/c.comp.yaml\n$head:\n  fonts:\n" + fonts + "$body:\n  - c: {}\n"}
		_, err := Build(project(t, f), false)
		wantErr(t, err, want)
	}
	bad("    - fontFamily: A\n", "needs both `fontFamily` and `src`")
	bad("    - { fontFamily: A, src: fonts/b.woff2 }\n", "must be under `assets/`")
	bad("    - { fontFamily: A, src: assets/missing.woff2 }\n", "does not exist")
}

func TestNestedLoopIdsAndDuplicateKeys(t *testing.T) {
	files := map[string]string{
		"components/tag.comp.yaml": "$inputs:\n  t: string\n$root:\n  p: ${t}\n",
		"data/d.data.yaml":         "- { id: a, tags: [x, y] }\n- { id: b, tags: [z] }\n",
		"index.yaml": `$import:
  d: data/d.data.yaml
  tag: components/tag.comp.yaml
$body:
  - $each: item in ${d}
    $key: item.id
    $content:
      - tag: { t: head }
      - $each: t in ${item.tags}
        $content:
          - tag: { t: "${t}" }
`}
	html, _ := build(t, files, true)
	// Uses that share a loop item are numbered from the second.
	wantContains(t, html, `id="index-tag-a" data-yd="tag">head`, `id="index-tag-a-2" data-yd="tag">x`,
		`id="index-tag-a-3" data-yd="tag">y`, `id="index-tag-b" data-yd="tag">head`, `id="index-tag-b-2" data-yd="tag">z`)

	files["data/d.data.yaml"] = "- { id: a, tags: [x] }\n- { id: a, tags: [y] }\n"
	_, err := Build(project(t, files), false)
	wantErr(t, err, "two items share the `$key` value `a`")
}

func TestScriptNeighboursAreCopied(t *testing.T) {
	files := map[string]string{
		"yamldom.config.yaml":    "preprocess:\n  .ts: no-such-tool ${in} ${out}\n",
		"components/c.comp.yaml": "$script: scripts/a.js\n$root:\n  div: x\n",
		"components/d.comp.yaml": "$script: scripts/a.js\n$root:\n  div: y\n",
		"scripts/a.js":           "import \"./lib/helper.js\";\n",
		"scripts/lib/helper.js":  "export const x = 1;\n",
		"scripts/typed.ts":       "let a: number = 1\n",
		"index.yaml":             "$import:\n  c: components/c.comp.yaml\n  d: components/d.comp.yaml\n$body:\n  - c: {}\n  - d: {}\n",
	}
	dir := project(t, files)
	res, err := Build(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"scripts/a.js", "scripts/lib/helper.js"} {
		if _, err := os.Stat(filepath.Join(dir, "dist", filepath.FromSlash(rel))); err != nil {
			t.Errorf("%s should be in dist: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dist", "scripts", "typed.ts")); err == nil {
		t.Error("a file that needs preprocessing is not copied as it is")
	}
	count := 0
	for _, w := range res.Written {
		if w == "dist/scripts/a.js" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("a script two Components share is reported once, got %d in %v", count, res.Written)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	if n := strings.Count(string(html), `src="scripts/a.js"`); n != 1 {
		t.Errorf("the page should load the shared script once, got %d", n)
	}
}

func TestEqualityLengthResetAndFeatureScript(t *testing.T) {
	files := map[string]string{
		"components/row.comp.yaml": "$inputs:\n  name: string\n$root:\n  li: ${name}\n",
		"components/list.comp.yaml": `$inputs:
  total: number
  kind: { enum: [plain, bold], default: plain }
$root:
  ul:
    dataTotal: ${total}
    $content:
      - $if: ${kind} == bold
        $content:
          - li: BOLD
      - $if: ${kind} != "bold"
        $content:
          - li: PLAIN
      - $slot: rows
`,
		"features/team.feature.yaml": `$script: scripts/team.js
$import:
  people: data/people.data.yaml
  list: components/list.comp.yaml
  row: components/row.comp.yaml
$inputs:
  team: string
$content:
  - list:
      total: ${people.length}
      $slots:
        rows:
          - $each: person in ${people}
            $key: person.name
            $content:
              - $if: ${person.team} == ${team}
                $content:
                  - row: { name: "${person.name}" }
`,
		"scripts/team.js":       "export {};\n",
		"data/people.data.yaml": "- { name: Ada, team: red }\n- { name: Bo, team: blue }\n- { name: Cy, team: red }\n- { name: Di }\n",
		"index.yaml": `$import:
  team: features/team.feature.yaml
$head:
  reset: true
$body:
  - team: { team: red }
`}
	html, dir := build(t, files, true)
	wantContains(t, html,
		`<style>`+ResetCSS+`</style>`,
		`<script type="module" src="scripts/team.js"></script>`,
		`<ul id="index-team-list-1" data-total="4" data-yd="list"><li>PLAIN</li><li id="index-team-row-Ada" data-yd="row">Ada</li><li id="index-team-row-Cy" data-yd="row">Cy</li></ul>`)
	wantAbsent(t, html, "BOLD", ">Bo<", ">Di<")
	if _, err := os.Stat(filepath.Join(dir, "dist", "scripts", "team.js")); err != nil {
		t.Errorf("a Feature's script should be built: %v", err)
	}

	// Building elsewhere leaves the Project untouched.
	other := project(t, files)
	out := filepath.Join(t.TempDir(), "site")
	if _, err := BuildWith(other, Options{OutDir: out}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "index.html")); err != nil {
		t.Errorf("OutDir should receive the build: %v", err)
	}
	for _, name := range []string{"dist", ".dist-build"} {
		if _, err := os.Stat(filepath.Join(other, name)); err == nil {
			t.Errorf("with OutDir, %s should not appear in the Project", name)
		}
	}
}

func TestSVGAndMathML(t *testing.T) {
	comp := `$root:
  figure:
    - svg:
        viewBox: 0 0 24 24
        width: 24
        ariaHidden: "true"
        $content:
          - title: An icon
          - defs:
              - linearGradient:
                  id: g
                  gradientUnits: userSpaceOnUse
                  $content:
                    - stop: { offset: "0", stopColor: red }
          - a:
              href: /x
              $content:
                - path: { d: M0 0h24, strokeWidth: 2, strokeLinecap: round, fill: url(#g) }
          - foreignObject:
              width: 10
              height: 10
              $content:
                - p: html again
    - math:
        display: block
        $content:
          - mfrac:
              - mi: x
              - mn: 2
`
	files := map[string]string{
		"yamldom.config.yaml":    "stdlib:\n  - html5\n  - svg\n  - mathml\n",
		"components/c.comp.yaml": comp,
		"index.yaml":             "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n",
	}
	html, _ := build(t, files, true)
	wantContains(t, html,
		`<svg viewBox="0 0 24 24" width="24" aria-hidden="true"><title>An icon</title>`,
		`<linearGradient id="g" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="red"></stop></linearGradient>`,
		`<a href="/x"><path d="M0 0h24" stroke-width="2" stroke-linecap="round" fill="url(#g)"></path></a>`,
		`<foreignObject width="10" height="10"><p>html again</p></foreignObject>`,
		`<math display="block"><mfrac><mi>x</mi><mn>2</mn></mfrac></math>`)

	bad := func(config, root, want string) {
		t.Helper()
		f := map[string]string{"yamldom.config.yaml": config, "components/c.comp.yaml": "$root:\n" + root,
			"index.yaml": "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n"}
		_, err := Build(project(t, f), false)
		wantErr(t, err, want)
	}
	on := "stdlib: [html5, svg]\n"
	bad("stdlib: [html5]\n", "  div:\n    - svg: {}\n", "`svg` belongs to the svg package")
	bad(on, "  div:\n    - math: {}\n", "`math` belongs to the mathml package")
	bad(on, "  div:\n    - path: { d: M0 }\n", "`path` is not an Element")                          // only inside <svg>
	bad(on, "  div:\n    - svg:\n        - div: x\n", "`div` is not an Element of the svg package") // HTML needs foreignObject
	bad(on, "  div:\n    - svg:\n        viewbox: 0 0 1 1\n", "`<svg>` has no attribute `viewbox`")
	bad(on, "  div:\n    - svg:\n        - path: { strokeLinecap: wavy }\n", "cannot be `wavy`")
	bad("stdlib: [html5, charts]\n", "  div: x\n", "no package named `charts`")
}
