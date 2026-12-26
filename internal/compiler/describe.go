package compiler

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// This file answers questions about a Project so that a person or an AI
// assistant does not have to read every file to learn what is in it: what
// pages there are, what a Component takes, what a Data file holds.

// ProblemJSON is a Problem as data, for programs.
type ProblemJSON struct {
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Column   int    `json:"column,omitempty"`
	Length   int    `json:"length,omitempty"`
	Label    string `json:"label,omitempty"`
	Help     string `json:"help"`
	// Replace is the corrected text for the marked characters. It is present
	// only when the fix is that mechanical.
	Replace *string `json:"replace,omitempty"`
	Example string  `json:"example,omitempty"`
	Values  []Row   `json:"values,omitempty"`
	Output  string  `json:"output,omitempty"`
}

// ReportJSON is the outcome of a check or build as data.
type ReportJSON struct {
	OK       bool          `json:"ok"`
	Errors   int           `json:"errors"`
	Warnings int           `json:"warnings"`
	Problems []ProblemJSON `json:"problems"`
	Written  []string      `json:"written,omitempty"`
}

// Report turns the outcome of a run into data.
func Report(problems Problems, written []string, failed bool) ReportJSON {
	e, w := problems.Count()
	out := ReportJSON{OK: !failed, Errors: e, Warnings: w, Problems: []ProblemJSON{}, Written: written}
	for _, p := range problems {
		j := ProblemJSON{Kind: p.ID, Severity: p.Severity.String(), Message: p.Message, File: p.File, Line: p.Line,
			Column: p.Col, Label: p.Label, Help: p.Help, Example: p.Example, Values: p.Rows, Output: p.Output}
		if p.Line > 0 {
			j.Length = p.Len
		}
		if p.HasReplace {
			r := p.Replace
			j.Replace = &r
		}
		out.Problems = append(out.Problems, j)
	}
	return out
}

func (p *Project) recordUsedBy(target, f *File, line int) {
	if !p.offline {
		return
	}
	if p.usedBy == nil {
		p.usedBy = map[*File][]string{}
	}
	at := fmt.Sprintf("%s:%d", f.Rel, line)
	for _, seen := range p.usedBy[target] {
		if seen == at {
			return
		}
	}
	p.usedBy[target] = append(p.usedBy[target], at)
}

// InputInfo describes one Input.
type InputInfo struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Enum     []string `json:"enum,omitempty"`
	Required bool     `json:"required"`
	Default  any      `json:"default,omitempty"`
}

// PartInfo describes a Component or a Feature.
type PartInfo struct {
	Kind   string      `json:"kind"`
	Name   string      `json:"name"`
	File   string      `json:"file"`
	Inputs []InputInfo `json:"inputs"`
	Slots  []string    `json:"slots"`
	Style  string      `json:"style,omitempty"`
	Script string      `json:"script,omitempty"`
	UsedIn []string    `json:"usedIn,omitempty"`
}

// FieldInfo is one field of a Data file with a sample of its value.
type FieldInfo struct {
	Name   string `json:"name"`
	Sample string `json:"sample"`
}

// DataInfo describes a Data file or Query file.
type DataInfo struct {
	Kind   string      `json:"kind"`
	Name   string      `json:"name"`
	File   string      `json:"file"`
	Shape  string      `json:"shape"` // "list", "map" or "value"
	Items  int         `json:"items,omitempty"`
	Fields []FieldInfo `json:"fields"`
}

// PageInfo is one page the Project writes.
type PageInfo struct {
	Address string `json:"address"`
	File    string `json:"file"`
}

// Overview is a Project at a glance.
type Overview struct {
	Project    string      `json:"project"`
	Pages      []PageInfo  `json:"pages"`
	Components []PartInfo  `json:"components"`
	Features   []PartInfo  `json:"features"`
	Data       []DataInfo  `json:"data"`
	State      []FieldInfo `json:"state"`
	Packages   []string    `json:"stdlib"`
	Problems   ReportJSON  `json:"problems"`
}

func (a *Analysis) part(f *File) PartInfo {
	info := PartInfo{Kind: strings.ToLower(f.Kind.String()), Name: f.Name, File: f.Rel, Inputs: []InputInfo{}, Slots: keys(f.Slots)}
	for _, d := range f.Inputs {
		in := InputInfo{Name: d.Name, Type: d.Type, Enum: d.Enum, Required: !d.HasDefault && !d.Optional}
		if d.HasDefault && d.Default != nil {
			in.Default = d.Default
		}
		info.Inputs = append(info.Inputs, in)
	}
	if n := f.Top["$style"]; n != nil {
		info.Style = n.Value
	}
	if n := f.Top["$script"]; n != nil {
		info.Script = n.Value
	}
	info.UsedIn = append(info.UsedIn, a.p.usedBy[f]...)
	sort.Strings(info.UsedIn)
	return info
}

