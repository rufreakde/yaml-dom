package compiler

import "sort"

// ElementDoc describes one Element of the Standard library, for documentation.
type ElementDoc struct {
	Name       string // as written in yamldom
	Tag        string // as written in HTML
	Void       bool
	Categories []string
	Content    []string
	Attrs      []AttrDoc
}

// AttrDoc describes one attribute.
type AttrDoc struct {
	Name     string // as written in yamldom
	HTML     string // as written in HTML
	Type     string
	Enum     []string
	Required bool
}

// Packages lists the packages of the Standard library.
func Packages() []string { return []string{"html5", "svg", "mathml"} }

// Library returns the Elements of one Standard library package and the
// attributes every Element of it takes.
func Library(pkg string) (elements []ElementDoc, globals []AttrDoc, err error) {
	libs, err := standardLibrary()
	if err != nil {
		return nil, nil, err
	}
	lib := libs[pkg]
	if lib == nil {
		return nil, nil, prob("stdlib-package", "the Standard library has no package named `%s`", pkg).
			help("the packages are %s.", nameList(pkg, keys(libs))).example("html5")
	}
	p := &Project{}
	attrs := func(m map[string]AttrSpec) []AttrDoc {
		var out []AttrDoc
		for _, name := range keys(m) {
			a := m[name]
			html := a.Name
			if html == "" {
				html = p.htmlName(name)
			}
			out = append(out, AttrDoc{Name: name, HTML: html, Type: a.Type, Enum: a.Enum, Required: a.Required})
		}
		return out
	}
	for _, name := range keys(lib.specs) {
		s := lib.specs[name]
		cats := keys(s.Categories)
		sort.Strings(cats)
		elements = append(elements, ElementDoc{Name: name, Tag: s.Tag, Void: s.Void, Categories: cats, Content: s.Content, Attrs: attrs(s.Attrs)})
	}
	return elements, attrs(lib.globals), nil
}
