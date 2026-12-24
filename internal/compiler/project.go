package compiler

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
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
	KindComp:    {"$import": true, "$style": true, "$script": true, "$inputs": true, "$root": true},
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
	loading  bool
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
	Warnings []string
	warnMu   sync.Mutex
	files    map[string]*File
	packages map[string]*Package
	lib      *library            // html5
	libs     map[string]*library // every Standard library package
	enabled  map[string]bool     // the packages this Project lists under stdlib
	// writePins lets a build add the hash to an unpinned remote import; a check
	// never writes and fails instead.
	writePins bool
}

func (p *Project) warn(format string, a ...any) {
	p.warnMu.Lock()
	defer p.warnMu.Unlock()
	p.Warnings = append(p.Warnings, fmt.Sprintf(format, a...))
}

func errAt(f *File, n *yaml.Node, format string, a ...any) error {
	msg := fmt.Sprintf(format, a...)
	if n != nil && n.Line > 0 {
		return fmt.Errorf("%s:%d: %s", f.Rel, n.Line, msg)
	}
	return fmt.Errorf("%s: %s", f.Rel, msg)
}

func loadProject(root string, writePins bool) (*Project, error) {
	libs, err := standardLibrary()
	if err != nil {
		return nil, fmt.Errorf("standard library: %w", err)
	}
	lib := libs["html5"]
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	p := &Project{Root: root, files: map[string]*File{}, packages: map[string]*Package{}, lib: lib, libs: libs,
		enabled: map[string]bool{"html5": true}, writePins: writePins}
	if raw, err := os.ReadFile(filepath.Join(root, "yamldom.config.yaml")); err == nil {
		if err := yaml.Unmarshal(raw, &p.Config); err != nil {
			return nil, fmt.Errorf("yamldom.config.yaml: %w", err)
		}
	}
	for _, pkg := range p.Config.Stdlib {
		if libs[pkg] == nil {
			return nil, fmt.Errorf("yamldom.config.yaml: stdlib has no package %q; the packages are html5, svg and mathml", pkg)
		}
		p.enabled[pkg] = true
	}
	idx, err := p.load("index.yaml")
	if err != nil {
		return nil, err
	}
	p.Index = idx
	p.State = map[string]any{}
	if n := idx.Top["$state"]; n != nil {
		if err := n.Decode(&p.State); err != nil {
			return nil, errAt(idx, n, "$state must be a map: %v", err)
		}
	}
	return p, nil
}

func kindOf(rel string) (Kind, string, error) {
	if rel == "index.yaml" {
		return KindIndex, "index", nil
	}
	for _, t := range fileTypes {
		if strings.HasSuffix(rel, t.suffix) {
			if !strings.HasPrefix(rel, t.folder+"/") {
				return 0, "", fmt.Errorf("%s: a %s file must be in %s/", rel, t.suffix, t.folder)
			}
			return t.kind, strings.TrimSuffix(path.Base(rel), t.suffix), nil
		}
	}
	return 0, "", fmt.Errorf("%s: not a yamldom file type", rel)
}

// load loads a file of the Project itself.
func (p *Project) load(rel string) (*File, error) { return p.loadIn(p.Root, rel, false) }

