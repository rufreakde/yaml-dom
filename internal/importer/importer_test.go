package importer

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"gopkg.in/yaml.v3"

	"github.com/rufreakde/yaml-dom/internal/compiler"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func build(t *testing.T, dir string, release bool) string {
	t.Helper()
	if _, err := compiler.Build(dir, release); err != nil {
		t.Fatalf("build: %v", err)
	}
	return read(t, filepath.Join(dir, "dist", "index.html"))
}

func doImport(t *testing.T, htmlPath, dir string) *Result {
	t.Helper()
	res, err := Import(htmlPath, dir)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	return res
}

var metadataProject = map[string]string{
	"index.yaml": `$import:
  frame: features/frame.feature.yaml
  list: features/list.feature.yaml
  box: components/box.comp.yaml
  note: components/note.comp.yaml
$head:
  title: Round trip
  lang: en
  charset: utf-8
  meta:
    viewport: width=device-width, initial-scale=1
    description: A test with $${braces}
  link:
    - { rel: icon, href: /favicon.ico }
  tokens:
    colorBrand: "#123456"
    space2x: 1.5rem
$body:
  class: home
  $content:
    - frame:
        $slots:
          main:
            - box:
                title: Outer
                $slots:
                  inner:
                    - box:
                        title: "2026"
                        $slots:
                          inner:
                            - note:
                                text: $${x} and $$${y}
            - note:
                text: "true"
                count: 5
                $id: pinned
          aside:
            - note:
                text: aside
    - list:
        items:
          - { slug: b, name: Bee, tags: [x, y] }
          - { slug: a, name: "null" }
    - box:
        title: Last
        flag: false
        $slots:
          inner: []
`,
	"features/frame.feature.yaml": `$import:
  box: components/box.comp.yaml
$content:
  - box:
      title: Frame
      $slots:
        inner:
          - $slot: main
  - box:
      title: Side
      $slots:
        inner:
          - $slot: aside
`,
	"features/list.feature.yaml": `$import:
  note: components/note.comp.yaml
$inputs:
  items: list
$content:
  - $each: item in ${items}
    $key: item.slug
    $content:
      - note:
          text: ${item.name}
`,
	"components/box.comp.yaml": `$inputs:
  title: string
  flag: { type: boolean, optional: true }
$root:
  section:
    class: box
    $content:
      - h2: ${title}
      - $slot: inner
`,
	"components/note.comp.yaml": `$inputs:
  text: string
  count: { type: number, default: 1 }
  extra: { type: string, optional: true }
$root:
  p:
    dataCount: ${count}
    title: ${extra}
    $content:
      - ${text}
`,
}

func TestMetadataRoundTrip(t *testing.T) {
	dir, dir2 := t.TempDir(), t.TempDir()
	writeFiles(t, dir, metadataProject)
	want := build(t, dir, false)
	res := doImport(t, filepath.Join(dir, "dist", "index.html"), dir2)
	if !slices.Equal(res.Written, []string{"index.yaml"}) {
		t.Fatalf("written: %v", res.Written)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "assumed paths") {
		t.Errorf("warnings: %q", res.Warnings)
	}
	for _, sub := range []string{"components", "features"} {
		if err := os.CopyFS(filepath.Join(dir2, sub), os.DirFS(filepath.Join(dir, sub))); err != nil {
			t.Fatal(err)
		}
	}
	got := build(t, dir2, false)
	if got != want {
		t.Errorf("rebuilt HTML differs\nwant: %s\ngot:  %s\nindex.yaml:\n%s", want, got, read(t, filepath.Join(dir2, "index.yaml")))
	}
}