func (a *Analysis) data(f *File) DataInfo {
	info := DataInfo{Kind: "data file", Name: f.Name, File: f.Rel, Shape: "value", Fields: []FieldInfo{}}
	if strings.HasSuffix(f.Rel, ".query.yaml") {
		info.Kind = "query file"
	}
	var vals []any
	switch v := f.Value.(type) {
	case []any:
		info.Shape, info.Items, vals = "list", len(v), v
	case map[string]any:
		info.Shape, vals = "map", []any{v}
	}
	names, sample := fields(vals)
	for _, name := range names {
		if info.Shape == "list" && name == "length" {
			continue
		}
		info.Fields = append(info.Fields, FieldInfo{name, Sample(name, sample[name])})
	}
	return info
}

func (a *Analysis) overview() Overview {
	p := a.p
	o := Overview{Project: filepath.Base(p.Root), Pages: []PageInfo{}, Components: []PartInfo{}, Features: []PartInfo{}, Data: []DataInfo{}, State: []FieldInfo{}}
	for _, d := range p.outputs {
		o.Pages = append(o.Pages, PageInfo{Address: d.address, File: d.file})
	}
	var files []*File
	for _, f := range p.files {
		if !f.broken && !f.External {
			files = append(files, f)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Rel < files[j].Rel })
	for _, f := range files {
		switch {
		case f.Kind == KindComp:
			o.Components = append(o.Components, a.part(f))
		case f.Kind == KindFeature:
			o.Features = append(o.Features, a.part(f))
		case f.Kind == KindData:
			o.Data = append(o.Data, a.data(f))
		}
	}
	for _, name := range keys(p.State) {
		o.State = append(o.State, FieldInfo{name, Sample(name, p.State[name])})
	}
	o.Packages = keys(p.enabled)
	o.Problems = Report(a.Problems, nil, false)
	e, _ := a.Problems.Count()
	o.Problems.OK = e == 0
	return o
}

// ---- text forms: short, and aligned so they can be read at a glance ----

func inputText(in InputInfo) string {
	t := in.Type
	if in.Type == "enum" {
		t = strings.Join(in.Enum, "|")
	}
	switch {
	case in.Default != nil:
		return fmt.Sprintf("%s:%s=%s", in.Name, t, text(in.Default))
	case !in.Required:
		return fmt.Sprintf("%s?:%s", in.Name, t)
	}
	return in.Name + ":" + t
}

func table(sb *strings.Builder, rows [][]string) {
	wide := 0
	for _, r := range rows {
		wide = max(wide, len([]rune(r[0])))
	}
	for _, r := range rows {
		line := "  " + r[0] + strings.Repeat(" ", wide-len([]rune(r[0]))+2) + strings.Join(r[1:], "  ")
		sb.WriteString(strings.TrimRight(line, " ") + "\n")
	}
}

func partLine(pt PartInfo) []string {
	var ins []string
	for _, in := range pt.Inputs {
		ins = append(ins, inputText(in))
	}
	row := []string{pt.Name, strings.Join(ins, " ")}
	if len(pt.Slots) > 0 {
		row = append(row, "slots: "+strings.Join(pt.Slots, ", "))
	}
	return row
}

func (o Overview) text() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "project %s\n", o.Project)
	section := func(title string, rows [][]string) {
		if len(rows) == 0 {
			return
		}
		sb.WriteString(title + "\n")
		table(&sb, rows)
	}
	// A Page written once per item is listed once, with how many it makes.
	var rows [][]string
	for i := 0; i < len(o.Pages); {
		j := i
		for j < len(o.Pages) && o.Pages[j].File == o.Pages[i].File {
			j++
		}
		row := []string{o.Pages[i].Address, o.Pages[i].File}
		if n := j - i; n > 1 {
			row = append(row, fmt.Sprintf("(%d pages, one per item)", n))
		}
		rows = append(rows, row)
		i = j
	}
	section("pages", rows)
	rows = nil
	for _, c := range o.Components {
		rows = append(rows, partLine(c))
	}
	section("components", rows)
	rows = nil
	for _, f := range o.Features {
		rows = append(rows, partLine(f))
	}
	section("features", rows)
	rows = nil
	for _, d := range o.Data {
		var names []string
		for _, f := range d.Fields {
			names = append(names, f.Name)
		}
		shape := d.Shape
		if d.Shape == "list" {
			shape = plural(d.Items, "item")
		}
		rows = append(rows, []string{d.Name, shape + ": " + strings.Join(names, ", ")})
	}
	section("data", rows)
	rows = nil
	for _, s := range o.State {
		rows = append(rows, []string{s.Name, s.Sample})
	}
	section("state", rows)
	if o.Problems.Errors+o.Problems.Warnings > 0 {
		fmt.Fprintf(&sb, "problems  %s, %s (run: yamldom check)\n", plural(o.Problems.Errors, "error"), plural(o.Problems.Warnings, "warning"))
	}
	return sb.String()
}

