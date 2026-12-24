package compiler

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// This file is what an editor asks the compiler: the Problems of a Project
// with unsaved text taken into account, and, for a place in a file, what can be
// typed there, what a name stands for and where it is defined.
//
// Checking for an editor has no side effects: nothing is fetched, no command
// is run, no Pin is written and no output is produced.

// InputUse is one value an Input was given somewhere.
type InputUse struct {
	Value any
	File  string
	Line  int
}

func (p *Project) recordUse(target *File, name string, v any, f *File, src *yaml.Node) {
	if !p.offline {
		return
	}
	if p.inputUses == nil {
		p.inputUses = map[*File]map[string][]InputUse{}
	}
	if p.inputUses[target] == nil {
		p.inputUses[target] = map[string][]InputUse{}
	}
	uses := p.inputUses[target][name]
	for _, u := range uses {
		if text(u.Value) == text(v) {
			return
		}
	}
	if len(uses) < 3 {
		line := 0
		if src != nil {
			line = src.Line
		}
		p.inputUses[target][name] = append(uses, InputUse{v, f.Rel, line})
	}
}

// Analysis is a checked Project, kept to answer an editor's questions.
type Analysis struct {
	Root     string
	Problems Problems
	p        *Project
	files    map[string]*File
}

// pathKey makes paths comparable: Windows spells one file in several ways.
func pathKey(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

// Analyze checks the Project in root. unsaved returns the text an editor holds
// for a file, if it has the file open.
func Analyze(root string, unsaved func(path string) ([]byte, bool)) *Analysis {
	p, err := loadProjectWith(root, func(p *Project) {
		p.offline = true
		p.read = func(full string) ([]byte, error) {
			if unsaved != nil {
				if raw, ok := unsaved(full); ok {
					return raw, nil
				}
			}
			return os.ReadFile(full)
		}
	})
	a := &Analysis{Root: root, files: map[string]*File{}}
	if p == nil {
		a.Problems = AsProblems(err)
		return a
	}
	a.p, a.Root = p, p.Root
	if err == nil {
		tmp, terr := os.MkdirTemp("", "yamldom-editor")
		if terr == nil {
			err = newBuilder(p, false, tmp).build(&Result{})
			os.RemoveAll(tmp)
		}
	}
	a.Problems, _ = p.outcome(err)
	for full, f := range p.files {
		a.files[pathKey(full)] = f
	}
	return a
}

// ItemKind tells an editor which icon a completion gets.
type ItemKind int

const (
	ItemKeyword ItemKind = iota
	ItemComponent
	ItemInput
	ItemElement
	ItemAttribute
	ItemValue
	ItemFile
	ItemSlot
)

// Item is one thing that can be typed at a place.
type Item struct {
	Label  string
	Kind   ItemKind
	Detail string // shown beside the label: a type or a sample value
	Doc    string
	Insert string // what is inserted; the label when empty
	// Start is the column where the text being completed begins: the
	// insertion replaces from there to the cursor.
	Start int
}

// Info is what hovering a place shows. Start and End are columns on the line.
type Info struct {
	Text       string
	Start, End int
}

// Location is a place in a file. Line and Col are zero-based.
type Location struct {
	Path      string
	Line, Col int
	Len       int
}

// ---- reading the text around the cursor ----

// tline is one line read without a YAML parser, so that a file that is being
// typed, and is not valid YAML at the moment, can still be understood.
type tline struct {
	indent  int    // columns before the first character
	dash    bool   // a list item: "- "
	keyCol  int    // where the key starts
	key     string // the key, or the whole text when there is no colon
	val     string // what follows the colon
	valCol  int
	colon   bool
	comment bool
}

func readLine(s string) (tline, bool) {
	s = strings.TrimRight(s, "\r")
	rest := strings.TrimLeft(s, " ")
	t := tline{indent: len(s) - len(rest)}
	if rest == "" {
		return t, false
	}
	if strings.HasPrefix(rest, "#") {
		t.comment = true
		return t, false
	}
	t.keyCol = t.indent
	if rest == "-" || strings.HasPrefix(rest, "- ") {
		t.dash = true
		trimmed := strings.TrimLeft(rest[1:], " ")
		t.keyCol = t.indent + len(rest) - len(trimmed)
		if rest == "-" {
			t.keyCol = t.indent + 2
		}
		rest = trimmed
	}
	if i := colonAt(rest); i >= 0 {
		t.colon = true
		t.key = strings.TrimSpace(rest[:i])
		after := rest[i+1:]
		t.val = strings.TrimSpace(after)
		t.valCol = t.keyCol + i + 1 + len(after) - len(strings.TrimLeft(after, " "))
		return t, true
	}
	t.key = strings.TrimSpace(rest)
	return t, true
}

// colonAt finds the colon that ends a key: one followed by a space or the end
// of the line, outside quotes and ${…}.
func colonAt(s string) int {
	quote := byte(0)
	depth := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
		case c == ':' && depth <= 0 && (i+1 == len(s) || s[i+1] == ' '):
			return i
		}
	}
	return -1
}

