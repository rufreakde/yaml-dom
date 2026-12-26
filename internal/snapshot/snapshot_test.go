package snapshot

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func picture(w, h int, paint func(img *image.RGBA)) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{0xf6, 0xf1, 0xe7, 0xff})
		}
	}
	if paint != nil {
		paint(img)
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func TestDiffer(t *testing.T) {
	plain := picture(200, 100, nil)
	if _, differ := Differ(plain, picture(200, 100, nil)); differ {
		t.Error("two equal pictures do not differ")
	}
	// The grain of text rendering: a slight shift in colour on a few points.
	grain := picture(200, 100, func(img *image.RGBA) {
		for x := 0; x < 200; x++ {
			img.Set(x, 10, color.RGBA{0xf2, 0xee, 0xe4, 0xff})
		}
	})
	if _, differ := Differ(plain, grain); differ {
		t.Error("a slight shift in colour is not a change")
	}
	block := picture(200, 100, func(img *image.RGBA) {
		for y := 20; y < 40; y++ {
			for x := 50; x < 90; x++ {
				img.Set(x, y, color.RGBA{0x1f, 0x4e, 0x5f, 0xff})
			}
		}
	})
	pair, differ := Differ(plain, block)
	if !differ || pair == nil {
		t.Fatal("a painted block is a change")
	}
	if b := pair.Bounds(); b.Dx() != 200+16+200 || b.Dy() != 100 {
		t.Errorf("the two pictures stand side by side, got %v", b)
	}
	// The changed area is framed on the new picture, the right-hand one.
	if r, g, bl, _ := pair.At(216+50-4, 30).RGBA(); r>>8 != 0xf1 || g>>8 != 0x4c || bl>>8 != 0x4c {
		t.Errorf("the change should be framed in red, got %x %x %x", r>>8, g>>8, bl>>8)
	}
	if _, differ := Differ(plain, picture(200, 160, nil)); !differ {
		t.Error("a picture of another size is a change")
	}
}

func TestPagesFromWhatWasWritten(t *testing.T) {
	written := []string{"dist/index.html", "dist/about/index.html", "dist/products/oak-stool/index.html", "dist/styles.css", "dist/assets/"}
	got := pages(written, "dist", "pages", "http://x", false)
	var names []string
	for _, s := range got {
		names = append(names, s.name+" "+s.url)
	}
	want := "pages/index http://x/|pages/about http://x/about/|pages/products/oak-stool http://x/products/oak-stool/"
	if strings.Join(names, "|") != want {
		t.Errorf("got %v", names)
	}
	// The list of Components at the top of the previews is not pictured.
	if got := pages([]string{"previews/index.html", "previews/card/index.html"}, "previews", "components", "http://y", true); len(got) != 1 || got[0].name != "components/card" {
		t.Errorf("got %v", got)
	}
}

func TestNamedBrowserThatDoesNotExist(t *testing.T) {
	t.Setenv("YAMLDOM_BROWSER", "yamldom-no-such-browser")
	_, err := FindBrowser()
	if err == nil || !strings.Contains(err.Error(), "cannot be started") || !strings.Contains(err.Error(), "help: ") {
		t.Errorf("a Problem with a help is expected, got %v", err)
	}
}

// Takes real pictures when a browser is installed; skipped otherwise.
func TestSnapshotsOfARealProject(t *testing.T) {
	if _, err := FindBrowser(); err != nil {
		t.Skip("no browser on this machine")
	}
	root := filepath.Join(t.TempDir(), "site")
	files := map[string]string{
		"index.yaml":                "$import:\n  card: components/card.comp.yaml\n$head:\n  title: Probe\n$body:\n  - card:\n      title: Oak Stool\n",
		"pages/about.page.yaml":     "$import:\n  card: components/card.comp.yaml\n$body:\n  - card:\n      title: About\n",
		"components/card.comp.yaml": "$inputs:\n  title: string\n$preview:\n  default: { title: Oak Stool }\n  long: { title: A much longer title than usual, $width: 200 }\n$root:\n  article:\n    - h2: ${title}\n",
	}
	for rel, text := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(text), 0o644)
	}
	report, err := Run(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"snapshots/components/card.desktop.png", "snapshots/components/card.phone.png", "snapshots/pages/about.desktop.png",
		"snapshots/pages/about.phone.png", "snapshots/pages/index.desktop.png", "snapshots/pages/index.phone.png"}
	if strings.Join(report.Written, " ") != strings.Join(want, " ") {
		t.Fatalf("written: %v", report.Written)
	}
	for _, dir := range []string{"dist", "previews"} {
		if _, err := os.Stat(filepath.Join(root, dir)); err == nil {
			t.Errorf("taking pictures must not leave a %s folder in the Project", dir)
		}
	}

	// Nothing changed: nothing is reported.
	report, err = Run(Options{Root: root, Compare: true})
	if err != nil || len(report.Changed)+len(report.Added)+len(report.Removed) != 0 || report.Unchanged != 6 {
		t.Fatalf("the same Project pictured twice should compare equal: %+v %v", report, err)
	}
	// One page changes: only its pictures are reported.
	index := filepath.Join(root, "index.yaml")
	os.WriteFile(index, []byte(strings.Replace(files["index.yaml"], "Oak Stool", "A completely different and much longer headline", 1)), 0o644)
	report, err = Run(Options{Root: root, Compare: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(report.Changed, " ") != "pages/index.desktop.png pages/index.phone.png" || report.Unchanged != 4 {
		t.Errorf("only the Index changed: %+v", report)
	}
	if _, err := os.Stat(filepath.Join(root, "snapshots", "changes", "pages", "index.desktop.png")); err != nil {
		t.Error("the before-and-after picture of the changed page is missing")
	}
}
