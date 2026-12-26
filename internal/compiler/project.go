package compiler

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"gopkg.in/yaml.v3"
)

// Config is yamldom.config.yaml.
type Config struct {
	Depth      int               `yaml:"depth"`
	Stdlib     []string          `yaml:"stdlib"`
	Names      map[string]string `yaml:"names"`
	Preprocess map[string]string `yaml:"preprocess"`
}

// Kind is the layer a file belongs to.
type Kind int

const (
	KindIndex Kind = iota
	KindPage
	KindComp
	KindFeature
	KindData
	KindSpec
	KindQuery
)

// a is the kind with its article: "an Index", "a Page".
func (k Kind) a() string {
	if k == KindIndex {
		return "an Index"
	}
	return "a " + k.String()
}

func (k Kind) String() string {
	return [...]string{"Index", "Page", "Component", "Feature", "Data file", "Spec", "Query file"}[k]
}

var fileTypes = []struct {
	suffix, folder string
	kind           Kind
}{
	{".page.yaml", "pages", KindPage},
	{".comp.yaml", "components", KindComp},
	{".feature.yaml", "features", KindFeature},
	{".data.yaml", "data", KindData},
	{".spec.yaml", "specs", KindSpec},
	{".query.yaml", "data", KindQuery},
}

var allowedKeys = map[Kind]map[string]bool{
	KindIndex:   {"$import": true, "$state": true, "$head": true, "$body": true},
	KindPage:    {"$import": true, "$head": true, "$body": true, "$each": true, "$path": true},
	KindComp:    {"$import": true, "$style": true, "$script": true, "$inputs": true, "$root": true, "$preview": true},
	KindFeature: {"$import": true, "$script": true, "$inputs": true, "$content": true},
	KindQuery:   {"$db": true, "$query": true},
	KindSpec:    {"$name": true, "$void": true, "$categories": true, "$attributes": true, "$content": true},
}

// InputDecl is one entry of $inputs.
type InputDecl struct {
	Name       string
	Type       string
	Enum       []string
	Default    any
	HasDefault bool
	Optional   bool
}

// File is one loaded yamldom file.
type File struct {
	Rel      string // slash path from Base; used in messages
	Path     string // the file on disk
	Base     string // the Project or Package folder the file belongs to
	External bool   // part of an imported Package: cannot read State
	Kind     Kind
	Name     string // file name without its suffix
	Top      map[string]*yaml.Node
	Imports  map[string]*File // Components and Features by import name
	Packages map[string]*Package
	Data     map[string]any   // Data files by import name
	Value    any              // content of a Data file
	Specs    map[string]*Spec // custom Specs by import name
	Spec     *Spec            // content of a Spec file
	Inputs   []InputDecl
	Slots    map[string]bool
	// Broken holds the import names that failed to load. Their Problem is
	// reported once, where it is; uses of the name stay quiet.
	Broken map[string]bool
	// deps are the files this one imports, for telling what a change reaches.
	deps    []*File
	lines   []string
	loading bool
	broken  bool
}

// Package is an imported folder with an exports.yaml.
type Package struct {
	Dir     string
	Members map[string]*File
}

// Project is a loaded project: its config, Index, State and every imported file.
type Project struct {
	Root     string
	Config   Config
	Index    *File
	State    map[string]any
	files    map[string]*File
	packages map[string]*Package
	lib      *library            // html5
	libs     map[string]*library // every Standard library package
	enabled  map[string]bool     // the packages this Project lists under stdlib
	// writePins lets a build add the hash to an unpinned remote import; a check
	// never writes and fails instead.
	writePins bool
	// offline is set while serving an editor: nothing is fetched and no
	// command is run.
	offline bool
	// read reads a source file. An editor replaces it to supply unsaved text.
	read func(string) ([]byte, error)

	probMu   sync.Mutex
	problems []*Problem
	reported map[string]bool
	pending  []*valErr
	peers    map[uintptr][]any
	// maybeEmpty holds "always empty" warnings back until the run is over;
	// fieldFound lists the places where the field did turn up.
	// usedBy records where each Component and Feature is used, and outputs
	// the pages the Project writes; both are kept only for an editor.
	usedBy  map[*File][]string
	outputs []output
	// inputUses records, for an editor, a few values each Input was given.
	inputUses  map[*File]map[string][]InputUse
	maybeEmpty map[string]*Problem
	fieldFound map[string]bool
}