// Slots written in another order than they render must keep their ids.
func TestSlotOrderKeepsIDs(t *testing.T) {
	dir, dir2 := t.TempDir(), t.TempDir()
	writeFiles(t, dir, map[string]string{
		"index.yaml": `$import:
  two: components/two.comp.yaml
  note: components/note.comp.yaml
$body:
  - two:
      $slots:
        second:
          - note: {}
        first:
          - note: {}
`,
		"components/two.comp.yaml":  "$root:\n  div:\n    - $slot: first\n    - $slot: second\n",
		"components/note.comp.yaml": "$root:\n  p: note\n",
	})
	want := build(t, dir, false)
	doImport(t, filepath.Join(dir, "dist", "index.html"), dir2)
	if err := os.CopyFS(filepath.Join(dir2, "components"), os.DirFS(filepath.Join(dir, "components"))); err != nil {
		t.Fatal(err)
	}
	if got := build(t, dir2, false); got != want {
		t.Errorf("want: %s\ngot:  %s", want, got)
	}
}

const foreignPage = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Corner   Bakery</title>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta property="og:title" content="Corner Bakery">
  <link rel="icon" href="/favicon.svg" type="image/svg+xml">
</head>
<body class="page" data-theme="light">
  <header>
    <nav aria-label="Main">
      <a href="/">Home</a>
      <a href="/menu?a=1&amp;b=2">Menu</a>
    </nav>
  </header>
  <main>
    <h1>Fresh &amp; warm &mdash; daily</h1>
    <!-- opening hours -->
    <p>
      We bake <em>sourdough</em> and <strong>rye</strong> <a href="/rye">bread</a>,
      from 6&nbsp;am. Costs ${price} or $${more} &lt;not a tag&gt;.
    </p>
    <p><span>one</span> <!-- between --> <span>two</span><br>three</p>
    <ul>
      <li>Loaves</li>
      <li>2026</li>
      <li>true</li>
      <li>- dash: colon # hash</li>
    </ul>
    <ol start="3" reversed><li></li></ol>
    <img src="/bread.jpg" alt="">
    <form action="/order" method="post" novalidate>
      <label for="name">Name</label>
      <input id="name" name="name" required value="">
      <label><input type="checkbox" checked disabled data-x data-2x="y"> Gluten free</label>
      <textarea name="note">
  keep   this
</textarea>
      <select name="size"><option value="1" selected>Small</option> <option value="2">Large</option></select>
      <button type="submit">Order</button>
    </form>
    <table>
      <caption>Prices</caption>
      <tr><th scope="col">Item</th><th>Price</th></tr>
      <tr><td>Rye</td><td>4.50</td></tr>
    </table>
    <pre>  two  spaces
	and a tab   
   last </pre>
    <my-widget product-id="7"></my-widget>
    <noscript><p>No script.</p></noscript>
  </main>
  <footer id="foot"><small>2026-01-01</small></footer>
  <div>first</div>
  <div id="foot">second</div>
  <script>
    const name = "x";
    if (1 < 2 && name) console.log(` + "`hi ${name}`" + `);
  </script>