// keyIndent is the column a line's key sits at: two further in for a list item.
func (t tline) keyIndent() int {
	if t.dash {
		return t.indent + 2
	}
	return t.indent
}

// parents lists the lines a place belongs to, nearest first: each has its key
// further left than the one before. below is the column of the place itself.
func parents(lines []string, idx, below int) []tline {
	var out []tline
	for i := idx - 1; i >= 0 && below > 0; i-- {
		t, ok := readLine(lines[i])
		if !ok {
			continue
		}
		ki := t.keyIndent()
		// The head of a list item ("- $each: …") owns the keys written
		// beside it at the same column, as much as a key further left does.
		if ki < below || t.dash && ki == below {
			out = append(out, t)
			below = ki
			// The dash of a list item sits left of its key. What owns the
			// list is further left than the dash.
			if t.dash {
				below = t.indent + 1
			}
		}
	}
	return out
}

// place describes where the cursor is.
type place struct {
	file  *File
	kind  Kind
	lines []string
	line  int
	col   int
	name  string // the file's name, without folders
	here  tline  // the cursor's line up to the cursor
	chain []tline
	// what is being typed
	mode  string // "expr", "item", "key" or "value"
	typed string
	start int
}

func (a *Analysis) placeAt(full string, lines []string, line, col int) *place {
	if line < 0 || line >= len(lines) {
		return nil
	}
	pl := &place{lines: lines, line: line, col: col}
	if a.files != nil {
		pl.file = a.files[pathKey(full)]
	}
	rel := filepath.ToSlash(full)
	if a.Root != "" {
		if r, err := filepath.Rel(a.Root, full); err == nil {
			rel = filepath.ToSlash(r)
		}
	}
	pl.name = path.Base(rel)
	if pl.file != nil {
		pl.kind = pl.file.Kind
		if pl.file.Kind == KindData && strings.HasSuffix(rel, ".query.yaml") {
			pl.kind = KindQuery
		}
	} else {
		switch {
		case path.Base(rel) == "index.yaml":
			pl.kind = KindIndex
		case path.Base(rel) == "yamldom.config.yaml" || path.Base(rel) == "exports.yaml":
			pl.kind = -1
		default:
			pl.kind = -1
			for _, t := range fileTypes {
				if strings.HasSuffix(rel, t.suffix) {
					pl.kind = t.kind
				}
			}
		}
	}
	text := []rune(strings.TrimRight(lines[line], "\r"))
	if col > len(text) {
		col = len(text)
	}
	pre := string(text[:col])
	pl.here, _ = readLine(pre)
	if strings.TrimSpace(pre) == "" {
		pl.here = tline{indent: len(pre), keyCol: len(pre)}
	}

	// Inside ${…}, or the value of $key, a name from the data is typed.
	if i := strings.LastIndex(pre, "${"); i >= 0 && !strings.Contains(pre[i:], "}") {
		pl.mode, pl.typed = "expr", pre[i+2:]
		pl.start = len([]rune(pre[:i+2]))
	} else if pl.here.colon && pl.here.key == "$key" {
		pl.mode, pl.typed, pl.start = "expr", pl.here.val, pl.here.valCol
		if pl.here.val == "" {
			pl.start = len([]rune(pre))
		}
	} else if pl.here.colon {
		pl.mode, pl.typed, pl.start = "value", pl.here.val, pl.here.valCol
		if pl.here.val == "" {
			pl.start = len([]rune(pre))
		}
	} else if pl.here.dash {
		pl.mode, pl.typed, pl.start = "item", pl.here.key, pl.here.keyCol
	} else {
		pl.mode, pl.typed, pl.start = "key", pl.here.key, pl.here.keyCol
	}
	below := pl.here.keyIndent()
	if pl.mode == "item" {
		below = pl.here.indent + 1
	}
	pl.chain = parents(lines, line, below)
	return pl
}

// itemHead is the first line of the list item the cursor's key belongs to,
// when the key is a sibling of that line's key: "- $each: …" above "$content".
func (pl *place) itemHead() (tline, bool) {
	want := pl.here.keyIndent()
	for i := pl.line - 1; i >= 0; i-- {
		t, ok := readLine(pl.lines[i])
		if !ok {
			continue
		}
		if t.dash && t.indent+2 == want {
			return t, true
		}
		if t.keyIndent() < want {
			break
		}
	}
	return tline{}, false
}

// ---- what a name stands for ----

// binding is a name that ${…} can start with at some place.
type binding struct {
	vals  []any      // the values it can have: one, or the items of a loop
	loop  bool       // a loop variable: vals are the items
	input *InputDecl // an Input: vals are what uses passed
	uses  []InputUse
	from  string // where it comes from, for hover
}

var eachText = regexp.MustCompile(`^\s*(\w+)\s+in\s+\$\{([^}]+)\}`)