func (pt PartInfo) text() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s %s  %s\n", pt.Kind, pt.Name, pt.File)
	if len(pt.Inputs) > 0 {
		sb.WriteString("inputs\n")
		var rows [][]string
		for _, in := range pt.Inputs {
			t := in.Type
			if in.Type == "enum" {
				t = strings.Join(in.Enum, "|")
			}
			note := "required"
			switch {
			case in.Default != nil:
				note = "default " + Sample(in.Name, in.Default)
			case !in.Required:
				note = "optional"
			}
			rows = append(rows, []string{in.Name, t, note})
		}
		table(&sb, rows)
	} else {
		sb.WriteString("inputs  none\n")
	}
	if len(pt.Slots) > 0 {
		sb.WriteString("slots  " + strings.Join(pt.Slots, ", ") + "\n")
	}
	if pt.Style != "" {
		sb.WriteString("style  " + pt.Style + "\n")
	}
	if pt.Script != "" {
		sb.WriteString("script  " + pt.Script + "\n")
	}
	if len(pt.UsedIn) > 0 {
		sb.WriteString("used in\n")
		for _, u := range pt.UsedIn {
			sb.WriteString("  " + u + "\n")
		}
	} else {
		sb.WriteString("used in  nowhere yet\n")
	}
	return sb.String()
}

func (d DataInfo) text() string {
	var sb strings.Builder
	shape := d.Shape
	if d.Shape == "list" {
		shape = "list of " + plural(d.Items, "item")
	}
	fmt.Fprintf(&sb, "%s %s  %s  %s\n", d.Kind, d.Name, d.File, shape)
	if len(d.Fields) > 0 {
		sb.WriteString("fields\n")
		var rows [][]string
		for _, f := range d.Fields {
			rows = append(rows, []string{f.Name, f.Sample})
		}
		table(&sb, rows)
	}
	return sb.String()
}

func elementText(pkg string, e ElementDoc, globals []AttrDoc) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "element %s  <%s>  %s\n", e.Name, e.Tag, pkg)
	if e.Void {
		sb.WriteString("content  none (no closing tag)\n")
	} else {
		sb.WriteString("content  " + strings.Join(e.Content, ", ") + "\n")
	}
	row := func(a AttrDoc) []string {
		t := a.Type
		if a.Type == "enum" {
			t = strings.Join(a.Enum, "|")
		}
		if a.Required {
			t += "  required"
		}
		if a.HTML != a.Name {
			t += "  (" + a.HTML + ")"
		}
		return []string{a.Name, t}
	}
	if len(e.Attrs) > 0 {
		sb.WriteString("attributes\n")
		var rows [][]string
		for _, a := range e.Attrs {
			rows = append(rows, row(a))
		}
		table(&sb, rows)
	}
	var names []string
	for _, g := range globals {
		names = append(names, g.Name)
	}
	sb.WriteString("on every element  " + strings.Join(names, " ") + "\n")
	return sb.String()
}

// ImpactNode is one file in the tree of what a change reaches: the files that
// import it, and for a page the addresses it is written to.
type ImpactNode struct {
	File   string       `json:"file"`
	Kind   string       `json:"kind"`
	Pages  []string     `json:"pages,omitempty"`
	UsedBy []ImpactNode `json:"usedBy,omitempty"`
}

// Impact is what changing one file reaches.
type Impact struct {
	Name       string     `json:"name"`
	Tree       ImpactNode `json:"tree"`
	Pages      []string   `json:"pages"`
	TotalPages int        `json:"totalPages"`
}

func (a *Analysis) impact(f *File) Impact {
	users := map[*File][]*File{}
	for _, g := range a.p.files {
		for _, d := range g.deps {
			users[d] = append(users[d], g)
		}
	}
	reached := map[string]bool{}
	var node func(f *File, path map[*File]bool) ImpactNode
	node = func(f *File, path map[*File]bool) ImpactNode {
		n := ImpactNode{File: f.Rel, Kind: strings.ToLower(f.Kind.String())}
		if strings.HasSuffix(f.Rel, ".query.yaml") {
			n.Kind = "query file"
		}
		for _, o := range a.p.outputs {
			if o.file == f.Rel {
				n.Pages = append(n.Pages, o.address)
				reached[o.address] = true
			}
		}
		list := users[f]
		sort.Slice(list, func(i, j int) bool { return list[i].Rel < list[j].Rel })
		path[f] = true
		for i, u := range list {
			if path[u] || (i > 0 && list[i-1] == u) {
				continue
			}
			n.UsedBy = append(n.UsedBy, node(u, path))
		}
		delete(path, f)
		return n
	}
	out := Impact{Name: f.Name, Tree: node(f, map[*File]bool{}), TotalPages: len(a.p.outputs)}
	out.Pages = keys(reached)
	return out
}

