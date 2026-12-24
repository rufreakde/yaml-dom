package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rufreakde/yaml-dom/internal/compiler"
)

func TestFontsRoundTrip(t *testing.T) {
	write := func(dir string, files map[string]string) {
		for rel, content := range files {
			full := filepath.Join(dir, filepath.FromSlash(rel))
			os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	shared := map[string]string{
		"assets/inter.woff2":     "x",
		"assets/inter.woff":      "x",
		"components/c.comp.yaml": "$root:\n  div: x\n",
	}
	src := t.TempDir()
	write(src, shared)
	write(src, map[string]string{"index.yaml": `$import:
  c: components/c.comp.yaml
$head:
  title: Fonts
  fonts:
    - fontFamily: Inter
      src: assets/inter.woff2
      fontWeight: 100 900
    - fontFamily: Inter
      src: [assets/inter.woff2, assets/inter.woff]
      fontStyle: italic
  tokens:
    fontBody: Inter, sans-serif
$body:
  - c: {}
`})
	if _, err := compiler.Build(src, false); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if _, err := Import(filepath.Join(src, "dist", "index.html"), dst); err != nil {
		t.Fatal(err)
	}
	write(dst, shared)
	if _, err := compiler.Build(dst, false); err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(filepath.Join(src, "dist", "index.html"))
	got, _ := os.ReadFile(filepath.Join(dst, "dist", "index.html"))
	if string(want) != string(got) {
		imported, _ := os.ReadFile(filepath.Join(dst, "index.yaml"))
		t.Errorf("round trip differs\nwant %s\ngot  %s\nimported index:\n%s", want, got, imported)
	}
}

func TestInlineSVGAndMathMLRoundTrip(t *testing.T) {
	page := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Icon</title></head>` +
		`<body><p>Hi <svg viewBox="0 0 24 24" width="18" stroke-width="2" fill="none" aria-hidden="true">` +
		`<title>Mark</title><defs><linearGradient id="g" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="red"></stop></linearGradient></defs>` +
		`<a href="/x"><path d="M0 0h24" stroke-linecap="round"></path></a>` +
		`<foreignObject width="10" height="10"><p>html <b>again</b></p></foreignObject></svg></p>` +
		`<p><math display="block"><mfrac><mi>x</mi><mn>2</mn></mfrac></math></p></body></html>`
	src := t.TempDir()
	in := filepath.Join(src, "page.html")
	if err := os.WriteFile(in, []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(src, "out")
	res, err := Import(in, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range res.Warnings {
		t.Errorf("unexpected warning: %s", w)
	}
	if entries, _ := os.ReadDir(filepath.Join(out, "specs")); len(entries) != 0 {
		t.Errorf("SVG and MathML come from the Standard library; no Specs should be generated, got %d", len(entries))
	}
	cfg, _ := os.ReadFile(filepath.Join(out, "yamldom.config.yaml"))
	if string(cfg) != "stdlib:\n  - html5\n  - svg\n  - mathml\n" {
		t.Errorf("config = %q", cfg)
	}
	if _, err := compiler.Build(out, true); err != nil {
		t.Fatal(err)
	}
	built, _ := os.ReadFile(filepath.Join(out, "dist", "index.html"))
	for _, want := range []string{
		`<svg viewBox="0 0 24 24" width="18" stroke-width="2" fill="none" aria-hidden="true"><title>Mark</title>`,
		`<linearGradient id="g" gradientUnits="userSpaceOnUse"><stop offset="0" stop-color="red"></stop></linearGradient>`,
		`<a href="/x"><path d="M0 0h24" stroke-linecap="round"></path></a>`,
		`<foreignObject width="10" height="10"><p>html <b>again</b></p></foreignObject></svg>`,
		`<math display="block"><mfrac><mi>x</mi><mn>2</mn></mfrac></math>`,
	} {
		if !strings.Contains(string(built), want) {
			t.Errorf("rebuilt page is missing %s\n%s", want, built)
		}
	}
}
