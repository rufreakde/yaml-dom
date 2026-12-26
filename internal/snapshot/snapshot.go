// Package snapshot takes a picture of every page of a Project and of every
// Component preview, so that a person or an AI assistant can see what a change
// did without opening a browser by hand, and so that a review can show which
// pages look different.
//
// The pictures are taken by a browser that is already on the machine (Chrome,
// Edge or Chromium), run without a window. yamldom does not bring one along.
package snapshot

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rufreakde/yaml-dom/internal/compiler"
)

// Dir is the folder the pictures are written to, beside dist.
const Dir = "snapshots"

// A size a page is pictured at.
type size struct {
	name          string
	width, height int
}

var sizes = []size{{"desktop", 1280, 1400}, {"phone", 500, 1200}}

// Options says what to picture.
type Options struct {
	Root string
	// Compare holds the pictures from before against the new ones and says
	// which pages changed.
	Compare bool
	// Browser is the program to use; found automatically when empty.
	Browser string
}

// Report is what a run did.
type Report struct {
	Browser string   `json:"browser"`
	Written []string `json:"written"`
	// The next four are filled when comparing.
	Compared  bool     `json:"compared"`
	Changed   []string `json:"changed"`
	Added     []string `json:"added"`
	Removed   []string `json:"removed"`
	Unchanged int      `json:"unchanged"`
}

// FindBrowser looks for a browser that can take pictures without a window:
// the one named by YAMLDOM_BROWSER, then Chrome, Edge and Chromium in the
// places they are usually installed.
func FindBrowser() (string, error) {
	if named := os.Getenv("YAMLDOM_BROWSER"); named != "" {
		if path, err := exec.LookPath(named); err == nil {
			return path, nil
		}
		return "", compiler.NewProblem("no-browser",
			fmt.Sprintf("YAMLDOM_BROWSER names `%s`, which cannot be started", named),
			"set the variable to the full path of Chrome, Edge or Chromium, or unset it to let yamldom look for one.",
			`YAMLDOM_BROWSER="/usr/bin/chromium" yamldom snapshot`)
	}
	names := []string{"google-chrome", "google-chrome-stable", "chrome", "chromium", "chromium-browser", "msedge", "microsoft-edge"}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	var places []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			if base != "" {
				places = append(places,
					filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
					filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
					filepath.Join(base, "Chromium", "Application", "chrome.exe"))
			}
		}
	case "darwin":
		places = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	}
	for _, place := range places {
		if _, err := os.Stat(place); err == nil {
			return place, nil
		}
	}
	return "", compiler.NewProblem("no-browser", "no browser was found to take the pictures with",
		"snapshots are taken by Chrome, Edge or Chromium, run without a window. Install one, or name the program in YAMLDOM_BROWSER.",
		`YAMLDOM_BROWSER="C:\Program Files\Google\Chrome\Application\chrome.exe" yamldom snapshot`)
}

// shot is one picture to take.
type shot struct {
	name string // pages/about, components/card
	url  string
}

// serve offers a folder over HTTP on a free port and returns its address.
func serve(dir string) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: http.FileServer(http.Dir(dir))}
	go srv.Serve(ln)
	return "http://" + ln.Addr().String(), func() { srv.Close() }, nil
}

// pages lists the pages a build wrote, from the names of its files.
func pages(written []string, label, group, base string, skipTop bool) []shot {
	var out []shot
	for _, w := range written {
		rel, ok := strings.CutPrefix(w, label+"/")
		if !ok || (rel != "index.html" && !strings.HasSuffix(rel, "/index.html")) {
			continue
		}
		address := strings.TrimSuffix(rel, "index.html")
		name := strings.Trim(address, "/")
		if name == "" {
			if skipTop {
				continue
			}
			name = "index"
		}
		out = append(out, shot{group + "/" + name, base + "/" + address})
	}
	return out
}