// scope lists the names available at a place.
func (a *Analysis) scope(pl *place) map[string]binding {
	out := map[string]binding{}
	f := pl.file
	if f != nil {
		for name, v := range f.Data {
			if _, broken := v.(brokenImport); !broken {
				out[name] = binding{vals: []any{v}, from: "imported under `$import`"}
			}
		}
		for i := range f.Inputs {
			d := &f.Inputs[i]
			b := binding{input: d, from: "an Input of this " + f.Kind.String()}
			if a.p != nil {
				b.uses = a.p.inputUses[f][d.Name]
			}
			for _, u := range b.uses {
				b.vals = append(b.vals, u.Value)
			}
			out[d.Name] = b
		}
		if a.p != nil && !f.External && len(a.p.State) > 0 {
			out["state"] = binding{vals: []any{map[string]any(a.p.State)}, from: "`$state` in index.yaml"}
		}
	}
	// Loop variables: the $each of a Page, then those around the place,
	// outermost first.
	var loops []string
	for _, l := range pl.lines {
		if t, ok := readLine(l); ok && t.indent == 0 && !t.dash && t.key == "$each" {
			loops = append(loops, t.val)
		}
	}
	for i := len(pl.chain) - 1; i >= 0; i-- {
		if pl.chain[i].key == "$each" {
			loops = append(loops, pl.chain[i].val)
		}
	}
	for _, l := range loops {
		m := eachText.FindStringSubmatch(strings.Trim(l, `"'`))
		if m == nil {
			continue
		}
		var items []any
		for _, v := range resolve(out, strings.Split(strings.TrimSpace(m[2]), ".")) {
			if list, ok := v.([]any); ok {
				items = append(items, list...)
			}
		}
		out[m[1]] = binding{vals: items, loop: true, from: "`$each: " + strings.TrimSpace(l) + "`"}
	}
	return out
}

// resolve follows a dotted path through every value a name can have.
func resolve(sc map[string]binding, parts []string) []any {
	b, ok := sc[parts[0]]
	if !ok {
		return nil
	}
	vals := b.vals
	for _, part := range parts[1:] {
		var next []any
		for _, v := range vals {
			switch x := v.(type) {
			case map[string]any:
				if child, ok := x[part]; ok && child != nil {
					next = append(next, child)
				}
			case []any:
				if part == "length" {
					next = append(next, len(x))
				}
			}
		}
		vals = next
	}
	return vals
}

// fields lists the names reachable one step below some values, with a sample.
func fields(vals []any) (names []string, sample map[string]any) {
	sample = map[string]any{}
	for _, v := range vals {
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				if _, seen := sample[k]; !seen {
					sample[k] = child
				}
			}
		case []any:
			if _, seen := sample["length"]; !seen {
				sample["length"] = len(x)
			}
		}
	}
	return keys(sample), sample
}

// ---- completion ----

var keywordDocs = map[string]string{
	"$import":     "Names the files and Packages this file uses.",
	"$state":      "Named values every file of the Project can read as `${state.name}`.",
	"$head":       "The page's title, language, meta tags, fonts and Design tokens.",
	"$body":       "What the page shows: a list of Components and Features.",
	"$each":       "Repeats its content once per item: `item in ${list}`.",
	"$path":       "The address a Page is written to.",
	"$key":        "A value that differs per item; it names each item in the generated ids.",
	"$content":    "What is inside: a list.",
	"$else":       "The content used when the `$if` does not hold.",
	"$if":         "Shows its content when the value is present, or when `a == b` / `a != b` holds.",
	"$slot":       "A gap this file leaves open for its user to fill.",
	"$slots":      "Fills the Slots of the Component or Feature being used.",
	"$id":         "Sets the id of this use, in place of the generated one.",
	"$comment":    "An HTML comment in the output.",
	"$style":      "The stylesheet of this Component. Its rules reach only this Component.",
	"$script":     "The script of this Component or Feature.",
	"$inputs":     "The values a user of this file passes in, each with a type.",
	"$root":       "The one Element everything in this Component is inside.",
	"$db":         "The SQLite file to read.",
	"$query":      "The SELECT whose rows become the data.",
	"$name":       "The Element's name in HTML.",
	"$void":       "true when the Element has no content and no closing tag.",
	"$categories": "The content categories the Element belongs to.",
	"$attributes": "The attributes the Element takes, each with a type.",
	"$export":     "What this Package offers: a map from name to file.",
}

func keyword(name string, start int, withColon bool) Item {
	insert := name
	if withColon {
		insert += ":"
	}
	return Item{Label: name, Kind: ItemKeyword, Doc: keywordDocs[name], Insert: insert, Start: start}
}