// output is one page a Project writes.
type output struct{ address, file string }

// errReported stands for a failure whose Problem is already recorded.
var errReported = errors.New("already reported")

// source is a file that is not a yamldom File proper (the config, an
// exports.yaml) but in which a Problem can be placed.
func source(rel, full string, raw []byte) *File {
	return &File{Rel: rel, Path: full, lines: strings.Split(string(raw), "\n")}
}

var yamlLineRe = regexp.MustCompile(`line (\d+): (.*)`)

// yamlProblem turns a YAML parser error into a Problem with advice.
func yamlProblem(f *File, err error) *Problem {
	msg := strings.TrimPrefix(err.Error(), "yaml: ")
	line := 0
	if m := yamlLineRe.FindStringSubmatch(msg); m != nil {
		line, _ = strconv.Atoi(m[1])
		msg = m[2]
	}
	pr := prob("yaml-syntax", "this is not valid YAML: %s", msg)
	switch {
	case strings.Contains(msg, "mapping values are not allowed"):
		pr.help("a value on this line or the one before contains a colon followed by a space, which YAML reads as a new key. Put the value in quotes.").
			example(`title: "Sale: 20%% off"`)
	case strings.Contains(msg, "did not find expected ',' or"):
		pr.help("inside `{ … }` or `[ … ]` a `${…}` must be quoted, because `{` and `}` mean something there.").
			example(`- card: { title: "${product.name}" }`)
	case strings.Contains(msg, "did not find expected key"), strings.Contains(msg, "indicator"), strings.Contains(msg, "indentation"):
		pr.help("the indentation does not line up. Entries of one map or list start in the same column, two spaces deeper than what they belong to.").
			example("$body:\n  - card:\n      title: Oak Stool\n      price: 129")
	case strings.Contains(msg, "cannot start any token"):
		pr.help("a value starts with a character YAML keeps for itself (`@`, `%%`, a backtick), or a tab is used to indent. Quote the value, and indent with spaces.").
			example(`label: "@home"`)
	case strings.Contains(msg, "could not find expected ':'"):
		pr.help("a key has no colon after it, or a quoted text is not closed on the line before.").
			example(`title: "Oak Stool"`)
	default:
		pr.help("YAML could not read the file here. Check the quotes and the indentation on this line and the one above.").
			example("card:\n  title: \"Oak Stool\"")
	}
	if line > 0 {
		src := f.line(line)
		indent := len(src) - len(strings.TrimLeft(src, " "))
		return pr.in(f, span{line, indent + 1, max(1, len([]rune(strings.TrimSpace(src))))})
	}
	return pr.file(f.Rel, f.Path)
}

// skeleton is the smallest valid file of each kind, shown when a file has the
// wrong shape.
var skeleton = map[Kind]string{
	KindIndex:   "$import:\n  hero: components/hero.comp.yaml\n$head:\n  title: Home\n$body:\n  - hero:\n      title: Welcome",
	KindPage:    "$import:\n  hero: components/hero.comp.yaml\n$head:\n  title: About\n$body:\n  - hero:\n      title: About us",
	KindComp:    "$inputs:\n  title: string\n$root:\n  section:\n    - h1: ${title}",
	KindFeature: "$import:\n  card: components/card.comp.yaml\n$inputs:\n  title: string\n$content:\n  - card:\n      title: ${title}",
	KindQuery:   "$db: data/shop.sqlite\n$query: SELECT name, price FROM products",
	KindSpec:    "$name: my-widget\n$attributes:\n  size: number",
}

func loadProject(root string, writePins bool) (*Project, error) {
	return loadProjectWith(root, func(p *Project) { p.writePins = writePins })
}