func (im Impact) text() string {
	var sb strings.Builder
	pages := func(n ImpactNode) string {
		switch len(n.Pages) {
		case 0:
			return ""
		case 1:
			return "  ->  " + n.Pages[0]
		}
		return fmt.Sprintf("  ->  %s (+%d more)", n.Pages[0], len(n.Pages)-1)
	}
	var walk func(n ImpactNode, prefix string)
	walk = func(n ImpactNode, prefix string) {
		for i, u := range n.UsedBy {
			branch, next := "├─ ", "│  "
			if i == len(n.UsedBy)-1 {
				branch, next = "└─ ", "   "
			}
			sb.WriteString(prefix + branch + u.File + pages(u) + "\n")
			walk(u, prefix+next)
		}
	}
	sb.WriteString(im.Tree.File + pages(im.Tree) + "\n")
	walk(im.Tree, "")
	switch {
	case len(im.Pages) == 0:
		sb.WriteString("\nno page uses it: a change reaches nothing that is built\n")
	default:
		fmt.Fprintf(&sb, "\na change reaches %d of %s\n", len(im.Pages), plural(im.TotalPages, "page"))
	}
	return sb.String()
}

// Describe answers one question about the Project in root. With no words it
// gives the Project at a glance; with a name, the Component, Feature or Data
// file of that name; with "element" and a name, an Element of the Standard
// library. It returns the answer as text and as data.
func Describe(root string, words []string) (string, any, error) {
	return DescribeWith(root, words, false)
}

// DescribeWith is Describe; with impact set, the answer about a named file is
// the tree of everything a change to it reaches, down to the pages.
func DescribeWith(root string, words []string, impact bool) (string, any, error) {
	if impact && (len(words) == 0 || words[0] == "element") {
		return "", nil, prob("describe-what", "`--impact` needs the name of a Component, Feature or Data file").
			help("it shows what a change to that file reaches.").example("yamldom describe card --impact")
	}
	if len(words) >= 1 && words[0] == "element" {
		if len(words) < 2 {
			return "", nil, prob("describe-what", "`describe element` needs the name of an Element").
				help("name the Element as it is written in yamldom.").example("yamldom describe element img")
		}
		var all []string
		for _, pkg := range Packages() {
			list, globals, err := Library(pkg)
			if err != nil {
				return "", nil, err
			}
			for _, e := range list {
				if e.Name == words[1] {
					return elementText(pkg, e, globals), e, nil
				}
				all = append(all, e.Name)
			}
		}
		return "", nil, prob("describe-unknown", "there is no Element named `%s`", words[1]).
			help("Elements are named as in HTML; a custom one is described by its Spec file.").suggest(words[1], all, "yamldom describe element %s")
	}
	a := Analyze(root, nil)
	if a.p == nil || a.p.Index == nil {
		return "", nil, a.Problems
	}
	if len(words) == 0 {
		o := a.overview()
		return o.text(), o, nil
	}
	name := strings.TrimPrefix(filepath.ToSlash(words[0]), "./")
	var texts []string
	var found []any
	var known []string
	var files []*File
	for _, f := range a.p.files {
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Rel < files[j].Rel })
	for _, f := range files {
		if f.broken || f.Kind == KindIndex || f.Kind == KindPage || f.Kind == KindSpec {
			continue
		}
		known = append(known, f.Name)
		if f.Name != name && f.Rel != name {
			continue
		}
		if impact {
			im := a.impact(f)
			texts, found = append(texts, im.text()), append(found, im)
			continue
		}
		if f.Kind == KindData {
			d := a.data(f)
			texts, found = append(texts, d.text()), append(found, d)
		} else {
			pt := a.part(f)
			texts, found = append(texts, pt.text()), append(found, pt)
		}
	}
	if len(found) == 0 {
		pr := prob("describe-unknown", "this Project has no Component, Feature or Data file named `%s`", name)
		if len(known) == 0 {
			return "", nil, pr.help("nothing is imported yet. `yamldom describe` on its own lists what the Project holds.").example("yamldom describe")
		}
		pr.help("it has %s.", nameList(name, known)).suggest(name, known, "yamldom describe %s")
		if pr.HasReplace { // there is no source line to correct, so show the command
			pr.example("yamldom describe %s", pr.Replace)
			pr.HasReplace, pr.Replace = false, ""
		}
		return "", nil, pr
	}
	if len(found) == 1 {
		return texts[0], found[0], nil
	}
	return strings.Join(texts, "\n"), found, nil
}

// JSON writes a value the way every yamldom command prints data.
func JSON(v any) string {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(raw)
}