// present lists the sibling keys already written beside the place, so they
// are not offered again.
func (pl *place) present() map[string]bool {
	out := map[string]bool{}
	want := pl.here.keyIndent()
	scan := func(from, step int) {
		for i := from; i >= 0 && i < len(pl.lines); i += step {
			t, ok := readLine(pl.lines[i])
			if !ok {
				continue
			}
			if t.keyIndent() < want {
				return
			}
			if t.keyIndent() == want && t.colon {
				out[t.key] = true
			}
		}
	}
	scan(pl.line-1, -1)
	scan(pl.line+1, 1)
	return out
}

// Complete lists what can be typed at a place. lines is the text as it is in
// the editor; line and col are zero-based, col in characters.
func (a *Analysis) Complete(full string, lines []string, line, col int) []Item {
	pl := a.placeAt(full, lines, line, col)
	if pl == nil {
		return nil
	}
	var items []Item
	switch pl.mode {
	case "expr":
		items = a.completeExpr(pl)
	case "value":
		items = a.completeValue(pl)
	default:
		items = a.completeKey(pl)
	}
	// What is already typed narrows the list.
	typed := strings.ToLower(strings.Trim(pl.typed, `"' `))
	if pl.mode == "expr" {
		if i := strings.LastIndex(typed, "."); i >= 0 {
			typed = typed[i+1:]
		}
	}
	out := items[:0]
	for _, it := range items {
		if typed == "" || strings.Contains(strings.ToLower(it.Label), typed) {
			out = append(out, it)
		}
	}
	return out
}

func (a *Analysis) completeExpr(pl *place) []Item {
	sc := a.scope(pl)
	typed := strings.TrimLeft(pl.typed, " ")
	lead := len([]rune(pl.typed)) - len([]rune(typed))
	parts := strings.Split(typed, ".")
	start := pl.start + lead
	var items []Item
	if len(parts) == 1 {
		for _, name := range keys(sc) {
			b := sc[name]
			it := Item{Label: name, Kind: ItemValue, Doc: b.from, Start: start}
			switch {
			case b.input != nil:
				it.Kind, it.Detail = ItemInput, inputSummary(*b.input)
			case b.loop:
				it.Detail = fmt.Sprintf("one of %d items", len(b.vals))
			case len(b.vals) > 0:
				it.Detail = Sample(name, b.vals[0])
			}
			items = append(items, it)
		}
		return items
	}
	base := parts[:len(parts)-1]
	start += len([]rune(strings.Join(base, "."))) + 1
	names, sample := fields(resolve(sc, base))
	for _, name := range names {
		items = append(items, Item{Label: name, Kind: ItemValue, Detail: Sample(name, sample[name]), Start: start})
	}
	return items
}

func inputSummary(d InputDecl) string {
	s := d.Type
	if d.Type == "enum" {
		s = strings.Join(d.Enum, " | ")
	}
	switch {
	case d.HasDefault && d.Default != nil:
		s += ", default " + Sample(d.Name, d.Default)
	case d.HasDefault || d.Optional:
		s += ", optional"
	default:
		s += ", required"
	}
	return s
}

// target returns the Component or Feature a use name stands for.
func (pl *place) target(name string) *File {
	if pl.file == nil {
		return nil
	}
	return pl.file.Imports[name]
}

// library returns the Standard library package Element names mean at a place.
func (a *Analysis) library(pl *place) *library {
	if a.p == nil {
		return nil
	}
	for _, t := range pl.chain {
		switch t.key {
		case "foreignObject":
			return a.p.lib
		case "svg":
			return a.p.libs["svg"]
		case "math":
			return a.p.libs["mathml"]
		}
	}
	return a.p.lib
}

func (a *Analysis) spec(pl *place, name string) *Spec {
	if pl.file != nil {
		if s := pl.file.Specs[name]; s != nil {
			return s
		}
	}
	if a.p == nil {
		return nil
	}
	for pkg, root := range packageRoots {
		if name == root {
			return a.p.libs[pkg].specs[name]
		}
	}
	if lib := a.library(pl); lib != nil {
		return lib.specs[name]
	}
	return nil
}