</body>
</html>
`

func canonical(t *testing.T, src string) *html.Node {
	t.Helper()
	doc, err := parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	normalize(doc)
	return doc
}

// dump writes a tree as one line per node, so that equal trees give equal text.
func dump(n *html.Node, depth int, inBody bool, b *strings.Builder) {
	pad := strings.Repeat("  ", depth)
	switch n.Type {
	case html.TextNode:
		b.WriteString(pad + "text " + quote(n.Data) + "\n")
		return
	case html.CommentNode:
		b.WriteString(pad + "comment " + quote(n.Data) + "\n")
		return
	case html.ElementNode:
		var attrs []string
		for _, a := range n.Attr {
			if !strings.HasPrefix(a.Key, "data-yd") {
				attrs = append(attrs, a.Namespace+":"+a.Key+"="+quote(a.Val))
			}
		}
		slices.Sort(attrs)
		b.WriteString(pad + n.Data + " " + strings.Join(attrs, " ") + "\n")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		// The head is laid out by the compiler; its white space means nothing.
		if n.DataAtom == atom.Head && c.Type == html.TextNode {
			continue
		}
		dump(c, depth+1, n.DataAtom == atom.Body, b)
	}
}

func quote(s string) string { return yamlText(str(s)) }

func sameDOM(t *testing.T, original, rebuilt string) {
	t.Helper()
	a, b := canonical(t, original), canonical(t, rebuilt)
	bodyOf := func(d *html.Node) []*html.Node {
		var out []*html.Node
		for _, c := range children(child(child(d, atom.Html), atom.Body)) {
			if c.Type == html.ElementNode {
				out = append(out, c)
			}
		}
		return out
	}
	was, now := bodyOf(a), bodyOf(b)
	if len(was) != len(now) {
		t.Fatalf("<body> has %d elements, rebuilt %d:\n%s", len(was), len(now), rebuilt)
	}
	for i := range now {
		// The generated id of a Component root, and the duplicate the importer dropped.
		if _, had := attr(was[i], "id"); !had {
			now[i].Attr = slices.DeleteFunc(now[i].Attr, func(a html.Attribute) bool { return a.Key == "id" })
		}
	}
	var x, y strings.Builder
	dump(a, 0, false, &x)
	dump(b, 0, false, &y)
	if x.String() == y.String() {
		return
	}
	want, got := strings.Split(x.String(), "\n"), strings.Split(y.String(), "\n")
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	window := func(l []string) string { return strings.Join(l[max(0, i-4):min(len(l), i+5)], "\n") }
	t.Errorf("DOM differs at line %d\n--- original\n%s\n--- rebuilt\n%s", i+1, window(want), window(got))
}

func TestForeignRoundTrip(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	writeFiles(t, src, map[string]string{"page.html": foreignPage})
	res := doImport(t, filepath.Join(src, "page.html"), dir)
	if len(res.Warnings) != 2 || !strings.Contains(res.Warnings[0], `duplicate id "foot"`) ||
		!strings.HasSuffix(res.Warnings[1], "input, myWidget") {
		t.Errorf("warnings: %q", res.Warnings)
	}
	for _, rel := range []string{"index.yaml", "components/pageHeader.comp.yaml", "components/pageDiv2.comp.yaml", "components/pageScript.comp.yaml",
		"specs/input.spec.yaml", "specs/myWidget.spec.yaml"} {
		if !slices.Contains(res.Written, rel) {
			t.Errorf("%s not written: %v", rel, res.Written)
		}
	}
	// The second id="foot" cannot be kept, so it is left out of the expectation.
	original := strings.Replace(foreignPage, `<div id="foot">`, `<div>`, 1)
	for _, release := range []bool{false, true} {
		sameDOM(t, original, build(t, dir, release))
	}
	if t.Failed() {
		t.Log(read(t, filepath.Join(dir, "components", "pageMain.comp.yaml")))
	}
}

func TestStylesAndUnrepresentableHead(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	writeFiles(t, src, map[string]string{"page.html": `<html><head><link rel="stylesheet" href="a.css"><style>p{}</style></head>
<body>loose<style>b{}</style><svg viewBox="0 0 1 1"></svg></body></html>`})
	res := doImport(t, filepath.Join(src, "page.html"), dir)
	all := strings.Join(res.Warnings, "\n")
	for _, want := range []string{"a.css", "imported.css", "loose"} {
		if !strings.Contains(all, want) {
			t.Errorf("no warning mentioning %s in:\n%s", want, all)
		}
	}
	if got := read(t, filepath.Join(dir, "styles", "imported.css")); got != "p{}\nb{}" {
		t.Errorf("imported.css = %q", got)
	}
	build(t, dir, false)
	if _, err := Import(filepath.Join(src, "page.html"), dir); err == nil {
		t.Error("a second import overwrote files")
	}
}

// Markup the Standard library rejects must still build, unchanged.
func TestNonConformingHTML(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	page := `<!DOCTYPE html><html><head></head><body><div><span><div align="center">x</div></span></div>` +
		`<section><span><p>y</p></span><ul>loose<div></div></ul></section>` +
		`<aside><input disabled="disabled" type="nope" size="big"><my-el data-x="1"><b>z</b></my-el><font color="red">f</font></aside>` +
		`<div><svg viewbox="0 0 1 1"><foreignObject></foreignObject><path d="M0"/></svg></div></body></html>`
	writeFiles(t, src, map[string]string{"page.html": page})
	res := doImport(t, filepath.Join(src, "page.html"), dir)
	got := build(t, dir, false)
	// Inline SVG comes back through the svg package, with its real spellings.
	if !strings.Contains(got, `<svg viewBox="0 0 1 1">`) {
		t.Fatalf("SVG attribute names should survive, warnings %q:\n%s", res.Warnings, got)
	}
	sameDOM(t, page, got)
}

func TestInvalidHeadAndBodyAttributes(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	writeFiles(t, src, map[string]string{"page.html": `<html><head><meta http-equiv="content-language" content="en">
<script defer="yes" src="a.js" data-2x="1"></script></head><body bgcolor="red" onload="go()"></body></html>`})
	res := doImport(t, filepath.Join(src, "page.html"), dir)
	all := strings.Join(res.Warnings, "\n")
	for _, want := range []string{"http-equiv", "defer", "data-2x", "bgcolor"} {
		if !strings.Contains(all, want) {
			t.Errorf("no warning mentioning %s in:\n%s", want, all)
		}
	}
	build(t, dir, false)
}

func TestOddInput(t *testing.T) {
	for name, src := range map[string]string{
		"empty":            "",
		"garbage":          "<<<>\x00\xff</p></div>",
		"frameset":         "<frameset><frame></frameset>",
		"unclosed marker":  "<body><!--yd:a {}--><!--yd-slot:x-->",
		"stray end":        "<body><!--yd:a {}--><!--/yd--><!--/yd-->",
		"bad inputs":       `<body><p data-yd="a" data-yd-in="nope">`,
		"truncated inputs": `<body><p data-yd="a" data-yd-in='{"k":['>`,
		"no name":          `<body><p data-yd-in="{}">`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"in.html": src})
			_, _ = Import(filepath.Join(dir, "in.html"), filepath.Join(dir, "out")) // must not panic
		})
	}
}

func TestWhitespace(t *testing.T) {
	for in, want := range map[string]string{
		"<div>  a \n\t b  </div>":                    "<div>a b</div>",
		"<div> <p>a</p> <p>b</p> </div>":             "<div><p>a</p><p>b</p></div>",
		"<p><b>a</b> \n <i>b</i></p>":                "<p><b>a</b> <i>b</i></p>",
		"<p>x <b> a </b> y</p>":                      "<p>x <b> a </b> y</p>",
		"<p><b>a</b> <!--c--> <i>b</i></p>":          "<p><b>a</b> <!--c--> <i>b</i></p>",
		"<div><pre>  a\n  b </pre></div>":            "<div><pre>  a\n  b </pre></div>",
		"<div><textarea> a </textarea></div>":        "<div><textarea> a </textarea></div>",
		"<p>a&nbsp; &nbsp;</p>":                      "<p>a\u00a0 \u00a0</p>",
		"<div><span>a</span> <div></div></div>":      "<div><span>a</span><div></div></div>",
		"<div><style> a  { } </style> <p></p></div>": "<div><style> a  { } </style><p></p></div>",
	} {
		body := child(child(canonical(t, "<body>"+in), atom.Html), atom.Body)
		var b strings.Builder
		for _, c := range children(body) {
			if err := html.Render(&b, c); err != nil {
				t.Fatal(err)
			}
		}
		if b.String() != want {
			t.Errorf("%q: got %q, want %q", in, b.String(), want)
		}
	}
}

func TestNames(t *testing.T) {
	for _, c := range []struct {
		in, out string
		ok      bool
	}{
		{"div", "div", true},
		{"data-product-id", "dataProductId", true},
		{"aria-label", "ariaLabel", true},
		{"http-equiv", "httpEquiv", true},
		{"my-widget", "myWidget", true},
		{"data-2x", "data-2x", true},
		{"data-a-", "data-a-", true},
		{"viewBox", "viewBox", false},
	} {
		out, ok := camel(c.in)
		if out != c.out || ok != c.ok {
			t.Errorf("camel(%q) = %q, %v; want %q, %v", c.in, out, ok, c.out, c.ok)
		}
		if ok && kebab(out) != c.in {
			t.Errorf("%q does not survive: %q", c.in, kebab(out))
		}
	}
}

func TestAttributeValues(t *testing.T) {
	im := &importer{}
	spec, _ := im.spec("input", "input")
	attrs, relaxed := im.attributes(spec, []html.Attribute{
		{Key: "required"}, {Key: "value"}, {Key: "data-t", Val: "${a} $${b}"},
		{Key: "a", Val: "5"}, {Key: "b", Val: "true"}, {Key: "c", Val: "null"}, {Key: "d", Val: "1.0"},
		{Key: "e", Val: "2026-01-01"}, {Key: "disabled", Val: "disabled"}, {Key: "f", Val: "plain text"},
		{Key: "$if", Val: "x"},
	}, true)
	if !relaxed {
		t.Error("undeclared attributes must relax the Spec")
	}
	got := yamlText(attrs)
	want := `required: true