// Run builds the Project and its Component previews into a temporary folder,
// pictures every page at each size, and writes the pictures to snapshots/.
func Run(opt Options) (*Report, error) {
	root, err := filepath.Abs(opt.Root)
	if err != nil {
		return nil, err
	}
	browser := opt.Browser
	if browser == "" {
		if browser, err = FindBrowser(); err != nil {
			return nil, err
		}
	}
	work, err := os.MkdirTemp("", "yamldom-snapshot")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)

	site, err := compiler.BuildWith(root, compiler.Options{OutDir: filepath.Join(work, "site")})
	if err != nil {
		return nil, err
	}
	previews, err := compiler.BuildWith(root, compiler.Options{Preview: true, OutDir: filepath.Join(work, "previews")})
	if err != nil {
		return nil, err
	}
	siteURL, stopSite, err := serve(filepath.Join(work, "site"))
	if err != nil {
		return nil, err
	}
	defer stopSite()
	previewURL, stopPreviews, err := serve(filepath.Join(work, "previews"))
	if err != nil {
		return nil, err
	}
	defer stopPreviews()

	shots := append(pages(site.Written, "dist", "pages", siteURL, false),
		pages(previews.Written, compiler.PreviewDir, "components", previewURL, true)...)

	out := filepath.Join(root, Dir)
	before := map[string][]byte{}
	if opt.Compare {
		filepath.Walk(out, func(full string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(full, ".png") {
				return nil
			}
			rel, _ := filepath.Rel(out, full)
			rel = filepath.ToSlash(rel)
			if !strings.HasPrefix(rel, "changes/") {
				if raw, err := os.ReadFile(full); err == nil {
					before[rel] = raw
				}
			}
			return nil
		})
	}
	if err := os.RemoveAll(out); err != nil {
		return nil, err
	}

	type job struct {
		shot shot
		size size
		file string // relative to the snapshots folder
	}
	var jobs []job
	for _, s := range shots {
		for _, sz := range sizes {
			jobs = append(jobs, job{s, sz, s.name + "." + sz.name + ".png"})
		}
	}
	report := &Report{Browser: browser, Compared: opt.Compare, Changed: []string{}, Added: []string{}, Removed: []string{}}
	var mu sync.Mutex
	var first error
	queue := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < min(4, max(1, runtime.NumCPU()/2)); w++ {
		profile := filepath.Join(work, fmt.Sprintf("profile-%d", w))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range queue {
				target := filepath.Join(out, filepath.FromSlash(j.file))
				err := take(browser, profile, j.shot.url, target, j.size)
				mu.Lock()
				if err != nil && first == nil {
					first = err
				}
				if err == nil {
					report.Written = append(report.Written, Dir+"/"+j.file)
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	wg.Wait()
	if first != nil {
		return nil, first
	}
	sort.Strings(report.Written)

	if opt.Compare {
		seen := map[string]bool{}
		for _, j := range jobs {
			seen[j.file] = true
			old, had := before[j.file]
			if !had {
				report.Added = append(report.Added, j.file)
				continue
			}
			now, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(j.file)))
			if err != nil {
				continue
			}
			pair, differ := Differ(old, now)
			if !differ {
				report.Unchanged++
				continue
			}
			report.Changed = append(report.Changed, j.file)
			if pair != nil {
				target := filepath.Join(out, "changes", filepath.FromSlash(j.file))
				if os.MkdirAll(filepath.Dir(target), 0o755) == nil {
					if f, err := os.Create(target); err == nil {
						png.Encode(f, pair)
						f.Close()
					}
				}
			}
		}
		for file := range before {
			if !seen[file] {
				report.Removed = append(report.Removed, file)
			}
		}
		sort.Strings(report.Changed)
		sort.Strings(report.Added)
		sort.Strings(report.Removed)
	}
	return report, nil
}

// take pictures one page.
func take(browser, profile, url, target string, sz size) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser,
		"--headless", "--disable-gpu", "--hide-scrollbars", "--no-first-run", "--no-default-browser-check",
		"--force-device-scale-factor=1", "--virtual-time-budget=3000",
		"--user-data-dir="+profile,
		fmt.Sprintf("--window-size=%d,%d", sz.width, sz.height),
		"--screenshot="+target, url)
	output, err := cmd.CombinedOutput()
	if _, statErr := os.Stat(target); err != nil || statErr != nil {
		p := compiler.NewProblem("snapshot-failed", fmt.Sprintf("the browser did not take the picture of %s", url),
			"the lines above are what the browser itself said. Check that it starts from a terminal; in a container it may need a different program, named in YAMLDOM_BROWSER.",
			"yamldom snapshot")
		p.Output = strings.TrimSpace(string(output))
		return p
	}
	return nil
}

// Differ compares two pictures. It reports whether they differ by more than a
// trace (a tenth of a percent of their points, each allowed a small shift in
// colour, which lets through the grain of text rendering), and returns the two
// side by side with the changed area marked on the new one.
func Differ(before, after []byte) (image.Image, bool) {
	a, errA := png.Decode(bytes.NewReader(before))
	b, errB := png.Decode(bytes.NewReader(after))
	if errA != nil || errB != nil {
		return nil, !bytes.Equal(before, after)
	}
	ab, bb := a.Bounds(), b.Bounds()
	w, h := max(ab.Dx(), bb.Dx()), max(ab.Dy(), bb.Dy())
	changed := 0
	top, bottom, left, right := h, -1, w, -1
	far := func(x, y uint32) bool {
		d := int(x>>8) - int(y>>8)
		return d > 12 || d < -12
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var ar, ag, abl, br, bg, bbl uint32
			inA, inB := x < ab.Dx() && y < ab.Dy(), x < bb.Dx() && y < bb.Dy()
			if inA {
				ar, ag, abl, _ = a.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			}
			if inB {
				br, bg, bbl, _ = b.At(bb.Min.X+x, bb.Min.Y+y).RGBA()
			}
			if inA != inB || far(ar, br) || far(ag, bg) || far(abl, bbl) {
				changed++
				top, bottom, left, right = min(top, y), max(bottom, y), min(left, x), max(right, x)
			}
		}
	}
	if changed*1000 <= w*h {
		return nil, false
	}
	const gap = 16
	pair := image.NewRGBA(image.Rect(0, 0, ab.Dx()+gap+bb.Dx(), h))
	draw.Draw(pair, pair.Bounds(), image.NewUniform(color.RGBA{0x2b, 0x2b, 0x2b, 0xff}), image.Point{}, draw.Src)
	draw.Draw(pair, image.Rect(0, 0, ab.Dx(), ab.Dy()), a, ab.Min, draw.Src)
	off := ab.Dx() + gap
	draw.Draw(pair, image.Rect(off, 0, off+bb.Dx(), bb.Dy()), b, bb.Min, draw.Src)
	// A frame around what changed, on the new picture.
	mark := color.RGBA{0xf1, 0x4c, 0x4c, 0xff}
	for t := 0; t < 3; t++ {
		for x := max(0, left-4); x <= min(bb.Dx()-1, right+4); x++ {
			pair.Set(off+x, max(0, top-4+t), mark)
			pair.Set(off+x, min(h-1, bottom+4-t), mark)
		}
		for y := max(0, top-4); y <= min(h-1, bottom+4); y++ {
			pair.Set(off+max(0, left-4+t), y, mark)
			pair.Set(off+min(bb.Dx()-1, right+4-t), y, mark)
		}
	}
	return pair, true
}