func (a *Analysis) completeKey(pl *place) []Item {
	start := pl.start
	var items []Item
	add := func(it Item) { items = append(items, it) }
	have := pl.present()
	keywords := func(names ...string) {
		for _, n := range names {
			if !have[n] {
				add(keyword(n, start, true))
			}
		}
	}

	if pl.mode == "item" {
		// An item of a list: a use, or content inside a Component.
		if pl.kind == KindComp {
			lib := a.library(pl)
			if lib != nil {
				for _, name := range keys(lib.specs) {
					add(Item{Label: name, Kind: ItemElement, Detail: "<" + lib.specs[name].Tag + ">", Insert: name + ":", Start: start})
				}
			}
			if pl.file != nil {
				for _, name := range keys(pl.file.Specs) {
					add(Item{Label: name, Kind: ItemElement, Detail: "<" + pl.file.Specs[name].Tag + ">, from a Spec", Insert: name + ":", Start: start})
				}
			}
			keywords("$slot", "$if", "$each", "$comment")
			return items
		}
		if pl.file != nil {
			for _, name := range keys(pl.file.Imports) {
				t := pl.file.Imports[name]
				add(Item{Label: name, Kind: ItemComponent, Detail: t.Kind.String() + ", " + t.Rel, Doc: fileSummary(t), Insert: name + ":", Start: start})
			}
		}
		keywords("$if", "$each")
		if pl.kind == KindFeature {
			keywords("$slot")
		}
		return items
	}

	if len(pl.chain) == 0 {
		// The top of the file.
		switch {
		case pl.kind >= 0:
			keywords(keys(allowedKeys[pl.kind])...)
		case pl.name == "exports.yaml":
			keywords("$export")
		case pl.name == "yamldom.config.yaml":
			for _, n := range []string{"depth", "stdlib", "names", "preprocess"} {
				if !have[n] {
					add(Item{Label: n, Kind: ItemKeyword, Insert: n + ":", Start: start})
				}
			}
		}
		return items
	}

	// A key beside the head of a list item: "- $each: …" then "$content".
	if head, ok := pl.itemHead(); ok {
		switch head.key {
		case "$each":
			keywords("$key", "$content")
			return items
		case "$if":
			keywords("$content", "$else")
			return items
		}
	}

	parent := pl.chain[0]
	switch {
	case parent.key == "$head" && len(pl.chain) == 1:
		for _, n := range []string{"title", "lang", "dir", "charset", "meta", "link", "script", "base", "reset", "tokens", "fonts"} {
			if !have[n] {
				add(Item{Label: n, Kind: ItemKeyword, Insert: n + ":", Start: start})
			}
		}
	case parent.key == "$slots" && len(pl.chain) > 1:
		if t := pl.target(pl.chain[1].key); t != nil {
			for _, n := range keys(t.Slots) {
				if !have[n] {
					add(Item{Label: n, Kind: ItemSlot, Detail: "Slot of " + pl.chain[1].key, Insert: n + ":", Start: start})
				}
			}
		}
	case pl.target(parent.key) != nil && pl.kind != KindComp:
		t := pl.target(parent.key)
		for _, d := range t.Inputs {
			if !have[d.Name] {
				add(Item{Label: d.Name, Kind: ItemInput, Detail: inputSummary(d), Insert: d.Name + ":", Start: start})
			}
		}
		if len(t.Slots) > 0 {
			keywords("$slots")
		}
		if t.Kind == KindComp {
			keywords("$id")
		}
	case pl.kind == KindComp && a.spec(pl, parent.key) != nil:
		s := a.spec(pl, parent.key)
		names := keys(s.Attrs)
		if s.lib != nil {
			names = append(names, keys(s.lib.globals)...)
		}
		for _, n := range names {
			if have[n] {
				continue
			}
			decl, _ := s.lib.attrSpec(s, n)
			detail := decl.Type
			if decl.Type == "enum" {
				detail = strings.Join(decl.Enum, " | ")
			}
			if decl.Required {
				detail += ", required"
			}
			add(Item{Label: n, Kind: ItemAttribute, Detail: detail, Insert: n + ":", Start: start})
		}
		keywords("$content")
	}
	return items
}

func (a *Analysis) completeValue(pl *place) []Item {
	start := pl.start
	key := pl.here.key
	var items []Item
	values := func(detail string, vals ...string) {
		for _, v := range vals {
			items = append(items, Item{Label: v, Kind: ItemValue, Detail: detail, Start: start})
		}
	}
	files := func(folders []string, keep func(rel string) bool) {
		for _, folder := range folders {
			filepath.WalkDir(filepath.Join(a.Root, folder), func(full string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(a.Root, full)
				rel = filepath.ToSlash(rel)
				if keep == nil || keep(rel) {
					items = append(items, Item{Label: rel, Kind: ItemFile, Start: start})
				}
				return nil
			})
		}
	}
	if len(pl.chain) == 0 {
		switch key {
		case "$style":
			files([]string{"styles"}, nil)
		case "$script":
			files([]string{"scripts"}, nil)
		case "$db":
			files([]string{"data"}, func(rel string) bool { return !strings.HasSuffix(rel, ".yaml") })
		}
		return items
	}
	parent := pl.chain[0]
	switch {
	case parent.key == "$import":
		folders := []string{"components", "features", "data"}
		if pl.kind == KindComp {
			folders = []string{"specs", "data"}
		}
		files(folders, func(rel string) bool { return strings.HasSuffix(rel, ".yaml") })
	case parent.key == "$inputs":
		values("type", inputTypes...)
	case parent.key == "$head" && key == "reset":
		values("", "true")
	case pl.target(parent.key) != nil && pl.kind != KindComp:
		for _, d := range pl.target(parent.key).Inputs {
			if d.Name != key {
				continue
			}
			switch d.Type {
			case "enum":
				values("allowed value", d.Enum...)
			case "boolean":
				values("", "true", "false")
			}
		}
	case pl.kind == KindComp && a.spec(pl, parent.key) != nil:
		s := a.spec(pl, parent.key)
		if decl, ok := s.lib.attrSpec(s, key); ok {
			switch decl.Type {
			case "enum":
				values("allowed value", decl.Enum...)
			case "boolean":
				values("", "true", "false")
			}
		}
	}
	return items
}