func loadProjectWith(root string, setup func(*Project)) (*Project, error) {
	libs, err := standardLibrary()
	if err != nil {
		return nil, err
	}
	lib := libs["html5"]
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	p := &Project{Root: root, files: map[string]*File{}, packages: map[string]*Package{}, lib: lib, libs: libs,
		enabled: map[string]bool{"html5": true}, read: os.ReadFile, reported: map[string]bool{}, peers: map[uintptr][]any{},
		maybeEmpty: map[string]*Problem{}, fieldFound: map[string]bool{}}
	setup(p)
	p.loadConfig()
	if _, err := p.read(filepath.Join(root, "index.yaml")); err != nil {
		return p, prob("no-index", "`%s` is not a Project: it has no index.yaml", filepath.Base(root)).
			help("a Project is a folder with an index.yaml, its main page. Run yamldom inside such a folder, or create one.").
			example("yamldom init %s", filepath.Base(root))
	}
	idx, err := p.load("index.yaml")
	if err != nil {
		return p, err
	}
	p.Index = idx
	p.State = map[string]any{}
	if n := idx.Top["$state"]; n != nil {
		if err := n.Decode(&p.State); err != nil {
			p.report(idx.prob(n, "state-not-a-map", "`$state` must be a map of names to values").label("not a map").
				help("State is a set of named values that every file of the Project can read as `${state.name}`.").
				example("$state:\n  siteName: Fjord Goods\n  currency: EUR"))
		}
	}
	return p, nil
}

// loadConfig reads yamldom.config.yaml, if there is one.
func (p *Project) loadConfig() {
	full := filepath.Join(p.Root, "yamldom.config.yaml")
	raw, err := p.read(full)
	if err != nil {
		return
	}
	f := source("yamldom.config.yaml", full, raw)
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		p.report(yamlProblem(f, err))
		return
	}
	if len(doc.Content) == 0 {
		return
	}
	root := doc.Content[0]
	known := []string{"depth", "stdlib", "names", "preprocess"}
	if root.Kind != yaml.MappingNode {
		p.report(f.prob(root, "config-shape", "yamldom.config.yaml must be a map of settings").label("not a map").
			help("the settings are `depth`, `stdlib`, `names` and `preprocess`; each is optional.").
			example("stdlib: [html5, svg]\npreprocess:\n  .scss: sass ${in} ${out}"))
		return
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		ok := false
		for _, name := range known {
			ok = ok || name == k.Value
		}
		if !ok {
			p.report(f.prob(k, "config-key", "`%s` is not a setting of yamldom.config.yaml", k.Value).label("unknown setting").
				help("the settings are %s.", nameList(k.Value, known)).suggest(k.Value, known, "%s: 10"))
		}
	}
	shape := map[string]struct {
		kind yaml.Kind
		want string
		show string
	}{
		"depth":      {yaml.ScalarNode, "a whole number", "depth: 10"},
		"stdlib":     {yaml.SequenceNode, "a list of package names", "stdlib: [html5, svg]"},
		"names":      {yaml.MappingNode, "a map from a yamldom name to its HTML spelling", "names:\n  httpEquiv: http-equiv"},
		"preprocess": {yaml.MappingNode, "a map from a file ending to a command", "preprocess:\n  .scss: sass ${in} ${out}"},
	}
	wrong := false
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		want, ok := shape[k.Value]
		if !ok {
			continue
		}
		bad := v.Kind != want.kind
		if k.Value == "depth" && !bad {
			n, err := strconv.Atoi(v.Value)
			bad = err != nil || n < 1
		}
		if bad {
			wrong = true
			at := v
			if v.Kind != yaml.ScalarNode {
				at = k
			}
			p.report(f.prob(at, "config-value", "`%s` in yamldom.config.yaml must be %s", k.Value, want.want).label("not %s", want.want).
				help("write the setting like this.").example("%s", want.show))
		}
	}
	if wrong {
		return
	}
	if err := root.Decode(&p.Config); err != nil {
		p.report(f.prob(root, "config-value", "a setting in yamldom.config.yaml has the wrong form").
			help("`depth` is a number, `stdlib` a list of package names, `names` and `preprocess` are maps of text to text.").
			example("depth: 10\nstdlib: [html5, svg]\nnames:\n  httpEquiv: http-equiv\npreprocess:\n  .scss: sass ${in} ${out}"))
		return
	}
	packages := keys(p.libs)
	if list := get(root, "stdlib"); list != nil {
		for _, item := range list.Content {
			if p.libs[item.Value] == nil {
				p.report(f.prob(item, "stdlib-package", "the Standard library has no package named `%s`", item.Value).label("unknown package").
					help("the packages are %s.", nameList(item.Value, packages)).suggest(item.Value, packages, "stdlib: [html5, %s]"))
				continue
			}
			p.enabled[item.Value] = true
		}
	}
}

