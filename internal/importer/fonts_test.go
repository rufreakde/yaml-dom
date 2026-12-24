package importer

import (
	"os"
	"path/filepath"
	"testing"

	"yamldom/internal/compiler"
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
