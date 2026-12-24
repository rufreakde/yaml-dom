package watch

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Projects expands a folder given on the command line. A Project is itself. A
// folder that is not one stands for every Project directly inside it. The Go
// form "dir/..." stands for every Project at any depth below dir.
func Projects(dir string) ([]string, error) {
	if base, ok := cutDots(dir); ok {
		return projectsBelow(base)
	}
	if _, err := os.Stat(filepath.Join(dir, "index.yaml")); err == nil {
		return []string{dir}, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		sub := filepath.Join(dir, e.Name())
		if _, err := os.Stat(filepath.Join(sub, "index.yaml")); e.IsDir() && err == nil {
			out = append(out, sub)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s is not a Project and contains none: no index.yaml found", dir)
	}
	sort.Strings(out)
	return out, nil
}

// cutDots recognises "dir/...", a bare "..." and, on Windows, "dir\...".
func cutDots(arg string) (string, bool) {
	slashed := filepath.ToSlash(arg)
	if slashed == "..." {
		return ".", true
	}
	if base, ok := strings.CutSuffix(slashed, "/..."); ok {
		if base == "" {
			base = "/"
		}
		return filepath.FromSlash(base), true
	}
	return "", false
}

// projectsBelow finds every Project in dir and below it. It does not look inside
// a Project, which has exactly one index.yaml, nor inside output or hidden folders.
func projectsBelow(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if p != dir && (d.Name() == "dist" || d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(p, "index.yaml")); err == nil {
			out = append(out, p)
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no Project found in %s or below it: no index.yaml", dir)
	}
	sort.Strings(out)
	return out, nil
}

// RunAll watches several Projects at once. Each gets its own server, on ports
// counting up from opt.Port, because a Project's links assume it is served from
// the root of a site. Every output line is prefixed with the Project's folder name.
func RunAll(ctx context.Context, roots []string, opt Options) error {
	if opt.Out == nil {
		opt.Out = io.Discard
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var mu sync.Mutex // one line at a time, whichever Project writes it
	errs := make(chan error, len(roots))
	for i, root := range roots {
		o := opt
		if opt.Port != 0 {
			o.Port = opt.Port + i
		}
		o.Out = &prefixWriter{out: opt.Out, mu: &mu, prefix: "[" + filepath.Base(filepath.Clean(root)) + "] "}
		go func() { errs <- Run(ctx, root, o) }()
	}
	var first error
	for range roots {
		if err := <-errs; err != nil && first == nil {
			first = err
			cancel() // one Project that cannot start stops them all
		}
	}
	return first
}

// prefixWriter puts a prefix in front of every line written through it.
type prefixWriter struct {
	out    io.Writer
	mu     *sync.Mutex
	prefix string
	rest   []byte // an unfinished line
}

func (w *prefixWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.rest = append(w.rest, p...)
	for {
		i := bytes.IndexByte(w.rest, '\n')
		if i < 0 {
			return len(p), nil
		}
		if _, err := fmt.Fprintf(w.out, "%s%s\n", w.prefix, w.rest[:i]); err != nil {
			return len(p), err
		}
		w.rest = w.rest[i+1:]
	}
}
