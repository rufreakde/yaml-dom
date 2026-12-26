// Package compiler turns a yamldom Project into HTML: it loads the Project and
// what it imports, expands Components and Features into Elements checked
// against their Specs, and writes the Documents, styles and scripts to dist.
package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Result reports what a build wrote.
type Result struct {
	Written []string
	// Problems is everything the run reported. When the build succeeded these
	// are warnings only.
	Problems Problems
	// Warnings holds the warnings on one line each.
	Warnings []string
	// Sources are folders outside the Project that the build read: its local
	// Packages. A watcher follows them as well as the Project itself.
	Sources []string
}

type document struct {
	file *File
	name string // first part of generated ids
	out  string // folder below dist, "" for the Index
	sc   *Scope
	// A preview page: of one Component with its sets of Inputs, or, with no
	// Component, the list of them all.
	preview bool
	comp    *File
	sets    []previewSet
	listing []string
}

// Build compiles the Project in root into root/dist. The output is built in a
// staging folder and swapped in only when the whole build succeeds, so a failed
// build leaves the previous dist untouched.
func Build(root string, release bool) (*Result, error) {
	return BuildWith(root, Options{Release: release})
}

// Options adjusts a build.
type Options struct {
	Release bool
	// HookCache is a folder where preprocessor output is kept between builds.
	// A hook is run again only when a file in its source folder has changed.
	HookCache string
	// OutDir, if set, receives the output in place of <project>/dist, and
	// nothing is written into the Project (apart from a missing Pin).
	OutDir string
	// Preview builds the preview pages of the Components in place of the site.
	Preview bool
}

// BuildWith is Build with Options.
func BuildWith(root string, opt Options) (*Result, error) {
	release := opt.Release
	res := &Result{}
	p, err := loadProject(root, true)
	if p == nil {
		return res, AsProblems(err)
	}
	if err != nil {
		res.finish(p, err)
		return res, res.Problems
	}
	cache, _ := cacheRoot()
	for dir := range p.packages {
		if !within(dir, p.Root) && (cache == "" || !within(dir, cache)) {
			res.Sources = append(res.Sources, dir)
		}
	}
	sort.Strings(res.Sources)
	dist, staging := filepath.Join(p.Root, "dist"), filepath.Join(p.Root, ".dist-build")
	if opt.OutDir != "" {
		dist, staging = opt.OutDir, opt.OutDir+"-build"
	}
	b := newBuilder(p, release, staging)
	b.hookCache = opt.HookCache
	b.preview = opt.Preview
	if opt.Preview {
		b.label = PreviewDir
	}
	if err = res.finish(p, b.build(res)); err != nil {
		os.RemoveAll(staging)
		res.Written = nil
		return res, err
	}
	if err := swapDir(staging, dist); err != nil {
		return res, AsProblems(err)
	}
	return res, nil
}

// finish records what the run reported and tells whether it failed.
func (res *Result) finish(p *Project, err error) error {
	res.Problems, err = p.outcome(err)
	res.Warnings = nil
	for _, pr := range res.Problems {
		if pr.Severity == Warning {
			res.Warnings = append(res.Warnings, pr.Summary())
		}
	}
	return err
}

