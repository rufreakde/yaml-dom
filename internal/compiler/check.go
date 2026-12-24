package compiler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// depthLimit is the deepest folder nesting allowed: 10, or the config's depth,
// or YAML_DOM_PROJ_DEPTH, which overrides both.
func (p *Project) depthLimit() (int, error) {
	limit := 10
	if p.Config.Depth > 0 {
		limit = p.Config.Depth
	}
	if env := os.Getenv("YAML_DOM_PROJ_DEPTH"); env != "" {
		n, err := strconv.Atoi(env)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("YAML_DOM_PROJ_DEPTH must be a positive number, got %q", env)
		}
		limit = n
	}
	return limit, nil
}

// walk is the folder check. Imports decide what is built; the walk only
// verifies the layout: one index.yaml, every yamldom file in its folder, and
// nesting within the depth limit. A .yaml file that nothing uses is a warning.
// It must run after every Page has been loaded.
func (p *Project) walk() error {
	limit, err := p.depthLimit()
	if err != nil {
		return err
	}
	exported := map[string]bool{}
	if raw, err := os.ReadFile(filepath.Join(p.Root, "exports.yaml")); err == nil {
		exports, err := parseExports(raw)
		if err != nil {
			return fmt.Errorf("exports.yaml: %w", err)
		}
		for _, e := range exports {
			if _, _, err := kindOf(filepath.ToSlash(filepath.Clean(e[1]))); err != nil {
				return fmt.Errorf("exports.yaml: %q: %w", e[0], err)
			}
			full := filepath.Join(p.Root, filepath.FromSlash(e[1]))
			if _, err := os.Stat(full); err != nil {
				return fmt.Errorf("exports.yaml: %q: %s does not exist", e[0], e[1])
			}
			exported[full] = true
		}
	}
	return filepath.WalkDir(p.Root, func(full string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(p.Root, full)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if rel == "dist" || strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(full, "exports.yaml")); err == nil {
				return filepath.SkipDir // a Package of its own, checked when imported
			}
			if depth := strings.Count(rel, "/") + 1; depth > limit {
				return fmt.Errorf("%s is nested %d levels deep; the limit is %d (set depth in yamldom.config.yaml or YAML_DOM_PROJ_DEPTH)", rel, depth, limit)
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".yaml") || rel == "yamldom.config.yaml" || rel == "exports.yaml" || rel == "index.yaml" {
			return nil
		}
		if d.Name() == "index.yaml" {
			return fmt.Errorf("%s: a Project has exactly one index.yaml", rel)
		}
		if _, _, err := kindOf(rel); err != nil {
			return err
		}
		if p.files[full] == nil && !exported[full] {
			p.warn("%s is not used by anything", rel)
		}
		return nil
	})
}

// Check validates the Project without writing anything into it: the build runs
// into a temporary folder, and a missing Pin is an error instead of being added.
func Check(root string) (*Result, error) {
	res := &Result{}
	p, err := loadProject(root, false)
	if err != nil {
		return res, err
	}
	tmp, err := os.MkdirTemp("", "yamldom-check")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(tmp)
	b := newBuilder(p, false, tmp)
	err = b.build(&Result{})
	res.Warnings = p.Warnings
	return res, err
}
