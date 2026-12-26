package compiler

import (
	"io/fs"
	"os"
	"path"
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
			return 0, prob("depth-env", "YAML_DOM_PROJ_DEPTH must be a whole number above zero, and it is `%s`", env).
				help("the variable overrides how deep folders may nest. Set it to a number, or unset it to use the config or the default of 10.").
				example("YAML_DOM_PROJ_DEPTH=12 yamldom build")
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
	if full := filepath.Join(p.Root, "exports.yaml"); true {
		if raw, err := p.read(full); err == nil {
			ef := source("exports.yaml", full, raw)
			exports, err := parseExports(ef, raw)
			p.catch(err)
			for _, e := range exports {
				rel := filepath.ToSlash(filepath.Clean(e.path.Value))
				if _, _, err := kindOf(rel); err != nil {
					p.catch(ef.locate(e.path, err))
					continue
				}
				target := filepath.Join(p.Root, filepath.FromSlash(e.path.Value))
				if _, err := os.Stat(target); err != nil {
					p.report(ef.prob(e.path, "export-not-found", "`%s` is exported but does not exist", e.path.Value).label("no such file").
						help("an exports.yaml offers files of this folder to others. Create the file, correct the path, or drop the line.").
						example("$export:\n  %s: components/%s.comp.yaml", e.name.Value, e.name.Value))
					continue
				}
				exported[target] = true
			}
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
			if rel == "dist" || rel == "previews" || rel == "snapshots" || strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(full, "exports.yaml")); err == nil {
				return filepath.SkipDir // a Package of its own, checked when imported
			}
			if depth := strings.Count(rel, "/") + 1; depth > limit {
				p.report(prob("too-deep", "`%s` is nested %d folders deep, and the limit is %d", rel, depth, limit).file(rel, full).
					help("deep nesting makes a Project hard to find your way in. Flatten the folders, or raise the limit with `depth` in yamldom.config.yaml.").
					example("# yamldom.config.yaml\ndepth: %d", depth))
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".yaml") || rel == "yamldom.config.yaml" || rel == "exports.yaml" || rel == "index.yaml" {
			return nil
		}
		if d.Name() == "index.yaml" {
			p.report(prob("second-index", "`%s` is a second index.yaml, and a Project has exactly one", rel).file(rel, full).
				help("index.yaml is the main page of the whole Project. Another page is a Page file in pages/; a separate site is a Project in its own folder, outside this one.").
				example("pages/%s.page.yaml", path.Base(path.Dir(rel))))
			return nil
		}
		if _, _, err := kindOf(rel); err != nil {
			pr := AsProblems(err)[0]
			pr.HasReplace, pr.Replace = false, ""
			if pr.Example == "" {
				pr.example("%s", fileTypesFolder(rel)+"/"+path.Base(rel))
			}
			p.report(pr.file(rel, full))
			return nil
		}
		if f := p.files[full]; f == nil && !exported[full] {
			p.report(prob("unused-file", "`%s` is not used by anything", rel).warning().file(rel, full).
				help("nothing imports this file, so it is not part of the site. Import it where it is needed, or delete it.").
				example("$import:\n  %s: %s", strings.SplitN(path.Base(rel), ".", 2)[0], rel))
		}
		return nil
	})
}

// fileTypesFolder is the folder a file belongs in, going by its ending.
func fileTypesFolder(rel string) string {
	for _, t := range fileTypes {
		if strings.HasSuffix(rel, t.suffix) {
			return t.folder
		}
	}
	return "components"
}

// Check validates the Project without writing anything into it: the build runs
// into a temporary folder, and a missing Pin is an error instead of being added.
func Check(root string) (*Result, error) {
	res := &Result{}
	p, err := loadProject(root, false)
	if p == nil {
		return res, AsProblems(err)
	}
	if err == nil {
		tmp, terr := os.MkdirTemp("", "yamldom-check")
		if terr != nil {
			return res, AsProblems(terr)
		}
		defer os.RemoveAll(tmp)
		err = newBuilder(p, false, tmp).build(&Result{})
	}
	res.Problems, err = p.outcome(err)
	return res, err
}