// kindOf tells what a file is from its name and folder.
func kindOf(rel string) (Kind, string, error) {
	if rel == "index.yaml" {
		return KindIndex, "index", nil
	}
	for _, t := range fileTypes {
		if strings.HasSuffix(rel, t.suffix) {
			if !strings.HasPrefix(rel, t.folder+"/") {
				return 0, "", prob("wrong-folder", "`%s` is %s, and those live in `%s/`", rel, t.kind.a(), t.folder).label("outside %s/", t.folder).
					help("the folder a file is in is part of what it is. Move the file into `%s/` and point here at its new place.", t.folder).
					replace(t.folder + "/" + path.Base(rel))
			}
			return t.kind, strings.TrimSuffix(path.Base(rel), t.suffix), nil
		}
	}
	var endings []string
	for _, t := range fileTypes {
		endings = append(endings, t.suffix)
	}
	stem := strings.TrimSuffix(path.Base(rel), ".yaml")
	if i := strings.Index(stem, "."); i >= 0 {
		stem = stem[:i]
	}
	return 0, "", prob("unknown-file-kind", "`%s` is not a kind of file yamldom knows", rel).label("ending not recognised").
		help("the ending of a file says what it is: %s.", nameList("", endings)).
		example("components/%s.comp.yaml", stem)
}

// load loads a file of the Project itself.
func (p *Project) load(rel string) (*File, error) { return p.loadIn(p.Root, rel, false) }