func (p *Project) loadIn(base, rel string, external bool) (*File, error) {
	rel = path.Clean(filepath.ToSlash(rel))
	full := filepath.Join(base, filepath.FromSlash(rel))
	if f, ok := p.files[full]; ok {
		if f.loading {
			return nil, fmt.Errorf("%s: import cycle", rel)
		}
		return f, nil
	}
	kind, name, err := kindOf(rel)
	if err != nil {
		return nil, err
	}
	if kind == KindIndex && external {
		return nil, fmt.Errorf("%s: the Index of a Package cannot be imported", rel)
	}
	raw, err := os.ReadFile(full)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	f := &File{Rel: rel, Base: base, External: external, Kind: kind, Name: name, Top: map[string]*yaml.Node{},
		Imports: map[string]*File{}, Packages: map[string]*Package{}, Data: map[string]any{},
		Specs: map[string]*Spec{}, Slots: map[string]bool{}, loading: true}
	if external {
		if r, err := filepath.Rel(p.Root, full); err == nil && !strings.HasPrefix(r, "..") {
			f.Rel = filepath.ToSlash(r)
		} else {
			f.Rel = filepath.ToSlash(filepath.Join(filepath.Base(base), rel))
		}
	}
	p.files[full] = f
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("%s: file is empty", rel)
	}
	root := doc.Content[0]
	if kind == KindData {
		if err := root.Decode(&f.Value); err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		f.loading = false
		return f, nil
	}
	if root.Kind != yaml.MappingNode {
		return nil, errAt(f, root, "a %s file must be a map of reserved keywords", kind)
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k := root.Content[i]
		if !allowedKeys[kind][k.Value] {
			return nil, errAt(f, k, "%q is not allowed at the top of a %s", k.Value, kind)
		}
		f.Top[k.Value] = root.Content[i+1]
	}
	if kind == KindQuery {
		// A Query file is data whose rows come from a database; from here on
		// it is used exactly like a Data file.
		dbN, queryN := f.Top["$db"], f.Top["$query"]
		if dbN == nil || queryN == nil {
			return nil, errAt(f, root, "a Query file needs $db and $query")
		}
		rows, err := runQuery(filepath.Join(base, filepath.FromSlash(dbN.Value)), queryN.Value)
		if err != nil {
			return nil, errAt(f, queryN, "%v", err)
		}
		f.Value, f.Kind, f.loading = rows, KindData, false
		return f, nil
	}
	if kind == KindSpec {
		if f.Spec, err = parseSpec(root); err != nil {
			return nil, errAt(f, root, "%v", err)
		}
		f.Spec.lib = p.lib // a custom Element takes HTML's global attributes
		f.loading = false
		return f, nil
	}
	if err := p.loadImports(f); err != nil {
		return nil, err
	}
	if n := f.Top["$inputs"]; n != nil {
		if f.Inputs, err = parseInputs(f, n); err != nil {
			return nil, err
		}
	}
	switch kind {
	case KindComp:
		r := f.Top["$root"]
		if r == nil || r.Kind != yaml.MappingNode || len(r.Content) != 2 {
			return nil, errAt(f, r, "$root must hold exactly one Element")
		}
		scanSlots(r, f.Slots)
	case KindFeature:
		scanSlots(f.Top["$content"], f.Slots)
	}
	f.loading = false
	return f, nil
}

func (p *Project) loadImports(f *File) error {
	n := f.Top["$import"]
	if n == nil {
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return errAt(f, n, "$import must be a map of name to source")
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		name, src := n.Content[i].Value, n.Content[i+1]
		if strings.Contains(name, ".") {
			return errAt(f, n.Content[i], "an import name cannot contain a dot")
		}
		// A remote Package, or a local folder with an exports.yaml.
		dir := ""
		if strings.Contains(src.Value, "://") {
			var err error
			if dir, err = p.fetch(f, src); err != nil {
				return errAt(f, src, "import %q: %v", name, err)
			}
		} else if full := filepath.Join(f.Base, filepath.FromSlash(src.Value)); dirExists(full) {
			dir = full
		}
		if dir != "" {
			pkg, err := p.loadPackage(dir)
			if err != nil {
				return errAt(f, src, "import %q: %v", name, err)
			}
			if err := f.addPackage(name, pkg); err != nil {
				return errAt(f, src, "import %q: %v", name, err)
			}
			continue
		}
		target := path.Clean(src.Value)
		if strings.HasPrefix(target, "..") {
			return errAt(f, src, "import %q: a file import must stay inside its own folder tree; import a folder with an exports.yaml as a Package instead", name)
		}
		t, err := p.loadIn(f.Base, target, f.External)
		if err != nil {
			return errAt(f, src, "import %q: %v", name, err)
		}
		if err := f.addImport(name, t); err != nil {
			return errAt(f, src, "import %q: %v", name, err)
		}
	}
	return nil
}