// fileSummary describes a Component or Feature: its Inputs and Slots.
func fileSummary(t *File) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "**%s** `%s`", t.Kind, t.Rel)
	if len(t.Inputs) > 0 {
		sb.WriteString("\n\nInputs:\n")
		for _, d := range t.Inputs {
			fmt.Fprintf(&sb, "- `%s`: %s\n", d.Name, inputSummary(d))
		}
	}
	if len(t.Slots) > 0 {
		fmt.Fprintf(&sb, "\nSlots: `%s`", strings.Join(keys(t.Slots), "`, `"))
	}
	return strings.TrimRight(sb.String(), "\n")
}

// ---- hover ----

var interpAll = regexp.MustCompile(`\$\{([^}]*)\}`)

// word returns the key or name under the cursor on a line, with its columns.
func (pl *place) word() (string, int, int) {
	text := []rune(strings.TrimRight(pl.lines[pl.line], "\r"))
	isWord := func(r rune) bool {
		return r == '$' || r == '_' || r == '-' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}
	col := min(pl.col, len(text))
	from, to := col, col
	for from > 0 && isWord(text[from-1]) {
		from--
	}
	for to < len(text) && isWord(text[to]) {
		to++
	}
	return string(text[from:to]), from, to
}

// exprAt finds the ${…} (or $key value) under the cursor: the path up to and
// including the part the cursor is on, and that part's columns.
func (pl *place) exprAt() (parts []string, from, to int, ok bool) {
	full := strings.TrimRight(pl.lines[pl.line], "\r")
	spans := interpAll.FindAllStringSubmatchIndex(full, -1)
	t, _ := readLine(full)
	if t.colon && t.key == "$key" && t.val != "" {
		i := strings.LastIndex(full, t.val)
		spans = append(spans, []int{i, i + len(t.val), i, i + len(t.val)})
	}
	cursor := len(string([]rune(full)[:min(pl.col, len([]rune(full)))]))
	for _, m := range spans {
		if cursor < m[2] || cursor > m[3] {
			continue
		}
		expr := full[m[2]:m[3]]
		off := m[2] + len(expr) - len(strings.TrimLeft(expr, " "))
		for _, part := range strings.Split(strings.TrimSpace(expr), ".") {
			parts = append(parts, part)
			if cursor <= off+len(part) {
				return parts, len([]rune(full[:off])), len([]rune(full[:off+len(part)])), true
			}
			off += len(part) + 1
		}
		return parts, len([]rune(full[:m[2]])), len([]rune(full[:m[3]])), true
	}
	return nil, 0, 0, false
}

// long is a fuller display of a value than Sample, for hover.
func long(name string, v any) string {
	if IsCredential(name) {
		return "******"
	}
	switch x := v.(type) {
	case string:
		if r := []rune(x); len(r) > 200 {
			return fmt.Sprintf("%q", string(r[:200])+"…")
		}
		return fmt.Sprintf("%q", x)
	}
	return Sample(name, v)
}

// Hover describes what is under the cursor.
func (a *Analysis) Hover(full string, lines []string, line, col int) *Info {
	pl := a.placeAt(full, lines, line, col)
	if pl == nil {
		return nil
	}
	if parts, from, to, ok := pl.exprAt(); ok {
		return a.hoverExpr(pl, parts, from, to)
	}
	name, from, to := pl.word()
	if name == "" {
		return nil
	}
	t, _ := readLine(lines[line])
	info := func(text string) *Info { return &Info{Text: text, Start: from, End: to} }
	// Only the key of a line is described, not words in its value.
	if !t.colon && !t.dash || from != t.keyCol {
		return nil
	}
	chain := parents(lines, line, t.keyIndent())
	if t.dash {
		chain = parents(lines, line, t.indent+1)
	}
	pl.chain = chain
	if doc, ok := keywordDocs[name]; ok {
		return info("`" + name + "`\n\n" + doc)
	}
	if target := pl.target(name); target != nil && pl.kind != KindComp {
		return info(fileSummary(target))
	}
	if len(chain) > 0 {
		parent := chain[0]
		if target := pl.target(parent.key); target != nil && pl.kind != KindComp {
			for _, d := range target.Inputs {
				if d.Name == name {
					return info(fmt.Sprintf("Input `%s` of `%s`\n\n%s", name, parent.key, inputSummary(d)))
				}
			}
		}
		if parent.key == "$slots" && len(chain) > 1 {
			if target := pl.target(chain[1].key); target != nil && target.Slots[name] {
				return info(fmt.Sprintf("Slot `%s` of `%s`, declared in %s", name, chain[1].key, target.Rel))
			}
		}
		if pl.kind == KindComp {
			if s := a.spec(pl, parent.key); s != nil && !t.dash {
				if decl, ok := s.lib.attrSpec(s, name); ok {
					detail := decl.Type
					if decl.Type == "enum" {
						detail = "one of `" + strings.Join(decl.Enum, "`, `") + "`"
					}
					html := decl.Name
					if html == "" {
						html = a.p.htmlName(name)
					}
					text := fmt.Sprintf("Attribute `%s` of `<%s>`\n\n%s", name, s.Tag, detail)
					if html != name {
						text += fmt.Sprintf("\n\nwritten as `%s` in HTML", html)
					}
					if decl.Required {
						text += "\n\nrequired"
					}
					return info(text)
				}
			}
		}
	}
	if pl.kind == KindComp {
		if s := a.spec(pl, name); s != nil {
			return info(fmt.Sprintf("Element `<%s>`\n\nmay contain %s", s.Tag, contentWords(s)))
		}
	}
	if pl.file != nil && len(chain) > 0 && chain[0].key == "$inputs" {
		for _, d := range pl.file.Inputs {
			if d.Name == name {
				return info(a.inputText(pl.file, d))
			}
		}
	}
	return nil
}