func within(dir, parent string) bool {
	rel, err := filepath.Rel(parent, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// swapDir replaces to with from. A file in to may be open for a moment while a
// watch server is reading it, so the swap is retried briefly.
func swapDir(from, to string) error {
	var err error
	for try := 0; try < 10; try++ {
		if err = os.RemoveAll(to); err == nil {
			if err = os.Rename(from, to); err == nil {
				return nil
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	return err
}

func newBuilder(p *Project, release bool, distDir string) *builder {
	return &builder{p: p, release: release, usedSeen: map[*File]bool{}, scripts: map[*File]string{}, distDir: distDir, label: "dist"}
}

func (b *builder) build(res *Result) error {
	docs, err := b.documents()
	if b.preview {
		docs, err = b.previewDocuments()
	}
	if err != nil {
		return err
	}
	if !b.preview { // the folder check is about the site, not about previews
		if err := b.p.walk(); err != nil {
			b.p.catch(err)
		}
	}
	if err := os.RemoveAll(b.distDir); err != nil {
		return err
	}
	write := func(rel, content string) error {
		if b.p.offline {
			return nil // an editor only wants the Problems
		}
		full := filepath.Join(b.distDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		res.Written = append(res.Written, b.label+"/"+rel)
		return os.WriteFile(full, []byte(content), 0o644)
	}
	for _, d := range docs {
		html, err := b.renderDoc(d)
		if err != nil {
			b.p.catch(err)
			continue
		}
		if err := write(path.Join(d.out, "index.html"), html); err != nil {
			return err
		}
	}
	css, err := b.styles()
	if err != nil {
		b.p.catch(err)
	}
	if err := write("styles.css", css); err != nil {
		return err
	}
	written := map[string]bool{}
	for c, href := range b.scripts {
		if href == "" || b.p.offline {
			continue
		}
		if !written[href] {
			written[href] = true
			res.Written = append(res.Written, b.label+"/"+href)
		}
		// A script may import its neighbours (import "./helper.js"). Files in
		// the same top folder that need no preprocessing are copied alongside,
		// so those imports resolve in the browser.
		top := strings.SplitN(c.Top["$script"].Value, "/", 2)[0]
		err := filepath.WalkDir(filepath.Join(c.Base, top), func(full string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if _, hooked := b.p.Config.Preprocess[path.Ext(full)]; hooked {
				return nil
			}
			rel, _ := filepath.Rel(c.Base, full)
			rel = filepath.ToSlash(rel)
			if written[rel] {
				return nil
			}
			written[rel] = true
			out := filepath.Join(b.distDir, filepath.FromSlash(rel))
			if _, err := os.Stat(out); err == nil {
				return nil
			}
			raw, err := os.ReadFile(full)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				return err
			}
			res.Written = append(res.Written, b.label+"/"+rel)
			return os.WriteFile(out, raw, 0o644)
		})
		if err != nil {
			return err
		}
	}
	if src := filepath.Join(b.p.Root, "assets"); dirExists(src) && !b.p.offline {
		if err := os.CopyFS(filepath.Join(b.distDir, "assets"), os.DirFS(src)); err != nil {
			return err
		}
		res.Written = append(res.Written, b.label+"/assets/")
	}
	sort.Strings(res.Written)
	return nil
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// documents lists every Document: the Index, then each Page (one per item for a
// looped Page). Pages are found in pages/; nothing imports them.
func (b *builder) documents() ([]*document, error) {
	p := b.p
	docs := []*document{{file: p.Index, name: "index", sc: &Scope{vars: p.Index.Data, state: p.State, p: p}}}
	p.outputs = []output{{"/", "index.yaml"}}
	var rels []string
	pagesDir := filepath.Join(p.Root, "pages")
	if dirExists(pagesDir) {
		err := filepath.WalkDir(pagesDir, func(full string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(full, ".page.yaml") {
				rel, _ := filepath.Rel(p.Root, full)
				rels = append(rels, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(rels)
	seen := map[string]string{"": "index.yaml"}
	for _, rel := range rels {
		f, err := p.load(rel)
		if err != nil {
			if err != errReported {
				for _, pr := range AsProblems(err) {
					pr.HasReplace, pr.Replace = false, ""
					if pr.Example == "" {
						pr.example("pages/%s", path.Base(rel))
					}
					p.report(pr.file(rel, filepath.Join(p.Root, filepath.FromSlash(rel))))
				}
			}
			continue
		}
		base := &Scope{vars: f.Data, state: p.State, p: p}
		scopes := []*Scope{base}
		if each := f.Top["$each"]; each != nil {
			const example = "$each: product in ${products}\n$path: products/${product.id}"
			m := eachRe.FindStringSubmatch(each.Value)
			if m == nil {
				p.report(f.prob(each, "each-form", "`$each` must read `item in ${list}`").label("not in that form").
					help("name one item, then the list it comes from. A Page with `$each` is written once per item.").example(example))
				continue
			}
			if f.Top["$path"] == nil {
				p.report(f.prob(each, "page-loop-path", "a Page with `$each` needs `$path`").label("no $path beside it").
					help("the Page is written once per item, so each copy needs its own address. Build it from something that differs per item.").
					example("$each: %s in ${%s}\n$path: %s/${%s.id}", m[1], m[2], f.Name, m[1]))
				continue
			}
			lv, err := p.lookup(f, base, each, m[2])
			if err != nil {
				p.catch(err)
				continue
			}
			items, ok := lv.([]any)
			if !ok && lv != Missing {
				p.report(notAList(f, each, m[2], lv))
				continue
			}
			p.knowPeers(items)
			scopes = scopes[:0]
			for _, it := range items {
				scopes = append(scopes, base.child(m[1], it))
			}
		}
		for _, sc := range scopes {
			out := f.Name
			pn := f.Top["$path"]
			if pn != nil {
				v, err := p.eval(f, sc, pn)
				if err != nil {
					p.catch(err)
					break
				}
				out = strings.Trim(path.Clean("/"+text(v)), "/")
			}
			if other, dup := seen[out]; dup {
				pr := prob("output-clash", "the address `/%s` would be written twice: %s produces it as well", out, other)
				if pn != nil {
					pr.in(f, f.span(pn)).label("same address again")
				} else {
					pr.file(f.Rel, f.Path)
				}
				p.report(pr.help("every page needs an address of its own. Give this Page a `$path` that differs; in a looped Page, build it from a value that differs per item.").
					example("$path: %s-2", out))
				break
			}
			seen[out] = f.Rel
			p.outputs = append(p.outputs, output{"/" + out + "/", f.Rel})
			docs = append(docs, &document{file: f, name: f.Name, out: out, sc: sc})
		}
	}
	return docs, nil
}

func (b *builder) renderDoc(d *document) (string, error) {
	if d.preview {
		return b.renderPreview(d)
	}
	dc := &docCtx{ids: map[string]bool{}, usedSet: map[*File]bool{}}
	ex := &ectx{doc: dc, path: []string{d.name}, counters: map[string]int{}}
	bodyN := d.file.Top["$body"]
	if bodyN == nil {
		return "", prob("body-missing", "`%s` has no `$body`", d.file.Rel).file(d.file.Rel, d.file.Path).
			help("`$body` is what the page shows: a list of Components and Features.").example(useExample)
	}
	body := &Element{Tag: "body"}
	list := bodyN
	if bodyN.Kind == yaml.MappingNode && get(bodyN, "$content") == nil && len(bodyN.Content) > 0 && d.file.Imports[bodyN.Content[0].Value] != nil {
		// A use written without its "- ": the most common slip in a body.
		return "", d.file.prob(bodyN, "uses-shape", "expected a list of Components and Features").label("not a list item").
			help("what %s shows is a list: each use starts on its own line with `- `.", d.file.Kind.a()).
			example("$body:\n  - %s:", bodyN.Content[0].Value)
	}
	if bodyN.Kind == yaml.MappingNode {
		el, err := b.element(&yaml.Node{Kind: yaml.ScalarNode, Value: "body"}, withoutKey(bodyN, "$content"), d.file, d.sc, nil)
		if err != nil {
			return "", err
		}
		body.Attrs = el.Attrs
		list = get(bodyN, "$content")
	}
	var err error
	if body.Children, err = b.uses(list, d.file, d.sc, ex, nil); err != nil {
		return "", err
	}
	prefix := ""
	if d.out != "" {
		prefix = strings.Repeat("../", strings.Count(d.out, "/")+1)
	}
	lines, htmlAttrs, err := b.head(d, dc, prefix)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n")
	(&Element{Tag: "html", Attrs: htmlAttrs}).render(&sb)
	out := strings.TrimSuffix(sb.String(), "</html>")
	// Only the head is laid out on separate lines: whitespace inside the body is
	// significant, so it is emitted exactly as expanded.
	return out + "\n<head>\n" + strings.Join(lines, "\n") + "\n</head>\n" + renderAll([]Node{body}) + "\n</html>\n", nil
}

func withoutKey(n *yaml.Node, key string) *yaml.Node {
	c := &yaml.Node{Kind: yaml.MappingNode, Line: n.Line}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value != key {
			c.Content = append(c.Content, n.Content[i], n.Content[i+1])
		}
	}
	return c
}

type headItems struct {
	list *yaml.Node
	f    *File
	sc   *Scope
}

// head builds the lines of <head>. A Page's $head starts from the Index's and
// overrides it key by key; meta merges per entry.
func (b *builder) head(d *document, dc *docCtx, prefix string) ([]string, []Attr, error) {
	scalars := map[string]string{}
	var metaNames []string
	meta := map[string]string{}
	var links, scripts headItems
	var metaLists []headItems
	gen := func(attrs ...Attr) []Attr { // marks what the compiler added, for the importer
		if !b.release {
			attrs = append(attrs, Attr{Name: "data-yd-gen", Bare: true})
		}
		return attrs
	}
	var tokens, fontFaces []string
	reset := false

	headKeys := []string{"title", "lang", "dir", "charset", "meta", "link", "script", "base", "reset", "tokens", "fonts"}
	indexOnly := func(f *File, k *yaml.Node) bool {
		if f.Kind == KindIndex {
			return true
		}
		b.p.report(f.prob(k, "head-index-only", "`%s` is set only in the Index", k.Value).label("in a Page").
			help("`%s` applies to every page of the site, so it is declared once, under `$head` in index.yaml. A Page inherits it.", k.Value).
			example("# index.yaml\n$head:\n  %s:%s", k.Value, map[string]string{"reset": " true", "tokens": "\n    brand: \"#0a5\"", "fonts": "\n    - fontFamily: Inter\n      src: assets/fonts/inter.woff2"}[k.Value]))
		return false
	}
	apply := func(n *yaml.Node, f *File, sc *Scope) {
		if n == nil {
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			switch k.Value {
			case "title", "lang", "dir", "charset", "base":
				x, err := b.p.eval(f, sc, v)
				if err != nil {
					b.p.catch(err)
					continue
				}
				scalars[k.Value] = text(x)
			case "meta":
				if v.Kind == yaml.SequenceNode { // list form: any attributes
					metaLists = append(metaLists, headItems{v, f, sc})
					continue
				}
				for j := 0; j+1 < len(v.Content); j += 2 {
					x, err := b.p.eval(f, sc, v.Content[j+1])
					if err != nil {
						b.p.catch(err)
						continue
					}
					name := v.Content[j].Value
					if _, ok := meta[name]; !ok {
						metaNames = append(metaNames, name)
					}
					meta[name] = text(x)
				}
			case "link":
				links = headItems{v, f, sc}
			case "script":
				scripts = headItems{v, f, sc}
			case "tokens":
				if !indexOnly(f, k) {
					continue
				}
				for j := 0; j+1 < len(v.Content); j += 2 {
					tokens = append(tokens, "--"+b.p.htmlName(v.Content[j].Value)+":"+v.Content[j+1].Value)
				}
			case "reset":
				if !indexOnly(f, k) {
					continue
				}
				if err := v.Decode(&reset); err != nil {
					b.p.report(f.prob(v, "reset-value", "`reset` is true or false").label("neither").
						help("`reset: true` adds yamldom's fixed baseline (no body margin, border-box sizing). It cannot be customised; leave the line out to go without.").
						replace("true"))
				}
			case "fonts":
				if !indexOnly(f, k) {
					continue
				}
				for _, item := range v.Content {
					face, err := b.fontFace(f, item, prefix)
					if err != nil {
						b.p.catch(err)
						continue
					}
					fontFaces = append(fontFaces, face)
				}
			default:
				b.p.report(f.prob(k, "head-key", "`%s` is not something `$head` can hold", k.Value).label("unknown key").
					help("`$head` may hold %s.", nameList("", headKeys)).suggest(k.Value, headKeys, "$head:\n  title: Home\n  lang: en\n  # %s is one of the keys"))
			}
		}
	}
	idx := b.p.Index
	apply(idx.Top["$head"], idx, &Scope{vars: idx.Data, state: b.p.State, p: b.p})
	if d.file != idx {
		apply(d.file.Top["$head"], d.file, d.sc)
	}

	var lines []string
	add := func(e *Element) { lines = append(lines, "  "+renderAll([]Node{e})) }
	if v := scalars["charset"]; v != "" {
		add(&Element{Tag: "meta", Attrs: []Attr{{Name: "charset", Value: v}}})
	}
	if v, ok := scalars["title"]; ok {
		add(&Element{Tag: "title", Children: []Node{Text(v)}})
	}
	for _, name := range metaNames {
		add(&Element{Tag: "meta", Attrs: []Attr{{Name: "name", Value: name}, {Name: "content", Value: meta[name]}}})
	}
	if v := scalars["base"]; v != "" {
		add(&Element{Tag: "base", Attrs: []Attr{{Name: "href", Value: v}}})
	}
	items := func(h headItems, tag string) error {
		if h.list == nil {
			return nil
		}
		for _, item := range h.list.Content {
			el, err := b.element(&yaml.Node{Kind: yaml.ScalarNode, Value: tag, Line: item.Line}, item, h.f, h.sc, nil)
			if err != nil {
				b.p.catch(err)
				continue
			}
			if rel, _ := el.attr("rel"); tag == "link" && strings.Contains(rel, "stylesheet") {
				b.p.report(h.f.prob(item, "stylesheet-in-head", "a stylesheet cannot be linked from `$head`").label("a stylesheet").
					help("yamldom has no page-wide styles: every stylesheet belongs to one Component and reaches only that. Name it in the Component; for values the whole site shares, use `tokens`.").
					example("# components/card.comp.yaml\n$style: styles/card.css\n\n# index.yaml\n$head:\n  tokens:\n    brand: \"#0a5\""))
				continue
			}
			add(el)
		}
		return nil
	}
	for _, ml := range metaLists {
		if err := items(ml, "meta"); err != nil {
			return nil, nil, err
		}
	}
	if err := items(links, "link"); err != nil {
		return nil, nil, err
	}
	if reset {
		add(&Element{Tag: "style", Attrs: gen(), Children: []Node{Text(ResetCSS)}})
	}
	if len(fontFaces) > 0 {
		add(&Element{Tag: "style", Attrs: gen(), Children: []Node{Text(strings.Join(fontFaces, ""))}})
	}
	if len(tokens) > 0 {
		add(&Element{Tag: "style", Attrs: gen(), Children: []Node{Text(":root{" + strings.Join(tokens, ";") + "}")}})
	}
	styled := false
	for _, c := range dc.used {
		styled = styled || c.Top["$style"] != nil
	}
	if styled {
		add(&Element{Tag: "link", Attrs: gen(Attr{Name: "rel", Value: "stylesheet"}, Attr{Name: "href", Value: prefix + "styles.css"})})
	}
	loaded := map[string]bool{}
	for _, c := range dc.used {
		href, err := b.script(c)
		if err != nil {
			return nil, nil, err
		}
		if href != "" && !loaded[href] { // Components may share one script
			loaded[href] = true
			add(&Element{Tag: "script", Attrs: gen(Attr{Name: "type", Value: "module"}, Attr{Name: "src", Value: prefix + href})})
		}
	}
	if err := items(scripts, "script"); err != nil {
		return nil, nil, err
	}
	var htmlAttrs []Attr
	for _, k := range []string{"lang", "dir"} {
		if v := scalars[k]; v != "" {
			htmlAttrs = append(htmlAttrs, Attr{Name: k, Value: v})
		}
	}
	return lines, htmlAttrs, nil
}

// ResetCSS is the fixed page-wide baseline that `reset: true` in $head emits.
// It is the only document-wide styling besides Design tokens and fonts, and a
// Project cannot change it: there are no global stylesheets.
const ResetCSS = "*,*::before,*::after{box-sizing:border-box}body{margin:0}"

const fontExample = "fonts:\n  - fontFamily: Inter\n    src: assets/fonts/inter.woff2\n    fontWeight: 400"

var fontFormats = map[string]string{".woff2": "woff2", ".woff": "woff", ".ttf": "truetype", ".otf": "opentype"}

// fontFace writes one fonts entry as an @font-face rule. Its keys are the CSS
// descriptors in camelCase. src is a font file, or a list of them: a local one
// must be under assets/, which is what gets copied to dist.
func (b *builder) fontFace(f *File, item *yaml.Node, prefix string) (string, error) {
	if item.Kind != yaml.MappingNode {
		return "", f.prob(item, "font-shape", "a `fonts` entry is a map describing one font file").label("not a map").
			help("each entry names the family and the file, with the @font-face descriptors in camelCase.").example(fontExample)
	}
	var decls []string
	has := map[string]bool{}
	for i := 0; i+1 < len(item.Content); i += 2 {
		k, v := item.Content[i], item.Content[i+1]
		has[k.Value] = true
		switch k.Value {
		case "fontFamily":
			decls = append(decls, `font-family:"`+v.Value+`"`)
		case "src":
			files := []*yaml.Node{v}
			if v.Kind == yaml.SequenceNode {
				files = v.Content
			}
			var srcs []string
			for _, n := range files {
				url := n.Value
				if !strings.Contains(url, "://") && !strings.HasPrefix(url, "/") {
					if !strings.HasPrefix(path.Clean(url), "assets/") {
						return "", f.prob(n, "font-outside-assets", "the font file `%s` must be under `assets/`", url).label("outside assets/").
							help("only the `assets/` folder is copied into the built site, so a font anywhere else would be missing there. Move the file.").
							replace("assets/fonts/" + path.Base(url))
					}
					if _, err := os.Stat(filepath.Join(b.p.Root, filepath.FromSlash(url))); err != nil {
						pr := f.prob(n, "font-not-found", "the font file `%s` does not exist", url).label("no such file")
						var names []string
						if entries, err := os.ReadDir(filepath.Join(b.p.Root, filepath.FromSlash(path.Dir(url)))); err == nil {
							for _, e := range entries {
								names = append(names, path.Join(path.Dir(url), e.Name()))
							}
						}
						if best := closest(url, names); best != "" {
							return "", pr.help("the path is read from the folder that holds index.yaml. Did you mean `%s`?", best).replace(best)
						}
						return "", pr.help("the path is read from the folder that holds index.yaml. Put the font file there.").example(fontExample)
					}
					url = prefix + url
				}
				src := `url("` + url + `")`
				if format := fontFormats[strings.ToLower(path.Ext(n.Value))]; format != "" {
					src += ` format("` + format + `")`
				}
				srcs = append(srcs, src)
			}
			decls = append(decls, "src:"+strings.Join(srcs, ","))
		default:
			decls = append(decls, b.p.htmlName(k.Value)+":"+v.Value)
		}
	}
	if !has["fontFamily"] || !has["src"] {
		return "", f.prob(item, "font-incomplete", "a `fonts` entry needs both `fontFamily` and `src`").label("one of the two is missing").
			help("`fontFamily` is the name your styles refer to; `src` is the font file.").example(fontExample)
	}
	return "@font-face{" + strings.Join(decls, ";") + "}", nil
}

// process turns a project file into outPath, through the preprocessor hook for
// its extension if there is one. It reports false, with a warning, when the
// hook's tool is not installed.
func (b *builder) process(base, rel, outPath string) (bool, error) {
	in := filepath.Join(base, filepath.FromSlash(rel))
	if _, err := os.Stat(in); err != nil {
		pr := prob("asset-not-found", "`%s` does not exist", rel).label("no such file")
		var names []string
		if entries, err := os.ReadDir(filepath.Dir(in)); err == nil {
			for _, e := range entries {
				names = append(names, path.Join(path.Dir(rel), e.Name()))
			}
		}
		if best := closest(rel, names); best != "" {
			return false, pr.help("the path is read from the folder that holds index.yaml. Did you mean `%s`?", best).replace(best)
		}
		return false, pr.help("the path is read from the folder that holds index.yaml (or, inside a Package, its exports.yaml). Create the file, or correct the path.").
			example("$style: styles/card.css")
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return false, err
	}
	tpl, hooked := b.p.Config.Preprocess[path.Ext(rel)]
	if !hooked {
		raw, err := os.ReadFile(in)
		if err != nil {
			return false, err
		}
		return true, os.WriteFile(outPath, raw, 0o644)
	}
	fields := strings.Fields(tpl)
	if b.p.offline {
		return false, nil // an editor runs no commands
	}
	if _, err := exec.LookPath(fields[0]); err != nil {
		b.p.report(prob("tool-missing", "`%s` is not installed, so `%s` files are left out of the site", fields[0], path.Ext(rel)).warning().
			help("yamldom.config.yaml hands `%s` files to `%s`, which is not on this computer. Install it and build again.", path.Ext(rel), fields[0]).
			example("# yamldom.config.yaml\npreprocess:\n  %s: %s", path.Ext(rel), tpl))
		return false, nil
	}
	cached := ""
	if b.hookCache != "" {
		cached = filepath.Join(b.hookCache, hookKey(tpl, base, rel))
		if raw, err := os.ReadFile(cached); err == nil {
			return true, os.WriteFile(outPath, raw, 0o644)
		}
	}
	for i, fld := range fields {
		fields[i] = strings.NewReplacer("${in}", in, "${out}", outPath).Replace(fld)
	}
	if out, err := exec.Command(fields[0], fields[1:]...).CombinedOutput(); err != nil {
		return false, prob("hook-failed", "`%s` failed on `%s`", fields[0], rel).label("this file").output(string(out)).
			help("the lines above are what `%s` itself said. Fix what it names in %s. yamldom runs the command exactly as `preprocess` in yamldom.config.yaml gives it.", fields[0], rel).
			example("%s", strings.Join(fields, " "))
	}
	if cached != "" {
		if raw, err := os.ReadFile(outPath); err == nil && os.MkdirAll(b.hookCache, 0o755) == nil {
			os.WriteFile(cached, raw, 0o644)
		}
	}
	return true, nil
}

// hookKey names the cached output of one hook run. It changes when the command
// changes or when any file in the source's top folder (styles/, scripts/)
// changes, since a stylesheet or script may import its neighbours.
func hookKey(command, base, rel string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00", command, base, rel)
	top := filepath.Join(base, strings.SplitN(rel, "/", 2)[0])
	filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				fmt.Fprintf(h, "%s\x00%d\x00%d\x00", p, info.ModTime().UnixNano(), info.Size())
			}
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

// script processes a Component's $script once and returns its path below dist,
// or "" if it has none or was skipped.
func (b *builder) script(c *File) (string, error) {
	n := c.Top["$script"]
	if n == nil {
		return "", nil
	}
	if href, done := b.scripts[c]; done {
		return href, nil
	}
	href := n.Value
	if _, hooked := b.p.Config.Preprocess[path.Ext(href)]; hooked {
		href = strings.TrimSuffix(href, path.Ext(href)) + ".js"
	}
	ok, err := b.process(c.Base, n.Value, filepath.Join(b.distDir, filepath.FromSlash(href)))
	if err != nil {
		return "", c.locate(n, err)
	}
	if !ok {
		href = ""
	}
	b.scripts[c] = href
	return href, nil
}

// styles merges the stylesheets of every used Component into one file, each
// wrapped in an @scope rule keyed on the Component root. The files are not parsed.
func (b *builder) styles() (string, error) {
	tmp, err := os.MkdirTemp("", "yamldom")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	owner := map[string]*File{}
	var styled []*File
	for _, c := range b.usedAll {
		n := c.Top["$style"]
		if n == nil {
			continue
		}
		key := filepath.Join(c.Base, filepath.FromSlash(n.Value))
		if o := owner[key]; o != nil {
			return "", c.prob(n, "style-shared", "`%s` already belongs to %s", n.Value, o.Rel).label("second owner").
				help("a stylesheet has exactly one Component, which is what keeps its rules from reaching anything else. Give this Component a stylesheet of its own; put what both share into `tokens`.").
				example("$style: styles/%s.css", c.Name)
		}
		owner[key] = c
		styled = append(styled, c)
	}
	// Each stylesheet may start an external tool, so they are processed side
	// by side; the output keeps the order in which the Components were used.
	rules := make([]string, len(styled))
	errs := make([]error, len(styled))
	limit := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, c := range styled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			n := c.Top["$style"]
			out := filepath.Join(tmp, fmt.Sprintf("%d.css", i))
			ok, err := b.process(c.Base, n.Value, out)
			if err != nil {
				errs[i] = c.locate(n, err)
				return
			}
			if !ok {
				return
			}
			css, err := os.ReadFile(out)
			if err != nil {
				errs[i] = err
				return
			}
			// The lower limit stops the rules at nested Component roots, so a
			// Component's styles never reach what is placed in its Slots.
			rules[i] = fmt.Sprintf("@scope ([data-yd=%q]) to (:scope [data-yd]) {\n%s\n}\n", c.Name, strings.TrimSpace(string(css)))
		}()
	}
	wg.Wait()
	for _, err := range errs {
		b.p.catch(err)
	}
	return strings.Join(rules, ""), nil
}