// loadIn loads one file. A Problem about the reference to the file (it does
// not exist, it is in the wrong folder) is returned for the caller to place at
// that reference. A Problem inside the file is recorded here and errReported
// is returned.
func (p *Project) loadIn(base, rel string, external bool) (*File, error) {
	rel = path.Clean(filepath.ToSlash(rel))
	full := filepath.Join(base, filepath.FromSlash(rel))
	if f, ok := p.files[full]; ok {
		switch {
		case f.broken:
			return nil, errReported
		case f.loading:
			return nil, prob("import-cycle", "`%s` ends up importing itself", rel).label("closes the circle").
				help("a file cannot be built out of itself. Remove this import; if two files need the same part, move that part into a third file both import.").
				example("$import:\n  shared: components/shared.comp.yaml")
		}
		return f, nil
	}
	kind, name, err := kindOf(rel)
	if err != nil {
		return nil, err
	}
	if kind == KindIndex && external {
		return nil, prob("import-package-index", "the Index of a Package cannot be imported").label("an Index").
			help("a Package offers Components, Features, Data files and Specs through its exports.yaml. Import the Package folder and use a member.").
			example("$import:\n  ui: ../ui-kit\n$body:\n  - ui.button:\n      label: Buy")
	}
	raw, err := p.read(full)
	if err != nil {
		pr := prob("file-not-found", "`%s` does not exist", rel).label("no such file")
		var names []string
		if entries, err := os.ReadDir(filepath.Dir(full)); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					names = append(names, path.Join(path.Dir(rel), e.Name()))
				}
			}
		}
		if best := closest(rel, names); best != "" {
			return nil, pr.help("paths are read from the folder that holds index.yaml. Did you mean `%s`?", best).replace(best)
		}
		return nil, pr.help("paths are read from the folder that holds index.yaml (or, inside a Package, its exports.yaml). Create the file, or correct the path.").
			example("$import:\n  card: components/card.comp.yaml")
	}
	f := &File{Rel: rel, Path: full, Base: base, External: external, Kind: kind, Name: name, Top: map[string]*yaml.Node{},
		Imports: map[string]*File{}, Packages: map[string]*Package{}, Data: map[string]any{},
		Specs: map[string]*Spec{}, Slots: map[string]bool{}, Broken: map[string]bool{}, loading: true,
		lines: strings.Split(string(raw), "\n")}
	if external {
		if r, err := filepath.Rel(p.Root, full); err == nil && !strings.HasPrefix(r, "..") {
			f.Rel = filepath.ToSlash(r)
		} else {
			f.Rel = filepath.ToSlash(filepath.Join(filepath.Base(base), rel))
		}
	}
	p.files[full] = f
	fail := func(pr *Problem) (*File, error) {
		p.report(pr)
		f.broken = true
		return nil, errReported
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fail(yamlProblem(f, err))
	}
	if len(doc.Content) == 0 {
		pr := prob("empty-file", "`%s` is empty", f.Rel).file(f.Rel, f.Path)
		if kind == KindData {
			return fail(pr.help("a Data file holds the values a page shows: a map, or a list of items.").
				example("- name: Oak Stool\n  price: 129\n- name: Clay Mug\n  price: 18"))
		}
		return fail(pr.help("%s needs at least this much.", kind.a()).example("%s", skeleton[kind]))
	}
	root := doc.Content[0]
	if kind == KindData {
		if err := root.Decode(&f.Value); err != nil {
			return fail(yamlProblem(f, err))
		}
		f.loading = false
		return f, nil
	}
	allowed := keys(allowedKeys[kind])
	if kind == KindSpec && root.Kind != yaml.MappingNode {
		_, err := parseSpec(f, root)
		return fail(AsProblems(err)[0])
	}
	if root.Kind != yaml.MappingNode {
		return fail(f.prob(root, "file-shape", "%s is a map of reserved keywords, and this is not a map", kind.a()).label("not a map").
			help("%s may hold %s.", kind.a(), nameList("", allowed)).example("%s", skeleton[kind]))
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		if kind == KindSpec {
			break // a Spec is checked as a whole below
		}
		if !allowedKeys[kind][k.Value] {
			p.report(f.prob(k, "top-key", "`%s` is not allowed at the top of %s", k.Value, kind.a()).label("not a keyword of %s", kind.a()).
				help("%s may hold %s.", kind.a(), nameList(k.Value, allowed)).suggest(k.Value, allowed, "%s:"))
			continue
		}
		f.Top[k.Value] = root.Content[i+1]
	}
	if kind == KindQuery {
		// A Query file is data whose rows come from a database; from here on
		// it is used exactly like a Data file.
		dbN, queryN := f.Top["$db"], f.Top["$query"]
		if dbN == nil || queryN == nil {
			return fail(f.prob(root, "query-incomplete", "a Query file needs both `$db` and `$query`").label("one of the two is missing").
				help("`$db` is the SQLite file, `$query` the SELECT whose rows become the data.").example("%s", skeleton[KindQuery]))
		}
		rows, err := runQuery(f, dbN, queryN)
		if err != nil {
			return fail(AsProblems(err)[0])
		}
		f.Value, f.Kind, f.loading = rows, KindData, false
		return f, nil
	}
	if kind == KindSpec {
		if f.Spec, err = parseSpec(f, root); err != nil {
			return fail(AsProblems(err)[0])
		}
		f.Spec.lib = p.lib // a custom Element takes HTML's global attributes
		f.loading = false
		return f, nil
	}
	p.loadImports(f)
	if n := f.Top["$inputs"]; n != nil {
		f.Inputs = p.parseInputs(f, n)
	}
	switch kind {
	case KindComp:
		r := f.Top["$root"]
		if r == nil || r.Kind != yaml.MappingNode || len(r.Content) != 2 {
			pr := prob("root-shape", "`$root` of a Component must hold exactly one Element").label("not a single Element")
			if r == nil {
				pr = prob("root-shape", "a Component needs a `$root`: the one Element everything else is inside").file(f.Rel, f.Path)
			} else {
				pr.in(f, f.span(r))
			}
			return fail(pr.help("everything a Component shows sits inside one outer Element, so it can be styled and found as one thing.").
				example("$root:\n  section:\n    - h2: ${title}\n    - p: ${text}"))
		}
		scanSlots(r, f.Slots)
	case KindFeature:
		scanSlots(f.Top["$content"], f.Slots)
	}
	f.loading = false
	return f, nil
}