// addImport records one imported file under a name, enforcing the layer rules.
func (f *File) addImport(name string, t *File) error {
	switch {
	case t.Kind == KindData:
		f.Data[name] = t.Value
	case t.Kind == KindSpec:
		if f.Kind != KindComp {
			return fmt.Errorf("only a Component may import a Spec")
		}
		f.Specs[name] = t.Spec
	case t.Kind == KindIndex || t.Kind == KindPage:
		return fmt.Errorf("a %s cannot be imported", t.Kind)
	case f.Kind == KindComp:
		return fmt.Errorf("a Component may not use a %s", t.Kind)
	default:
		f.Imports[name] = t
	}
	return nil
}

// addPackage makes a Package's members available as name.member. Members the
// importing layer may not use are left out, so using one reports an error there.
func (f *File) addPackage(name string, pkg *Package) error {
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
	return nil
}

// loadPackage reads dir/exports.yaml, which may contain only $export, and loads
// every file it publishes. Paths inside a Package resolve from the Package root.
func (p *Project) loadPackage(dir string) (*Package, error) {
	if pkg, ok := p.packages[dir]; ok {
		return pkg, nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, "exports.yaml"))
	if err != nil {
		return nil, fmt.Errorf("%s is not a Package: it has no exports.yaml", filepath.Base(dir))
	}
	exports, err := parseExports(raw)
	if err != nil {
		return nil, fmt.Errorf("%s/exports.yaml: %w", filepath.Base(dir), err)
	}
	pkg := &Package{Dir: dir, Members: map[string]*File{}}
	p.packages[dir] = pkg
	for _, e := range exports {
		t, err := p.loadIn(dir, e[1], true)
		if err != nil {
			return nil, fmt.Errorf("%s/exports.yaml: %q: %w", filepath.Base(dir), e[0], err)
		}
		if t.Kind == KindPage {
			return nil, fmt.Errorf("%s/exports.yaml: %q: a Page cannot be exported", filepath.Base(dir), e[0])
		}
		pkg.Members[e[0]] = t
	}
	return pkg, nil
}

// parseExports returns the name/path pairs of an exports.yaml, in order.
func parseExports(raw []byte) ([][2]string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("must be a map holding only $export")
	}
	root := doc.Content[0]
	if len(root.Content) != 2 || root.Content[0].Value != "$export" || root.Content[1].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("may contain only $export, a map of name to file")
	}
	var out [][2]string
	m := root.Content[1]
	for i := 0; i+1 < len(m.Content); i += 2 {
		out = append(out, [2]string{m.Content[i].Value, m.Content[i+1].Value})
	}
	return out, nil
}

func parseInputs(f *File, n *yaml.Node) ([]InputDecl, error) {
	if n.Kind != yaml.MappingNode {
		return nil, errAt(f, n, "$inputs must be a map")
	}
	var out []InputDecl
	for i := 0; i+1 < len(n.Content); i += 2 {
		d := InputDecl{Name: n.Content[i].Value}
		v := n.Content[i+1]
		switch v.Kind {
		case yaml.ScalarNode:
			d.Type = v.Value
		case yaml.MappingNode:
			for j := 0; j+1 < len(v.Content); j += 2 {
				k, val := v.Content[j].Value, v.Content[j+1]
				var err error
				switch k {
				case "type":
					d.Type = val.Value
				case "enum":
					d.Type = "enum"
					err = val.Decode(&d.Enum)
				case "default":
					d.HasDefault = true
					err = val.Decode(&d.Default)
				case "optional":
					err = val.Decode(&d.Optional)
				default:
					err = fmt.Errorf("unknown key %q", k)
				}
				if err != nil {
					return nil, errAt(f, val, "input %q: %v", d.Name, err)
				}
			}
		}
		switch d.Type {
		case "string", "number", "boolean", "list", "map", "enum":
		default:
			return nil, errAt(f, v, "input %q: unknown type %q", d.Name, d.Type)
		}
		out = append(out, d)
	}
	return out, nil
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