func (a *Analysis) inputText(f *File, d InputDecl) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Input `%s`\n\n%s", d.Name, inputSummary(d))
	if a.p != nil {
		for _, u := range a.p.inputUses[f][d.Name] {
			fmt.Fprintf(&sb, "\n\nused as %s in %s:%d", long(d.Name, u.Value), u.File, u.Line)
		}
	}
	return sb.String()
}

func (a *Analysis) hoverExpr(pl *place, parts []string, from, to int) *Info {
	sc := a.scope(pl)
	b, known := sc[parts[0]]
	name := parts[len(parts)-1]
	expr := strings.Join(parts, ".")
	var sb strings.Builder
	fmt.Fprintf(&sb, "`${%s}`", expr)

	// The whole value as it will read, when it has several parts.
	if t, ok := readLine(pl.lines[pl.line]); ok && t.colon {
		val := strings.Trim(t.val, `"'`)
		if spans := interpAll.FindAllString(val, -1); len(spans) > 0 && val != spans[0] {
			complete := true
			whole := interpAll.ReplaceAllStringFunc(val, func(m string) string {
				p := strings.Split(strings.TrimSpace(m[2:len(m)-1]), ".")
				vals := resolve(sc, p)
				if len(vals) == 0 {
					complete = false
					return m
				}
				if IsCredential(p[len(p)-1]) {
					return "******"
				}
				return text(vals[0])
			})
			if complete {
				fmt.Fprintf(&sb, "\n\nthe whole value: %q", whole)
			}
		}
	}
	if !known {
		sb.WriteString("\n\nnot a name that can be read here")
		return &Info{Text: sb.String(), Start: from, End: to}
	}
	vals := resolve(sc, parts)
	switch {
	case b.input != nil && len(parts) == 1:
		sb.WriteString("\n\n" + strings.TrimPrefix(a.inputText(pl.file, *b.input), "Input `"+b.input.Name+"`\n\n"))
	case len(vals) == 0:
		sb.WriteString("\n\n(empty: no item has this value)")
	case b.loop || b.input != nil && len(vals) > 1:
		total := len(b.vals)
		fmt.Fprintf(&sb, "\n\n%s", long(name, vals[0]))
		if total > 1 {
			var more []string
			seen := map[string]bool{long(name, vals[0]): true}
			for _, v := range vals[1:] {
				if s := Sample(name, v); !seen[s] && len(more) < 3 {
					seen[s] = true
					more = append(more, s)
				}
			}
			fmt.Fprintf(&sb, "\n\nitem 1 of %d", total)
			if len(more) > 0 {
				sb.WriteString("; also " + strings.Join(more, ", "))
			}
		}
	default:
		fmt.Fprintf(&sb, "\n\n%s", long(name, vals[0]))
	}
	if len(vals) > 0 {
		if m, ok := vals[0].(map[string]any); ok && len(m) > 0 {
			sb.WriteString("\n")
			for _, row := range sampleRows("", m) {
				fmt.Fprintf(&sb, "\n- `%s`: %s", row.Name, row.Value)
			}
		}
	}
	if b.from != "" {
		sb.WriteString("\n\nfrom " + b.from)
	}
	return &Info{Text: sb.String(), Start: from, End: to}
}

// ---- definition ----

// findKey returns the line of a key directly below a top-level key of a file's
// text, such as an entry of $import or $inputs.
func findKey(lines []string, section, name string) (int, int, bool) {
	inside, indent := false, -1
	for i, l := range lines {
		t, ok := readLine(l)
		if !ok {
			continue
		}
		if t.indent == 0 && !t.dash {
			inside = t.key == section
			indent = -1
			continue
		}
		if inside {
			if indent < 0 {
				indent = t.indent
			}
			if t.indent == indent && t.key == name {
				return i, t.keyCol, true
			}
		}
	}
	return 0, 0, false
}