// loadImports loads what a file imports. Each import stands alone: one that
// fails is reported and the others still load.
func (p *Project) loadImports(f *File) {
	n := f.Top["$import"]
	if n == nil {
		return
	}
	if n.Kind != yaml.MappingNode {
		p.report(f.prob(n, "import-shape", "`$import` must be a map of names to sources").label("not a map").
			help("each line gives a name you choose and the file or Package it stands for.").
			example("$import:\n  card: components/card.comp.yaml\n  products: data/products.data.yaml"))
		return
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		nameN, src := n.Content[i], n.Content[i+1]
		name := nameN.Value
		if err := p.loadImport(f, nameN, src); err != nil {
			f.Broken[name] = true
			// Whatever reads the name finds nothing, and says nothing more.
			f.Data[name] = brokenImport{}
			if err != errReported {
				p.catch(f.locate(src, err))
			}
		}
	}
}

func (p *Project) loadImport(f *File, nameN, src *yaml.Node) error {
	name := nameN.Value
	if strings.Contains(name, ".") {
		return f.prob(nameN, "import-name-dot", "an import name cannot contain a dot").label("has a dot").
			help("a dot separates a Package from its member, as in `ui.button`, so a name of your own must not have one.").
			replace(strings.ReplaceAll(name, ".", ""))
	}
	// A remote Package, or a local folder with an exports.yaml.
	dir := ""
	if strings.Contains(src.Value, "://") {
		var err error
		if dir, err = p.fetch(f, src); err != nil {
			return err
		}
	} else if full := filepath.Join(f.Base, filepath.FromSlash(src.Value)); dirExists(full) {
		dir = full
	}
	if dir != "" {
		pkg, err := p.loadPackage(dir)
		if err != nil {
			return err
		}
		f.addPackage(name, pkg)
		for _, member := range keys(pkg.Members) {
			f.deps = append(f.deps, pkg.Members[member])
		}
		return nil
	}
	target := path.Clean(src.Value)
	if strings.HasPrefix(target, "..") {
		return prob("import-outside", "a file import must stay inside its own folder tree").label("leaves the Project").
			help("a single file outside the Project cannot be imported. Import the folder instead: with an exports.yaml in it, it is a Package.").
			example("# ../shared/exports.yaml\n$export:\n  %s: %s\n\n# here\n$import:\n  shared: ../shared", name, strings.TrimPrefix(target, "../"))
	}
	t, err := p.loadIn(f.Base, target, f.External)
	if err != nil {
		return err
	}
	f.deps = append(f.deps, t)
	return f.addImport(name, t)
}

// addImport records one imported file under a name, enforcing the layer rules.
func (f *File) addImport(name string, t *File) error {
	switch {
	case t.Kind == KindData:
		f.Data[name] = t.Value
	case t.Kind == KindSpec:
		if f.Kind != KindComp {
			return prob("spec-outside-component", "only a Component may import a Spec; this is %s", f.Kind.a()).label("a Spec").
				help("a Spec defines an Element, and Elements are written only in Components. Import the Spec in the Component that uses the Element.").
				example("# components/widget.comp.yaml\n$import:\n  %s: %s\n$root:\n  %s:", name, t.Rel, name)
		}
		f.Specs[name] = t.Spec
	case t.Kind == KindIndex || t.Kind == KindPage:
		return prob("import-page", "%s cannot be imported", t.Kind.a()).label("%s", t.Kind.a()).
			help("an Index and a Page are whole documents, not parts. What two pages share belongs in a Feature that both use.").
			example("# features/layout.feature.yaml\n$content:\n  - siteHeader:\n  - $slot: main\n  - siteFooter:")
	case f.Kind == KindComp:
		return prob("component-uses-component", "a Component may not use %s", t.Kind.a()).label("%s", t.Kind.a()).
			help("a Component is built from Elements only, so it stays one self-contained piece. Leave a Slot here, and let a Feature put `%s` into it.", name).
			example("# this Component\n$root:\n  section:\n    - $slot: body\n\n# features/%s.feature.yaml\n$content:\n  - %s:\n      $slots:\n        body:\n          - %s:", f.Name, f.Name, name)
	default:
		f.Imports[name] = t
	}
	return nil
}