value: ""
dataT: $${a} $$${b}
a: "5"
b: "true"
c: "null"
d: "1.0"
e: "2026-01-01"
disabled: disabled
f: plain text
`
	if got != want {
		t.Errorf("got:\n%swant:\n%s", got, want)
	}
	if len(im.warnings) != 1 {
		t.Errorf("warnings: %q", im.warnings)
	}
}

// Whatever the text, what is encoded must decode to the same string.
func TestStringsSurviveEncoding(t *testing.T) {
	for _, s := range []string{
		"", " ", "\n", "a\n", "a\n\n", "\n a", "  a\n b", "a \nb", "a\n\tb", "a\r\nb", "a\n  b\n", "<<", "~", "yes",
		"0x1A", ".5", "- a", "a: b", "a #b", "{a}", "[a", "*a", "&a", "!a", "|", ">", "%a", "@a", "`a", "'", `"`,
		"a\u0085b", "a\u2028b", "\ufeffa", "\x01", "\x7f", "emoji \U0001F600", "a\n---\nb", "...",
		strings.Repeat("long words ", 40), strings.Repeat("line\n", 3) + strings.Repeat("x ", 100),
	} {
		data, err := encode(single("k", sequenceOf(str(s))))
		if err != nil {
			t.Errorf("%q: %v", s, err)
			continue
		}
		var out map[string][]any
		if err := yaml.Unmarshal(data, &out); err != nil || len(out["k"]) != 1 || out["k"][0] != s {
			t.Errorf("%q: decoded %#v (%v) from:\n%s", s, out["k"], err, data)
		}
	}
}

func sequenceOf(n ...*yaml.Node) *yaml.Node {
	s := sequence()
	s.Content = n
	return s
}

func TestCompilerLimits(t *testing.T) {
	roundTrip := func(t *testing.T, page string) {
		src, dir := t.TempDir(), t.TempDir()
		writeFiles(t, src, map[string]string{"page.html": page})
		doImport(t, filepath.Join(src, "page.html"), dir)
		sameDOM(t, page, build(t, dir, false))
	}
	t.Run("pre starting with an empty line", func(t *testing.T) {
		roundTrip(t, "<!DOCTYPE html><html><head></head><body><pre>\n\nx</pre></body></html>")
	})
	t.Run("comment with two hyphens", func(t *testing.T) {
		roundTrip(t, "<!DOCTYPE html><html><head></head><body><div><!-- a -- b --></div></body></html>")
	})
}