func readLines(p string, a *Analysis) []string {
	if a.p != nil {
		if raw, err := a.p.read(p); err == nil {
			return strings.Split(string(raw), "\n")
		}
	}
	return nil
}

// Definition finds where the name under the cursor is defined.
func (a *Analysis) Definition(full string, lines []string, line, col int) *Location {
	pl := a.placeAt(full, lines, line, col)
	if pl == nil {
		return nil
	}
	at := func(f *File) *Location { return &Location{Path: f.Path} }
	inFile := func(f *File, section, name string) *Location {
		if ln, c, ok := findKey(readLines(f.Path, a), section, name); ok {
			return &Location{Path: f.Path, Line: ln, Col: c, Len: len([]rune(name))}
		}
		return at(f)
	}
	here := func(ln, c int, name string) *Location {
		return &Location{Path: full, Line: ln, Col: c, Len: len([]rune(name))}
	}

	// A name inside ${…}: the import, Input or loop it comes from.
	if parts, _, _, ok := pl.exprAt(); ok {
		root := parts[0]
		for i := len(pl.chain) - 1; i >= 0; i-- { // a loop variable
			if m := eachText.FindStringSubmatch(strings.Trim(pl.chain[i].val, `"'`)); pl.chain[i].key == "$each" && m != nil && m[1] == root {
				for ln := pl.line; ln >= 0; ln-- {
					if t, ok := readLine(lines[ln]); ok && t.key == "$each" && strings.Contains(t.val, root+" in") {
						return here(ln, t.valCol, root)
					}
				}
			}
		}
		if root == "state" && a.p != nil && a.p.Index != nil {
			if len(parts) > 1 {
				return inFile(a.p.Index, "$state", parts[1])
			}
			return inFile(a.p.Index, "$state", "")
		}
		if ln, c, ok := findKey(lines, "$inputs", root); ok {
			return here(ln, c, root)
		}
		if ln, c, ok := findKey(lines, "$import", root); ok {
			return here(ln, c, root)
		}
		return nil
	}

	t, ok := readLine(lines[line])
	if !ok {
		return nil
	}
	name, from, _ := pl.word()
	chain := parents(lines, line, t.keyIndent())
	if t.dash {
		chain = parents(lines, line, t.indent+1)
	}

	// The path of an import, a stylesheet or a script: the file itself.
	if t.colon && col >= t.valCol && t.val != "" {
		value := strings.Trim(t.val, `"'`)
		isImport := len(chain) > 0 && chain[0].key == "$import"
		if isImport || t.indent == 0 && (t.key == "$style" || t.key == "$script" || t.key == "$db") {
			base := a.Root
			if pl.file != nil {
				base = pl.file.Base
			}
			if i := strings.IndexAny(value, "@#"); strings.Contains(value, "://") && i > 0 {
				return nil // a remote Package has no file to open
			}
			target := filepath.Join(base, filepath.FromSlash(value))
			if st, err := os.Stat(target); err == nil {
				if st.IsDir() {
					target = filepath.Join(target, "exports.yaml")
				}
				return &Location{Path: target}
			}
		}
		return nil
	}
	if from != t.keyCol || pl.file == nil {
		return nil
	}
	// A use: the Component or Feature file.
	if target := pl.target(name); target != nil && pl.kind != KindComp && (t.dash || len(chain) == 0) {
		return at(target)
	}
	if len(chain) > 0 {
		parent := chain[0]
		// An Input given to a use: its declaration.
		if target := pl.target(parent.key); target != nil && pl.kind != KindComp {
			return inFile(target, "$inputs", name)
		}
		// A Slot being filled: where the Slot is left open.
		if parent.key == "$slots" && len(chain) > 1 {
			if target := pl.target(chain[1].key); target != nil {
				for i, l := range readLines(target.Path, a) {
					if st, ok := readLine(l); ok && st.key == "$slot" && st.val == name {
						return &Location{Path: target.Path, Line: i, Col: st.valCol, Len: len([]rune(name))}
					}
				}
				return at(target)
			}
		}
		// An entry of $import: the file it names.
		if parent.key == "$import" {
			if target := pl.target(name); target != nil {
				return at(target)
			}
		}
	}
	// An Element from a custom Spec: the Spec file.
	if pl.kind == KindComp {
		for full, f := range a.p.files {
			if f.Kind == KindSpec && f.Spec != nil && f.Spec == pl.file.Specs[name] {
				return &Location{Path: full}
			}
		}
	}
	return nil
}

// Files lists the yamldom files the analysis loaded, for an editor that wants
// to clear what it showed before.
func (a *Analysis) Files() []string {
	var out []string
	if a.p != nil {
		for full := range a.p.files {
			out = append(out, full)
		}
	}
	sort.Strings(out)
	return out
}
