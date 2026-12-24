package watch

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The test binary doubles as a preprocessor: "<binary> -copy-helper in out"
// upper-cases a file. It stands in for sass or esbuild, so the hook path is
// exercised without depending on either being installed.
func TestMain(m *testing.M) {
	if len(os.Args) == 4 && os.Args[1] == "-copy-helper" {
		raw, err := os.ReadFile(os.Args[2])
		if err == nil {
			err = os.WriteFile(os.Args[3], bytes.ToUpper(raw), 0o644)
		}
		if err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

type harness struct {
	t      *testing.T
	dir    string
	url    string
	out    *syncBuffer
	reload chan struct{}
}

func start(t *testing.T, files map[string]string) *harness {
	t.Helper()
	h := &harness{t: t, dir: t.TempDir(), out: &syncBuffer{}, reload: make(chan struct{}, 16)}
	for rel, content := range files {
		h.write(rel, content)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, h.dir, Options{Out: h.out, Interval: 40 * time.Millisecond, OnReady: func(u string) { ready <- u }})
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	select {
	case h.url = <-ready:
	case err := <-done:
		t.Fatalf("watch stopped: %v", err)
	case <-time.After(20 * time.Second):
		t.Fatal("watch did not start")
	}
	// Listen for reloads the way a browser page does.
	req, _ := http.NewRequestWithContext(ctx, "GET", h.url+eventsPath, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	connected := make(chan struct{})
	go func() {
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			switch {
			case strings.HasPrefix(sc.Text(), "retry:"):
				close(connected)
			case sc.Text() == "data: reload":
				h.reload <- struct{}{}
			}
		}
	}()
	<-connected
	return h
}

func (h *harness) write(rel, content string) {
	h.t.Helper()
	full := filepath.Join(h.dir, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(full), 0o755)
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) get(p string) (int, string) {
	h.t.Helper()
	resp, err := http.Get(h.url + p)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func (h *harness) waitReload() {
	h.t.Helper()
	select {
	case <-h.reload:
	case <-time.After(20 * time.Second):
		h.t.Fatalf("no reload was sent\n%s", h.out.String())
	}
}

func (h *harness) waitOutput(part string) {
	h.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !strings.Contains(h.out.String(), part) {
		if time.Now().After(deadline) {
			h.t.Fatalf("output never contained %q\n%s", part, h.out.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func page(title string) string {
	return "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: { title: " + title + " }\n"
}

const comp = "$inputs:\n  title: string\n$root:\n  main:\n    - h1: ${title}\n"

func TestWatchRebuildsReloadsAndKeepsTheLastGoodBuild(t *testing.T) {
	h := start(t, map[string]string{"index.yaml": page("First"), "components/c.comp.yaml": comp})

	code, body := h.get("/")
	if code != 200 || !strings.Contains(body, "<h1>First</h1>") || !strings.Contains(body, reloadScript) {
		t.Fatalf("first page: %d\n%s", code, body)
	}
	if raw, _ := os.ReadFile(filepath.Join(h.dir, "dist", "index.html")); bytes.Contains(raw, []byte("EventSource")) {
		t.Error("the reload script must not be written to dist")
	}

	h.write("index.yaml", page("Second"))
	h.waitReload()
	if _, body := h.get("/"); !strings.Contains(body, "<h1>Second</h1>") {
		t.Fatalf("the change was not built:\n%s", body)
	}
	h.waitOutput("changed index.yaml\n")

	// A mistake is printed, and the last good build stays up.
	h.write("components/c.comp.yaml", strings.Replace(comp, "h1:", "blink:", 1))
	h.waitOutput("`blink` is not an Element")
	h.waitOutput("--> components/c.comp.yaml:5:")
	if code, body := h.get("/"); code != 200 || !strings.Contains(body, "<h1>Second</h1>") {
		t.Fatalf("a failed build should leave the last good one served: %d\n%s", code, body)
	}

	h.write("components/c.comp.yaml", strings.Replace(comp, "h1:", "h2:", 1))
	h.waitReload()
	if _, body := h.get("/"); !strings.Contains(body, "<h2>Second</h2>") {
		t.Fatalf("the fix was not built:\n%s", body)
	}

	// A new Page appears without restarting.
	h.write("pages/about.page.yaml", page("About"))
	h.waitReload()
	if code, body := h.get("/about/"); code != 200 || !strings.Contains(body, "<h1>About</h1>") && !strings.Contains(body, "<h2>About</h2>") {
		t.Fatalf("new page: %d\n%s", code, body)
	}
	if code, _ := h.get("/nope"); code != 404 {
		t.Errorf("a missing file should be 404, got %d", code)
	}
}

func TestWatchRunsPreprocessorHooks(t *testing.T) {
	self, err := os.Executable()
	if err != nil || strings.Contains(self, " ") {
		t.Skip("the test binary's path cannot be used as a hook command")
	}
	hook := filepath.ToSlash(self) + " -copy-helper ${in} ${out}"
	h := start(t, map[string]string{
		"yamldom.config.yaml":    "preprocess:\n  .ts: " + hook + "\n  .scss: " + hook + "\n",
		"index.yaml":             page("Hooks"),
		"components/c.comp.yaml": "$style: styles/c.scss\n$script: scripts/c.ts\n" + comp,
		"scripts/c.ts":           "let a = 1\n",
		"scripts/helper.ts":      "export const b = 2\n",
		"styles/c.scss":          "h1 { color: red }\n",
		"styles/_partial.scss":   "x\n",
	})

	// The script is served under its compiled name and the page points at it.
	if _, body := h.get("/"); !strings.Contains(body, `src="scripts/c.js"`) || !strings.Contains(body, `href="styles.css"`) {
		t.Fatalf("page does not reference the processed files:\n%s", body)
	}
	if code, body := h.get("/scripts/c.js"); code != 200 || body != "LET A = 1\n" {
		t.Fatalf("script: %d %q", code, body)
	}
	if _, body := h.get("/styles.css"); !strings.Contains(body, "H1 { COLOR: RED }") || !strings.Contains(body, "@scope") {
		t.Fatalf("stylesheet: %q", body)
	}

	h.write("scripts/c.ts", "let a = 2\n")
	h.waitReload()
	if _, body := h.get("/scripts/c.js"); body != "LET A = 2\n" {
		t.Fatalf("the script change was not processed: %q", body)
	}

	h.write("styles/c.scss", "h1 { color: blue }\n")
	h.waitReload()
	if _, body := h.get("/styles.css"); !strings.Contains(body, "COLOR: BLUE") {
		t.Fatalf("the style change was not processed: %q", body)
	}

	// A file only another script or stylesheet imports still triggers a build.
	h.write("styles/_partial.scss", "y\n")
	h.waitReload()
	h.write("scripts/helper.ts", "export const b = 3\n")
	h.waitReload()
}

func TestRunAllWatchesSeveralProjects(t *testing.T) {
	parent := t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		for rel, content := range map[string]string{"index.yaml": page(name), "components/c.comp.yaml": comp} {
			full := filepath.Join(parent, name, filepath.FromSlash(rel))
			os.MkdirAll(filepath.Dir(full), 0o755)
			os.WriteFile(full, []byte(content), 0o644)
		}
	}
	os.MkdirAll(filepath.Join(parent, "notes"), 0o755) // not a Project: ignored

	roots, err := Projects(parent)
	if err != nil || len(roots) != 2 || filepath.Base(roots[0]) != "alpha" || filepath.Base(roots[1]) != "beta" {
		t.Fatalf("Projects(parent) = %v, %v", roots, err)
	}
	if one, _ := Projects(roots[0]); len(one) != 1 || one[0] != roots[0] {
		t.Fatalf("a Project stands for itself, got %v", one)
	}
	if _, err := Projects(filepath.Join(parent, "notes")); err == nil {
		t.Fatal("a folder with no Project should be an error")
	}

	out := &syncBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	urls := make(chan string, 2)
	done := make(chan error, 1)
	go func() {
		done <- RunAll(ctx, roots, Options{Out: out, Interval: 40 * time.Millisecond, OnReady: func(u string) { urls <- u }})
	}()
	defer func() {
		cancel()
		<-done
	}()
	seen := map[string]bool{}
	for range roots {
		select {
		case u := <-urls:
			resp, err := http.Get(u + "/")
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			for _, name := range []string{"alpha", "beta"} {
				if strings.Contains(string(body), "<h1>"+name+"</h1>") {
					seen[name] = true
				}
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("not every Project started\n%s", out.String())
		}
	}
	if !seen["alpha"] || !seen["beta"] {
		t.Fatalf("each Project should be served on its own address, saw %v", seen)
	}
	for _, want := range []string{"[alpha] serving", "[beta] serving", "[alpha] [", "[beta] ["} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output is missing %q\n%s", want, out.String())
		}
	}
}

func TestProjectsGoStylePattern(t *testing.T) {
	root := t.TempDir()
	mk := func(rel string) {
		full := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte("x"), 0o644)
	}
	mk("sites/a/index.yaml")
	mk("sites/group/b/index.yaml")
	mk("sites/group/deeper/still/c/index.yaml")
	mk("sites/a/pages/sub/other.txt")
	mk("sites/a/dist/index.yaml")   // output: never a Project
	mk("sites/.cache/x/index.yaml") // hidden: skipped
	mk("sites/node_modules/y/index.yaml")

	rel := func(paths []string) string {
		var out []string
		for _, p := range paths {
			r, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(r))
		}
		return strings.Join(out, " ")
	}
	sites := filepath.Join(root, "sites")

	// Plain folder: Projects directly inside only.
	direct, err := Projects(sites)
	if err != nil || rel(direct) != "sites/a" {
		t.Errorf("Projects(sites) = %q, %v", rel(direct), err)
	}
	// Go form: every Project at any depth.
	patterns := []string{sites + "/..."}
	if filepath.Separator == '\\' {
		// Only Windows separates with a backslash; elsewhere it is part of a name.
		patterns = append(patterns, sites+`\...`)
	}
	for _, pattern := range patterns {
		all, err := Projects(pattern)
		if err != nil || rel(all) != "sites/a sites/group/b sites/group/deeper/still/c" {
			t.Errorf("Projects(%q) = %q, %v", pattern, rel(all), err)
		}
	}
	// On a Project itself, the pattern is that Project.
	one, err := Projects(filepath.Join(sites, "a") + "/...")
	if err != nil || rel(one) != "sites/a" {
		t.Errorf("pattern on a Project = %q, %v", rel(one), err)
	}
	if _, err := Projects(filepath.Join(root, "sites", "a", "pages") + "/..."); err == nil {
		t.Error("a pattern that matches no Project should be an error")
	}
}

func TestWatchDirectWritesNoDist(t *testing.T) {
	dir := t.TempDir()
	for rel, content := range map[string]string{"index.yaml": page("Direct"), "components/c.comp.yaml": comp} {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(content), 0o644)
	}
	out := &syncBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, dir, Options{Out: out, Direct: true, Interval: 40 * time.Millisecond, OnReady: func(u string) { ready <- u }})
	}()
	var url string
	select {
	case url = <-ready:
	case <-time.After(20 * time.Second):
		t.Fatal("watch did not start")
	}
	get := func() string {
		resp, err := http.Get(url + "/")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return string(body)
	}
	if body := get(); !strings.Contains(body, "<h1>Direct</h1>") {
		t.Fatalf("direct mode should serve the build:\n%s", body)
	}
	os.WriteFile(filepath.Join(dir, "index.yaml"), []byte(page("Changed")), 0o644)
	deadline := time.Now().Add(20 * time.Second)
	for !strings.Contains(get(), "<h1>Changed</h1>") {
		if time.Now().After(deadline) {
			t.Fatalf("the change was not served\n%s", out.String())
		}
		time.Sleep(40 * time.Millisecond)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != "index.yaml" && e.Name() != "components" {
			t.Errorf("direct mode wrote %q into the Project", e.Name())
		}
	}
	cancel()
	<-done
}
