package compiler

import (
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// A preview shows every Component on a page of its own, apart from the site,
// once per set of Inputs named in its $preview block:
//
//	$preview:
//	  default: { title: Oak Stool, price: 129 }
//	  onSale:  { title: Oak Stool, price: 89, badge: Sale, $width: 320 }
//
// $width, in pixels, shows the Component no wider than that, for one that
// normally sits in a column.
//
// A Component without $preview is shown once with values made up from the
// types of its Inputs. The preview pages use the Project's own $head, so
// Design tokens, fonts and the Reset apply as they do on the site.

// previewSet is one named set of Inputs.
type previewSet struct {
	name   *yaml.Node
	inputs *yaml.Node
}

// PreviewDir is the folder previews are written to, beside dist.
const PreviewDir = "previews"

// Preview builds the preview pages of the Project in root into root/previews.
func Preview(root string) (*Result, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return &Result{}, AsProblems(err)
	}
	return BuildWith(abs, Options{Preview: true, OutDir: filepath.Join(abs, PreviewDir)})
}

func scalar(tag, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

// naming only lends its name mapping to invented.
var naming = &Project{}

// invented makes up Inputs for a Component that names none to preview with.
func invented(f *File) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, d := range f.Inputs {
		var v *yaml.Node
		switch d.Type {
		case "number":
			v = scalar("!!int", "12")
		case "boolean":
			v = scalar("!!bool", "true")
		case "enum":
			v = scalar("!!str", d.Enum[0])
		case "list":
			v = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		case "map":
			v = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		default:
			// The Input's own name, written as words: imageAlt becomes "Image alt".
			words := strings.ReplaceAll(naming.htmlName(d.Name), "-", " ")
			v = scalar("!!str", strings.ToUpper(words[:1])+words[1:])
		}
		m.Content = append(m.Content, scalar("!!str", d.Name), v)
	}
	return m
}

// previewDocuments lists the preview pages: one that links to every Component,
// then one per Component.
func (b *builder) previewDocuments() ([]*document, error) {
	p := b.p
	var rels []string
	dir := filepath.Join(p.Root, "components")
	if dirExists(dir) {
		err := filepath.WalkDir(dir, func(full string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(full, ".comp.yaml") {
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
	sc := &Scope{vars: map[string]any{}, state: p.State, p: p}
	listing := &document{name: "preview", sc: sc, preview: true}
	listing.file = &File{Rel: "index.yaml", Kind: KindPage, Name: "preview", Top: map[string]*yaml.Node{}}
	docs := []*document{listing}
	for _, rel := range rels {
		f, err := p.load(rel)
		if err != nil {
			p.catch(err)
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(rel, "components/"), ".comp.yaml")
		var sets []previewSet
		switch n := f.Top["$preview"]; {
		case n == nil:
			sets = []previewSet{{scalar("!!str", "made up from the Input types"), invented(f)}}
		case n.Kind != yaml.MappingNode:
			p.report(f.prob(n, "preview-shape", "`$preview` must be a map of names to sets of Inputs").label("not a map").
				help("each entry names one way to show the Component and gives the Inputs for it.").
				example("$preview:\n  default: { title: Oak Stool, price: 129 }\n  onSale: { title: Oak Stool, price: 89, badge: Sale }"))
			continue
		default:
			for i := 0; i+1 < len(n.Content); i += 2 {
				sets = append(sets, previewSet{n.Content[i], n.Content[i+1]})
			}
		}
		// The page stands in for a file that uses the Component, and borrows
		// the Component's own text so a Problem in $preview points into it.
		host := &File{Rel: f.Rel, Path: f.Path, Base: f.Base, Kind: KindPage, Name: "preview", Top: map[string]*yaml.Node{},
			Imports: map[string]*File{f.Name: f}, Packages: map[string]*Package{}, Data: map[string]any{},
			Specs: map[string]*Spec{}, Slots: map[string]bool{}, Broken: map[string]bool{}, lines: f.lines}
		docs = append(docs, &document{file: host, name: "preview", out: name, sc: sc, preview: true, comp: f, sets: sets})
		listing.listing = append(listing.listing, name)
	}
	return docs, nil
}

const (
	labelStyle = "font:600 12px/1.4 system-ui,sans-serif;letter-spacing:.06em;text-transform:uppercase;color:#6b7280;margin:28px 16px 10px;padding-top:14px;border-top:1px solid #d1d5db"
	titleStyle = "font:700 22px/1.2 system-ui,sans-serif;margin:20px 16px 4px;color:#111827"
	linkStyle  = "font:14px/1.9 ui-monospace,Consolas,monospace;margin:0 16px"
)

func labelled(tag, style, text string) *Element {
	return &Element{Tag: tag, Attrs: []Attr{{Name: "style", Value: style}, {Name: "data-yd-preview", Bare: true}}, Children: []Node{Text(text)}}
}

// renderPreview writes one preview page.
func (b *builder) renderPreview(d *document) (string, error) {
	dc := &docCtx{ids: map[string]bool{}, usedSet: map[*File]bool{}}
	ex := &ectx{doc: dc, path: []string{"preview"}, counters: map[string]int{}}
	body := &Element{Tag: "body"}
	prefix := ""
	if d.out != "" {
		prefix = strings.Repeat("../", strings.Count(d.out, "/")+1)
	}
	if d.comp == nil {
		body.Children = append(body.Children, labelled("h1", titleStyle, "Components"))
		for _, name := range d.listing {
			link := &Element{Tag: "a", Attrs: []Attr{{Name: "href", Value: name + "/"}}, Children: []Node{Text(name)}}
			body.Children = append(body.Children, &Element{Tag: "p", Attrs: []Attr{{Name: "style", Value: linkStyle}}, Children: []Node{link}})
		}
	} else {
		body.Children = append(body.Children, labelled("h1", titleStyle, path.Base(d.out)))
		for _, set := range d.sets {
			body.Children = append(body.Children, labelled("p", labelStyle, set.name.Value))
			name := scalar("!!str", d.comp.Name)
			name.Line, name.Column = set.name.Line, set.name.Column
			// $width is not an Input: it says how wide the Component is shown.
			inputs, frame := set.inputs, "margin:0 16px"
			if w := get(inputs, "$width"); w != nil {
				frame += ";max-width:" + w.Value + "px"
				inputs = withoutKey(inputs, "$width")
			}
			nodes, err := b.use(name, inputs, d.file, d.sc, ex, nil)
			if err != nil {
				b.p.catch(err)
				continue
			}
			body.Children = append(body.Children, &Element{Tag: "div", Attrs: []Attr{{Name: "style", Value: frame}, {Name: "data-yd-preview", Bare: true}}, Children: nodes})
		}
	}
	lines, htmlAttrs, err := b.head(d, dc, prefix)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n")
	(&Element{Tag: "html", Attrs: htmlAttrs}).render(&sb)
	out := strings.TrimSuffix(sb.String(), "</html>")
	return out + "\n<head>\n" + strings.Join(lines, "\n") + "\n</head>\n" + renderAll([]Node{body}) + "\n</html>\n", nil
}