// addPackage makes a Package's members available as name.member. Members the
// importing layer may not use are left out, so using one reports an error there.
func (f *File) addPackage(name string, pkg *Package) {
	f.Packages[name] = pkg
	data := map[string]any{}
	for member, t := range pkg.Members {
		switch {
		case t.Kind == KindData:
			data[member] = t.Value
		case t.Kind == KindSpec && f.Kind == KindComp:
			f.Specs[name+"."+member] = t.Spec
		case (t.Kind == KindComp || t.Kind == KindFeature) && f.Kind != KindComp:
			f.Imports[name+"."+member] = t
		}
	}
	if len(data) > 0 {
		f.Data[name] = data
	}
}

// loadPackage reads dir/exports.yaml, which may contain only $export, and loads
// every file it publishes. Paths inside a Package resolve from the Package root.
func (p *Project) loadPackage(dir string) (*Package, error) {
	if pkg, ok := p.packages[dir]; ok {
		if pkg == nil {
			return nil, errReported
		}
		return pkg, nil
	}
	folder := filepath.Base(dir)
	full := filepath.Join(dir, "exports.yaml")
	raw, err := p.read(full)
	if err != nil {
		return nil, prob("not-a-package", "`%s` is a folder, but not a Package: it has no exports.yaml", folder).label("no exports.yaml inside").
			help("a folder becomes a Package by listing what it offers in an exports.yaml. To import one file, name the file.").
			example("# %s/exports.yaml\n$export:\n  button: components/button.comp.yaml", folder)
	}
	ef := source(folder+"/exports.yaml", full, raw)
	if r, err := filepath.Rel(p.Root, full); err == nil && !strings.HasPrefix(r, "..") {
		ef.Rel = filepath.ToSlash(r)
	}
	p.packages[dir] = nil
	exports, err := parseExports(ef, raw)
	if err != nil {
		p.catch(err)
		return nil, errReported
	}
	pkg := &Package{Dir: dir, Members: map[string]*File{}}
	p.packages[dir] = pkg
	for _, e := range exports {
		t, err := p.loadIn(dir, e.path.Value, true)
		if err != nil {
			if err != errReported {
				p.catch(ef.locate(e.path, err))
			}
			continue
		}
		if t.Kind == KindPage {
			p.report(ef.prob(e.path, "export-page", "a Page cannot be exported").label("a Page").
				help("a Package offers parts to build pages from: Components, Features, Data files and Specs. Export the Feature the Page is made of.").
				example("$export:\n  %s: features/%s.feature.yaml", e.name.Value, t.Name))
			continue
		}
		pkg.Members[e.name.Value] = t
	}
	return pkg, nil
}

type export struct{ name, path *yaml.Node }

// parseExports returns the name/path pairs of an exports.yaml, in order.
func parseExports(f *File, raw []byte) ([]export, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, yamlProblem(f, err)
	}
	shape := func(n *yaml.Node, what string) error {
		pr := prob("exports-shape", "exports.yaml %s", what)
		if n != nil {
			pr.in(f, f.span(n)).label("not allowed here")
		} else {
			pr.file(f.Rel, f.Path)
		}
		return pr.help("an exports.yaml holds one thing: `$export`, a map from the name others use to the file it stands for.").
			example("$export:\n  button: components/button.comp.yaml\n  products: data/products.data.yaml")
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, shape(nil, "must be a map holding only `$export`")
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "$export" {
			return nil, shape(root.Content[i], "may contain only `$export`")
		}
	}
	if len(root.Content) != 2 || root.Content[1].Kind != yaml.MappingNode {
		return nil, shape(root.Content[1], "may contain only `$export`, a map of name to file")
	}
	var out []export
	m := root.Content[1]
	for i := 0; i+1 < len(m.Content); i += 2 {
		out = append(out, export{m.Content[i], m.Content[i+1]})
	}
	return out, nil
}

