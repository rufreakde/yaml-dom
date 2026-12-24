// Package watch serves a Project's dist folder and rebuilds it whenever a
// source file changes, reloading the pages open in a browser.
package watch

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rufreakde/yaml-dom/internal/compiler"
)

// Options configures Run.
type Options struct {
	Port     int           // 0 picks a free port
	Out      io.Writer     // where status lines and errors go
	Interval time.Duration // how often the sources are checked; default 300ms
	OnReady  func(url string)
	// Direct serves the build from a temporary folder and writes no dist
	// folder into the Project.
	Direct bool
}

type session struct {
	root, dist string
	out        io.Writer
	extra      []string // Package folders outside the Project
	cache      string   // preprocessor output kept between builds
	outDir     string   // where builds go in direct mode; "" means <project>/dist
	lastWarn   string

	mu      sync.Mutex
	clients map[chan struct{}]bool
}

// Run builds the Project, serves dist over HTTP and rebuilds on every change
// until ctx is cancelled. A failed build is printed and the last good build
// keeps being served.
func Run(ctx context.Context, root string, opt Options) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if opt.Interval <= 0 {
		opt.Interval = 300 * time.Millisecond
	}
	if opt.Out == nil {
		opt.Out = io.Discard
	}
	s := &session{root: root, dist: filepath.Join(root, "dist"), out: opt.Out, clients: map[chan struct{}]bool{}}

	if s.cache, err = os.MkdirTemp("", "yamldom-watch"); err != nil {
		return err
	}
	defer os.RemoveAll(s.cache)
	if opt.Direct {
		s.outDir = filepath.Join(s.cache, "site")
		s.dist = s.outDir
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", opt.Port))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: s.handler()}
	go srv.Serve(ln)
	defer srv.Close()
	url := "http://" + strings.Replace(ln.Addr().String(), "127.0.0.1", "localhost", 1)
	fmt.Fprintf(s.out, "watching %s\nserving  %s\n", root, url)
	if opt.Direct {
		fmt.Fprintln(s.out, "direct mode: nothing is written to dist/")
	}

	s.rebuild()
	snap := s.scan()
	if opt.OnReady != nil {
		opt.OnReady(url)
	}
	tick := time.NewTicker(opt.Interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
		next := s.scan()
		changed := diff(snap, next)
		if len(changed) == 0 {
			continue
		}
		// Wait until an editor or a tool has finished writing.
		for {
			time.Sleep(opt.Interval / 3)
			again := s.scan()
			if len(diff(next, again)) == 0 {
				break
			}
			changed = diff(snap, again)
			next = again
		}
		for _, c := range changed {
			if rel, err := filepath.Rel(root, c); err == nil && !strings.HasPrefix(rel, "..") {
				c = rel
			}
			s.logf("changed %s", filepath.ToSlash(c))
		}
		s.rebuild()
		snap = s.scan() // a build may itself write a Pin into a source file
	}
}

func (s *session) logf(format string, a ...any) {
	fmt.Fprintf(s.out, "[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, a...))
}

// rebuild runs one build. Preprocessor hooks (SCSS, TypeScript, …) are part of
// a build, so they run here like in `yamldom build`.
func (s *session) rebuild() {
	start := time.Now()
	res, err := compiler.BuildWith(s.root, compiler.Options{HookCache: filepath.Join(s.cache, "hooks"), OutDir: s.outDir})
	if res != nil {
		if warn := strings.Join(res.Warnings, "\n"); warn != s.lastWarn { // not repeated on every save
			for _, w := range res.Warnings {
				s.logf("warning: %s", w)
			}
			s.lastWarn = warn
		}
		if err == nil {
			s.extra = res.Sources
		}
	}
	if err != nil {
		s.logf("error: %v", err)
		return
	}
	s.logf("built %d files in %s", len(res.Written), time.Since(start).Round(time.Millisecond))
	s.mu.Lock()
	for ch := range s.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	s.mu.Unlock()
}

type stamp struct {
	mod  time.Time
	size int64
}

// scan records every source file: the Project, minus its output and hidden
// folders, plus the local Packages it imports.
func (s *session) scan() map[string]stamp {
	out := map[string]stamp{}
	for _, dir := range append([]string{s.root}, s.extra...) {
		filepath.WalkDir(dir, func(full string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if full != dir && (d.Name() == "dist" || d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			if info, err := d.Info(); err == nil {
				out[full] = stamp{info.ModTime(), info.Size()}
			}
			return nil
		})
	}
	return out
}

// diff lists the files added, removed or modified between two scans.
func diff(a, b map[string]stamp) []string {
	var out []string
	for p, sb := range b {
		if sa, ok := a[p]; !ok || sa != sb {
			out = append(out, p)
		}
	}
	for p := range a {
		if _, ok := b[p]; !ok {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

const eventsPath = "/__yamldom/events"

// reloadScript is added to every HTML page the server sends. It is never
// written to dist.
const reloadScript = `<script>new EventSource("` + eventsPath + `").onmessage = () => location.reload()</script>`

func (s *session) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(eventsPath, s.events)
	mux.HandleFunc("/", s.file)
	return mux
}

func (s *session) file(w http.ResponseWriter, r *http.Request) {
	clean := path.Clean("/" + r.URL.Path)
	full := filepath.Join(s.dist, filepath.FromSlash(clean))
	info, err := os.Stat(full)
	if err == nil && info.IsDir() {
		if !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, clean+"/", http.StatusFound)
			return
		}
		full = filepath.Join(full, "index.html")
		_, err = os.Stat(full)
	}
	if err != nil {
		http.Error(w, "404: "+clean+" is not in dist", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if !strings.HasSuffix(full, ".html") {
		http.ServeFile(w, r, full)
		return
	}
	raw, err := os.ReadFile(full)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page := string(raw)
	if i := strings.LastIndex(page, "</body>"); i >= 0 {
		page = page[:i] + reloadScript + page[i:]
	} else {
		page += reloadScript
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, page)
}

// events is a server-sent event stream: one message after each successful build.
func (s *session) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, "retry: 500\n\n")
	flusher.Flush()
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.clients[ch] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "data: reload\n\n")
			flusher.Flush()
		}
	}
}