var inputTypes = []string{"string", "number", "boolean", "list", "map"}

// parseInputs reads $inputs. A declaration that is wrong is reported and left
// out; the others still count.
func (p *Project) parseInputs(f *File, n *yaml.Node) []InputDecl {
	if n.Kind != yaml.MappingNode {
		p.report(f.prob(n, "inputs-shape", "`$inputs` must be a map of names to types").label("not a map").
			help("each Input has a name and a type: %s. The long form adds `default`, `optional` or `enum`.", nameList("", inputTypes)).
			example("$inputs:\n  title: string\n  price: number\n  badge: { type: string, optional: true }"))
		return nil
	}
	settings := []string{"type", "enum", "default", "optional"}
	var out []InputDecl
next:
	for i := 0; i+1 < len(n.Content); i += 2 {
		d := InputDecl{Name: n.Content[i].Value}
		v := n.Content[i+1]
		typeN := v
		switch v.Kind {
		case yaml.ScalarNode:
			d.Type = v.Value
		case yaml.MappingNode:
			for j := 0; j+1 < len(v.Content); j += 2 {
				k, val := v.Content[j], v.Content[j+1]
				var err error
				switch k.Value {
				case "type":
					d.Type, typeN = val.Value, val
				case "enum":
					d.Type = "enum"
					err = val.Decode(&d.Enum)
				case "default":
					d.HasDefault = true
					err = val.Decode(&d.Default)
				case "optional":
					err = val.Decode(&d.Optional)
				default:
					p.report(f.prob(k, "input-setting", "`%s` is not a setting of an Input", k.Value).label("unknown setting").
						help("an Input can have %s.", nameList(k.Value, settings)).suggest(k.Value, settings, "%s: string"))
					continue next
				}
				if err != nil {
					p.report(f.prob(val, "input-setting-value", "`%s` of the Input `%s` has the wrong form", k.Value, d.Name).label("wrong form").
						help("`enum` is a list of the allowed texts, `optional` is true or false, `default` is a single value.").
						example("%s:\n  enum: [small, medium, large]\n  default: medium", d.Name))
					continue next
				}
			}
		}
		switch d.Type {
		case "string", "number", "boolean", "list", "map", "enum":
		default:
			pr := f.prob(typeN, "input-type", "`%s` is not a type an Input can have", d.Type).label("unknown type")
			if d.Type == "" {
				pr = f.prob(n.Content[i], "input-type", "the Input `%s` has no type", d.Name).label("needs a type")
			}
			alias := map[string]string{"text": "string", "str": "string", "bool": "boolean", "int": "number", "integer": "number",
				"float": "number", "array": "list", "object": "map", "dict": "map"}[strings.ToLower(d.Type)]
			pr.help("the types are %s. For a fixed set of texts, use `enum`.", nameList(d.Type, inputTypes))
			if alias != "" {
				pr.Help += " Did you mean `" + alias + "`?"
				pr.replace(alias)
			} else if d.Type != "" {
				pr.suggest(d.Type, inputTypes, d.Name+": %s")
			}
			if !pr.HasReplace && pr.Example == "" {
				pr.example("%s: string", d.Name)
			}
			p.report(pr)
			d.Type = "any" // still an Input, so uses of it are not reported as well
		}
		out = append(out, d)
	}
	return out
}

func scanSlots(n *yaml.Node, set map[string]bool) {
	if n == nil {
		return
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == "$slot" {
				set[n.Content[i+1].Value] = true
			}
			scanSlots(n.Content[i+1], set)
		}
		return
	}
	for _, c := range n.Content {
		scanSlots(c, set)
	}
}

// htmlName turns a yamldom name into its HTML spelling: the config mapping first,
// otherwise camelCase to kebab-case.
func (p *Project) htmlName(name string) string {
	if v, ok := p.Config.Names[name]; ok {
		return v
	}
	var b strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}
