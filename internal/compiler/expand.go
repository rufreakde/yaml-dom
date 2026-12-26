package compiler

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// docCtx is the state of one Document being built.
type docCtx struct {
	ids     map[string]bool
	used    []*File
	usedSet map[*File]bool
}

func (d *docCtx) markUsed(f *File) {
	if !d.usedSet[f] {
		d.usedSet[f] = true
		d.used = append(d.used, f)
	}
}

// ectx is where a use sits, for generating Component ids: the Document and
// enclosing Features, the per-name counters of that Feature, and the loop key.
type ectx struct {
	doc      *docCtx
	path     []string
	counters map[string]int
	loopKey  string
}

type fills map[string][]Node

type builder struct {
	p        *Project
	release  bool
	usedAll  []*File
	usedSeen map[*File]bool
	scripts  map[*File]string
	distDir  string
	// hookCache, if set, keeps preprocessor output between builds.
	hookCache string
	// preview builds the Component previews in place of the site; label is
	// the name of the folder written to, as shown in what was written.
	preview bool
	label   string
}

func get(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// commentEsc keeps a comment from ending early. "--" on its own is allowed.
var commentEsc = strings.NewReplacer("-->", "-- >", "--!>", "--! >")

var eachRe = regexp.MustCompile(`^\s*(\w+)\s+in\s+\$\{([^}]+)\}\s*$`)

type bodyFn func(body *yaml.Node, sc *Scope, ex *ectx) ([]Node, error)

const loopExample = "- $each: product in ${products}\n  $key: product.id\n  $content:\n    - card:\n        title: ${product.name}"

// control handles the items that are not a use or an Element: $slot, $if, $each.
func (b *builder) control(item *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills, body bodyFn) ([]Node, bool, error) {
	p := b.p
	if n := get(item, "$slot"); n != nil {
		if f.Kind != KindComp && f.Kind != KindFeature {
			return nil, true, f.prob(item, "slot-outside", "`$slot` is only allowed in a Component or a Feature").label("this is %s", f.Kind.a()).
				help("a Slot is a gap that a Component or Feature leaves open. In %s you fill Slots, under `$slots` of a use.", f.Kind.a()).
				example("- card:\n    $slots:\n      %s:\n        - badge:\n            label: New", n.Value)
		}
		return slots[n.Value], true, nil
	}
	if n := get(item, "$if"); n != nil {
		holds, err := p.test(f, sc, n)
		if err != nil {
			return nil, true, err
		}
		branch := get(item, "$content")
		if !holds {
			branch = get(item, "$else")
		}
		if branch == nil {
			return nil, true, nil
		}
		nodes, err := body(branch, sc, ex)
		return nodes, true, err
	}
	if n := get(item, "$each"); n != nil {
		m := eachRe.FindStringSubmatch(n.Value)
		if m == nil {
			return nil, true, f.prob(n, "each-form", "`$each` must read `item in ${list}`").label("not in that form").
				help("name one item, then the list it comes from. The name is yours to choose and is what `${…}` uses inside the loop.").
				example(loopExample)
		}
		lv, err := p.lookup(f, sc, n, m[2])
		if err != nil {
			return nil, true, err
		}
		items, ok := lv.([]any)
		if !ok && lv != Missing {
			return nil, true, notAList(f, n, m[2], lv)
		}
		p.knowPeers(items)
		keyN := get(item, "$key")
		seenKeys := map[string]bool{}
		var out []Node
		for _, it := range items {
			sc2 := sc.child(m[1], it)
			ex2 := *ex
			if keyN != nil {
				quiet := *sc2 // an empty key is reported below, once
				quiet.quiet = true
				kv, err := p.lookup(f, &quiet, keyN, keyN.Value)
				if err != nil {
					return nil, true, err
				}
				k := strings.Join(strings.Fields(text(kv)), "-")
				if k == "" {
					pr := f.prob(keyN, "key-missing", "an item has no `%s`, and `$key` needs a value on every item", keyN.Value).label("empty on an item").
						help("the key gives each item its own id in the page, so every item must have one. Choose a value all items have.")
					if im, ok := it.(map[string]any); ok && len(im) > 0 {
						pr.rows(sampleRows("", im))
					}
					return nil, true, pr.example("$key: %s.id", m[1])
				}
				if seenKeys[k] {
					return nil, true, f.prob(keyN, "key-duplicate", "two items share the `$key` value `%s`", k).label("not different for each item").
						help("ids in the page are made from the key, and two Elements cannot share an id. Choose a value that differs from item to item.").
						example("$key: %s.id", m[1])
				}
				seenKeys[k] = true
				if ex.loopKey != "" {
					k = ex.loopKey + "-" + k
				}
				ex2.loopKey = k
			}
			nodes, err := body(get(item, "$content"), sc2, &ex2)
			if err != nil {
				return nil, true, err
			}
			out = append(out, nodes...)
		}
		return out, true, nil
	}
	return nil, false, nil
}

func notAList(f *File, n *yaml.Node, expr string, v any) *Problem {
	pr := prob("each-not-list", "`%s` is %s, and `$each` needs a list", expr, kindWord(v)).
		in(f, f.within(n, expr, 0, len(expr))).label("not a list")
	if m, ok := v.(map[string]any); ok {
		var lists []string
		for _, k := range keys(m) {
			if _, isList := m[k].([]any); isList {
				lists = append(lists, k)
			}
		}
		if len(lists) > 0 {
			return pr.help("`%s` is a map. Loop over a list inside it.", expr).rows(sampleRows("", m)).replace(expr + "." + lists[0])
		}
	}
	return pr.help("a loop repeats its content once per item of a list. In a Data file, a list is written with a `- ` in front of each item.").
		example("# data/products.data.yaml\n- name: Oak Stool\n- name: Clay Mug")
}

const useExample = "$body:\n  - hero:\n      title: Welcome\n  - productList:"

// uses expands a list of Component and Feature uses, as found in an Index, a
// Page, a Feature or a Slot fill. f is the file the list is written in. A use
// that is wrong is reported and left out; the rest is still expanded.
func (b *builder) uses(list *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills) ([]Node, error) {
	if list == nil {
		return nil, nil
	}
	if list.Kind != yaml.SequenceNode {
		return nil, f.prob(list, "uses-shape", "expected a list of Components and Features").label("not a list").
			help("what %s shows is a list: each use starts on its own line with `- `.", f.Kind.a()).example(useExample)
	}
	var out []Node
	for _, item := range list.Content {
		if item.Kind != yaml.MappingNode || len(item.Content) == 0 {
			b.p.report(f.prob(item, "text-in-layer", "text is not allowed directly in %s", f.Kind.a()).label("plain text").
				help("%s is made only of Components and Features. Put the text into a Component, and use that here.", f.Kind.a()).
				example("# components/text.comp.yaml\n$inputs:\n  value: string\n$root:\n  p: ${value}\n\n# here\n- text:\n    value: %s", cut(item.Value)))
			continue
		}
		nodes, handled, err := b.control(item, f, sc, ex, slots, func(body *yaml.Node, sc *Scope, ex *ectx) ([]Node, error) {
			return b.uses(body, f, sc, ex, slots)
		})
		if err == nil && !handled {
			if len(item.Content) != 2 {
				err = f.prob(item.Content[2], "use-shape", "a use is one name with its Inputs beneath it").label("a second name in the same item").
					help("each use is its own list item. Start `%s` on a new line with `- `; if it is meant as an Input, indent it under `%s`.", item.Content[2].Value, item.Content[0].Value).
					example("- %s:\n    %s: %s", item.Content[0].Value, item.Content[2].Value, cut(item.Content[3].Value))
			} else {
				nodes, err = b.use(item.Content[0], item.Content[1], f, sc, ex, slots)
			}
		}
		if err != nil {
			b.p.catch(err)
			continue
		}
		out = append(out, nodes...)
	}
	return out, nil
}

type passedInput struct {
	name string
	val  any
	key  *yaml.Node
	src  *yaml.Node
}

// keywordItem explains a reserved keyword written where the name of a
// Component, Feature or Element is expected.
func keywordItem(f *File, nameN *yaml.Node) *Problem {
	name := nameN.Value
	pr := f.prob(nameN, "keyword-as-item", "`%s` cannot start an item of its own here", name).label("a keyword, not a name")
	starters := []string{"$if", "$each"}
	switch f.Kind {
	case KindComp:
		starters = []string{"$slot", "$if", "$each", "$comment"}
	case KindFeature:
		starters = []string{"$slot", "$if", "$each"}
	}
	switch name {
	case "$else", "$content":
		return pr.help("`%s` belongs to the `$if` or `$each` above it. Write it beside that keyword, at the same indentation, not as a new item with a `- `.", name).
			example("- $if: ${product.badge}\n  $content:\n    - badge:\n  $else:\n    - plain:")
	case "$key":
		return pr.help("`$key` belongs to the `$each` above it. Write it beside `$each`, at the same indentation, not as a new item with a `- `.").
			example("- $each: product in ${products}\n  $key: product.id\n  $content:\n    - card:")
	case "$comment":
		return pr.help("`$comment` writes an HTML comment into the page, and like an Element it is written only in a Component. To leave a note for yourself in %s, use a YAML comment.", f.Kind.a()).
			example("# a note that stays in the source")
	}
	return pr.help("an item here starts with a name, or with one of %s.", nameList(name, starters)).suggest(name, starters, "- %s:")
}

// unknownUse explains a name in a use list that stands for nothing.
func (b *builder) unknownUse(f *File, nameN *yaml.Node) error {
	name := nameN.Value
	if strings.HasPrefix(name, "$") {
		return keywordItem(f, nameN)
	}
	if pkgName, member, isMember := strings.Cut(name, "."); isMember {
		if f.Broken[pkgName] {
			return errReported
		}
		if pkg := f.Packages[pkgName]; pkg != nil {
			var offered []string
			for m, t := range pkg.Members {
				if t.Kind == KindComp || t.Kind == KindFeature {
					offered = append(offered, m)
				}
			}
			pr := prob("unknown-member", "the Package `%s` does not offer a Component or Feature named `%s`", pkgName, member).
				in(f, f.within(nameN, name, len(pkgName)+1, len(member))).label("not exported")
			if len(offered) == 0 {
				return pr.help("`%s` exports no Components or Features. A Package offers only what its exports.yaml lists.", pkgName).
					example("# %s/exports.yaml\n$export:\n  %s: components/%s.comp.yaml", filepath.Base(pkg.Dir), member, member)
			}
			return pr.help("`%s` offers %s. Only what its exports.yaml lists can be used.", pkgName, nameList(member, offered)).
				suggest(member, offered, "- "+pkgName+".%s:")
		}
	}
	if f.Broken[name] {
		return errReported
	}
	if b.p.lib.specs[name] != nil {
		return f.prob(nameN, "element-in-layer", "`%s` is an Element, and Elements are only written in Components", name).label("an Element").
			help("%s is made of Components and Features. Put the `<%s>` into a Component, and use that Component here.", f.Kind.a(), name).
			example("# components/box.comp.yaml\n$root:\n  %s:\n    - $slot: content\n\n# here\n$import:\n  box: components/box.comp.yaml", name)
	}
	names := keys(f.Imports)
	pr := f.prob(nameN, "unknown-use", "`%s` is not imported here", name).label("unknown Component or Feature")
	if len(names) == 0 {
		return pr.help("a name can be used once `$import` at the top of the file says which file it stands for.").
			example("$import:\n  %s: components/%s.comp.yaml", name, name)
	}
	pr.help("this file imports %s.", nameList(name, names)).suggest(name, names, "")
	if !pr.HasReplace {
		pr.example("$import:\n  %s: components/%s.comp.yaml", name, name)
	}
	return pr
}

// useExampleFor writes a use of target with every required Input filled in.
func useExampleFor(name string, target *File) string {
	var sb strings.Builder
	sb.WriteString("- " + name + ":")
	for _, d := range target.Inputs {
		if !d.HasDefault && !d.Optional {
			v := literal(d.Type)
			if d.Type == "enum" && len(d.Enum) > 0 {
				v = d.Enum[0]
			}
			sb.WriteString("\n    " + d.Name + ": " + v)
		}
	}
	return sb.String()
}

func (b *builder) use(nameN, val *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills) ([]Node, error) {
	p := b.p
	name := nameN.Value
	target := f.Imports[name]
	if target == nil {
		return nil, b.unknownUse(f, nameN)
	}
	p.recordUsedBy(target, f, nameN.Line)
	var passed []passedInput
	fill := fills{}
	explicitID := ""
	failed := false
	skip := func(err error) {
		p.catch(err)
		failed = true
	}
	switch {
	case val.Kind == yaml.MappingNode:
		for i := 0; i+1 < len(val.Content); i += 2 {
			k, v := val.Content[i], val.Content[i+1]
			switch {
			case k.Value == "$slots":
				for j := 0; j+1 < len(v.Content); j += 2 {
					sn := v.Content[j]
					if !target.Slots[sn.Value] {
						slotNames := keys(target.Slots)
						pr := f.prob(sn, "unknown-slot", "`%s` has no Slot named `%s`", name, sn.Value).label("unknown Slot")
						if len(slotNames) == 0 {
							skip(pr.help("`%s` leaves no Slots open. A Slot is declared inside it, where the content should go.", name).
								example("# %s\n- $slot: %s", target.Rel, sn.Value))
						} else {
							skip(pr.help("`%s` has %s.", name, slotList(slotNames, sn.Value)).suggest(sn.Value, slotNames, "$slots:\n  %s:\n    - card:"))
						}
						continue
					}
					nodes, err := b.uses(v.Content[j+1], f, sc, ex, slots)
					if err != nil {
						skip(err)
						continue
					}
					// Fills written in an Index or Page are marked so the importer
					// can tell them from what a definition produced itself.
					if !b.release && (f.Kind == KindIndex || f.Kind == KindPage) {
						nodes = append(append([]Node{Comment("yd-slot:" + sn.Value)}, nodes...), Comment("/yd-slot"))
					}
					fill[sn.Value] = nodes
				}
			case k.Value == "$id":
				x, err := p.eval(f, sc, v)
				if err != nil {
					skip(err)
					continue
				}
				explicitID = text(x)
			case strings.HasPrefix(k.Value, "$"):
				onUse := []string{"$slots", "$id"}
				skip(f.prob(k, "use-keyword", "`%s` is not allowed on a use", k.Value).label("not a keyword of a use").
					help("under a use go its Inputs, plus `$slots` to fill its Slots and `$id` to name it.").suggest(k.Value, onUse, "%s:"))
			default:
				x, err := p.eval(f, sc, v)
				if err != nil {
					skip(err)
					continue
				}
				passed = append(passed, passedInput{k.Value, x, k, v})
			}
		}
	case val.Kind == yaml.ScalarNode && val.ShortTag() == "!!null":
	default:
		return nil, f.prob(val, "use-inputs-shape", "the Inputs of `%s` must be a map", name).label("not a map").
			help("Inputs are written beneath the name, one per line, indented.").example("%s", useExampleFor(name, target))
	}

	// Bind the Inputs.
	vars := map[string]any{}
	decl := map[string]InputDecl{}
	var declared []string
	for _, d := range target.Inputs {
		decl[d.Name] = d
		declared = append(declared, d.Name)
	}
	var meta []passedInput
	for _, in := range passed {
		d, ok := decl[in.name]
		if !ok {
			pr := f.prob(in.key, "unknown-input", "`%s` has no Input named `%s`", name, in.name).label("unknown Input")
			if len(declared) == 0 {
				skip(pr.help("`%s` takes no Inputs. An Input is declared under `$inputs` in %s.", name, target.Rel).
					example("# %s\n$inputs:\n  %s: string", target.Rel, in.name))
			} else {
				skip(pr.help("`%s` takes %s.", name, nameList(in.name, declared)).suggest(in.name, declared, "%s: value"))
			}
			continue
		}
		if in.val == Missing {
			continue
		}
		if !fits(d, in.val) {
			literalHere := in.src.Kind == yaml.ScalarNode && !strings.Contains(in.src.Value, "${")
			if d.Type == "enum" {
				pr := f.prob(in.src, "input-enum", "`%s` of `%s` cannot be `%s`", in.name, name, cut(text(in.val))).label("not one of the allowed values").
					help("it takes %s.", nameList(text(in.val), d.Enum))
				if best := closest(text(in.val), d.Enum); best != "" && literalHere {
					pr.Help += " Did you mean `" + best + "`?"
					pr.replace(best)
				} else {
					pr.example("%s: %s", in.name, d.Enum[0])
				}
				skip(pr)
				continue
			}
			pr := f.prob(in.src, "input-type-mismatch", "`%s` of `%s` must be %s, and this is %s", in.name, name, typeWord(d.Type), kindWord(in.val)).
				label("%s, not %s", kindWord(in.val), typeWord(d.Type))
			switch {
			case d.Type == "string" && literalHere:
				pr.help("YAML reads a bare number or true/false as that, not as text. Put it in quotes.").replace(strconv.Quote(in.src.Value))
			case literalHere:
				pr.help("`%s` is declared as `%s` in %s.", in.name, d.Type, target.Rel).example("%s: %s", in.name, literal(d.Type))
			default:
				pr.help("`%s` is declared as `%s` in %s, and the value passed here is %s: %s.", in.name, d.Type, target.Rel, kindWord(in.val), Sample(in.name, in.val)).
					example("%s: %s", in.name, literal(d.Type))
			}
			skip(pr)
			continue
		}
		vars[in.name] = in.val
		meta = append(meta, in)
		p.recordUse(target, in.name, in.val, f, in.src)
	}
	for _, d := range target.Inputs {
		if _, ok := vars[d.Name]; ok {
			continue
		}
		switch {
		case d.HasDefault && d.Default != nil:
			vars[d.Name] = d.Default
		case d.HasDefault || d.Optional:
			vars[d.Name] = Missing
		case failed:
			// its own Problem is already reported
		default:
			skip(f.prob(nameN, "input-missing", "`%s` needs the Input `%s`", name, d.Name).label("`%s` is not given", d.Name).
				help("`%s` is %s and has no default, so every use must give it. To make it optional, say so in %s.", d.Name, typeWord(d.Type), target.Rel).
				example("%s", useExampleFor(name, target)))
		}
	}
	if failed {
		return nil, errReported
	}
	passed = meta
	for k, v := range target.Data {
		vars[k] = v
	}
	short := name[strings.LastIndex(name, ".")+1:] // a Package namespace is not part of an id
	tsc := &Scope{vars: vars, state: p.State, p: p}
	if target.External {
		tsc.state = nil // a Package sees only its Inputs
	}
	if explicitID != "" {
		meta = append(append([]passedInput{}, passed...), passedInput{name: "$id", val: explicitID})
	}

	if target.Kind == KindFeature {
		if explicitID != "" {
			return nil, f.prob(get(val, "$id"), "id-on-feature", "`$id` can only be set on a Component, and `%s` is a Feature", name).label("a Feature has no Element of its own").
				help("a Feature leaves nothing of its own in the page, so there is nothing to carry an id. Set `$id` on a Component inside %s.", target.Rel).
				example("- card:\n    $id: %s", explicitID)
		}
		seg := short
		if ex.loopKey != "" {
			seg += "-" + ex.loopKey
		} else if ex.counters["feature "+short]++; ex.counters["feature "+short] > 1 {
			seg += "-" + strconv.Itoa(ex.counters["feature "+short])
		}
		if target.Top["$script"] != nil {
			ex.doc.markUsed(target) // a Feature may own a script, like a Component
		}
		ex2 := &ectx{doc: ex.doc, path: append(append([]string{}, ex.path...), seg), counters: map[string]int{}}
		nodes, err := b.uses(target.Top["$content"], target, tsc, ex2, fill)
		if err != nil || b.release {
			return nodes, err
		}
		out := append([]Node{Comment("yd:" + name + " " + inputsJSON(passed))}, nodes...)
		return append(out, Comment("/yd")), nil
	}

	root := target.Top["$root"]
	el, err := b.element(root.Content[0], root.Content[1], target, tsc, fill)
	if err != nil {
		return nil, err
	}
	id := explicitID
	if authored, ok := el.attr("id"); ok && id == "" {
		id = authored // an id written on the root Element is kept
	}
	if id == "" {
		parts := append(append([]string{}, ex.path...), short)
		if ex.loopKey != "" {
			// Several uses can share one loop item: two in its body, or the
			// items of an inner loop that has no $key. They are numbered
			// from the second.
			parts = append(parts, ex.loopKey)
			counter := short + " " + ex.loopKey
			if ex.counters[counter]++; ex.counters[counter] > 1 {
				parts = append(parts, strconv.Itoa(ex.counters[counter]))
			}
		} else {
			ex.counters[short]++
			parts = append(parts, strconv.Itoa(ex.counters[short]))
		}
		id = strings.Join(parts, "-")
	}
	if ex.doc.ids[id] {
		return nil, f.prob(nameN, "duplicate-id", "the id `%s` would be used twice in one page", id).label("second use of this id").
			help("every Element in a page needs its own id. Give this use an `$id` of its own; in a loop, set a `$key` that differs per item.").
			example("- %s:\n    $id: %s-2", name, id)
	}
	ex.doc.ids[id] = true
	ex.doc.markUsed(target)
	if !b.usedSeen[target] {
		b.usedSeen[target] = true
		b.usedAll = append(b.usedAll, target)
	}
	attrs := []Attr{{Name: "id", Value: id}}
	for _, a := range el.Attrs {
		if a.Name != "id" {
			attrs = append(attrs, a)
		}
	}
	attrs = append(attrs, Attr{Name: "data-yd", Value: target.Name})
	if !b.release {
		attrs = append(attrs, Attr{Name: "data-yd-in", Value: inputsJSON(meta)})
	}
	el.Attrs = attrs
	return []Node{el}, nil
}

// slotList names the Slots of a Component or Feature.
func slotList(names []string, got string) string {
	if len(names) == 1 {
		return "the Slot " + nameList(got, names)
	}
	return "the Slots " + nameList(got, names)
}

// inputsJSON writes the passed Inputs in the order they were written. Go's JSON
// encoder escapes < and >, so the result is safe inside an HTML comment.
func inputsJSON(passed []passedInput) string {
	var sb strings.Builder
	sb.WriteByte('{')
	for i, in := range passed {
		if i > 0 {
			sb.WriteByte(',')
		}
		k, _ := json.Marshal(in.name)
		v, _ := json.Marshal(in.val)
		sb.Write(k)
		sb.WriteByte(':')
		sb.Write(v)
	}
	sb.WriteByte('}')
	return sb.String()
}

// camel turns an HTML spelling into the yamldom one: aria-label to ariaLabel.
func camel(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == ':' })
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

// contentWords describes what an Element may contain.
func contentWords(s *Spec) string {
	if len(s.Content) == 0 || (len(s.Content) == 1 && s.Content[0] == "none") {
		return "nothing"
	}
	var parts []string
	for _, c := range s.Content {
		switch c {
		case "flow":
			parts = append(parts, "any block or inline Element")
		case "phrasing":
			parts = append(parts, "inline Elements such as `span`, `a` and `strong`")
		case "text":
			parts = append(parts, "text")
		case "transparent":
			parts = append(parts, "whatever its parent may contain")
		default:
			parts = append(parts, "`"+c+"`")
		}
	}
	return strings.Join(parts, ", ")
}

// firstChild is an Element name that fits inside s, for an example.
func firstChild(s *Spec) string {
	for _, c := range s.Content {
		switch c {
		case "flow":
			return "div"
		case "phrasing":
			return "span"
		case "text", "transparent", "none":
		default:
			if c == strings.ToLower(c) && !strings.Contains(c, " ") {
				return c
			}
		}
	}
	return ""
}

// element expands one Element of a Component (or of $head), checking it against
// its Spec: the Element must exist, its attributes must be declared and of the
// right type, and its content must fit the content model. An attribute or child
// that is wrong is reported and left out, so every mistake is found in one run.
func (b *builder) element(keyN, val *yaml.Node, f *File, sc *Scope, fill fills) (*Element, error) {
	p := b.p
	if strings.HasPrefix(keyN.Value, "$") && keyN.Line > 0 {
		return nil, keywordItem(f, keyN)
	}
	spec, err := p.findSpec(f, sc.pkg, keyN.Value)
	if err != nil {
		return nil, f.locate(keyN, err)
	}
	if pkg := spec.childPackage(sc.pkg); pkg != sc.pkg {
		inner := *sc
		inner.pkg = pkg
		sc = &inner
	}
	el := &Element{Tag: spec.Tag, spec: spec, src: keyN}
	failed := false
	skip := func(err error) {
		p.catch(err)
		failed = true
	}
	setText := func(n *yaml.Node) {
		v, err := p.eval(f, sc, n)
		if err != nil {
			skip(err)
			return
		}
		if v != Missing {
			el.Children = []Node{Text(text(v))}
		}
	}
	children := func(n *yaml.Node) {
		kids, err := b.content(n, f, sc, fill)
		if err != nil {
			skip(err)
		}
		el.Children = kids
	}
	seen := map[string]bool{}
	switch val.Kind {
	case yaml.ScalarNode:
		setText(val)
	case yaml.SequenceNode:
		children(val)
	case yaml.MappingNode:
		for i := 0; i+1 < len(val.Content); i += 2 {
			k, v := val.Content[i], val.Content[i+1]
			switch {
			case k.Value == "$content" && v.Kind != yaml.ScalarNode:
				children(v)
			case k.Value == "$content":
				setText(v)
			case strings.HasPrefix(k.Value, "$"):
				skip(f.prob(k, "element-keyword", "`%s` is not allowed on an Element", k.Value).label("not a keyword of an Element").
					help("beneath an Element go its attributes, and `$content` for what is inside it.").
					suggest(k.Value, []string{"$content"}, "%s:\n  - span: text"))
			default:
				decl, ok := spec.lib.attrSpec(spec, k.Value)
				if !ok {
					skip(b.unknownAttribute(f, k, spec))
					continue
				}
				x, err := p.eval(f, sc, v)
				if err != nil {
					skip(err)
					continue
				}
				if x == Missing {
					continue // left out
				}
				txt, bare, verr := attrValue(spec.Tag, k.Value, decl, x)
				if verr != nil {
					pr := AsProblems(f.locate(v, verr))[0]
					if pr.HasReplace && (v.Kind != yaml.ScalarNode || strings.Contains(v.Value, "${")) {
						// The value comes from data, so there is no text here to correct.
						pr.HasReplace, pr.Replace = false, ""
						pr.Help += fmt.Sprintf(" The value passed here is %s.", Sample(k.Value, x))
						pr.example("%s: %s", k.Value, literal(decl.Type))
					}
					skip(pr)
					continue
				}
				if bare && x == false {
					continue // left out
				}
				seen[k.Value] = true
				name := decl.Name
				if name == "" {
					name = p.htmlName(k.Value)
				}
				el.Attrs = append(el.Attrs, Attr{Name: name, Value: txt, Bare: bare})
			}
		}
	}
	for _, name := range keys(spec.Attrs) {
		if spec.Attrs[name].Required && !seen[name] {
			skip(f.prob(keyN, "attribute-required", "`<%s>` requires the attribute `%s`", spec.Tag, name).label("`%s` is not given", name).
				help("the Spec of `<%s>` marks `%s` as required, so every use of the Element must give it.", spec.Tag, name).
				example("- %s:\n    %s: %s", keyN.Value, name, literal(spec.Attrs[name].Type)))
		}
	}
	for _, c := range el.Children {
		switch t := c.(type) {
		case Text:
			if strings.TrimSpace(string(t)) != "" && !spec.allowsText() {
				pr := f.prob(keyN, "text-not-allowed", "`<%s>` cannot contain text directly", spec.Tag).label("has text inside")
				if kid := firstChild(spec); kid != "" {
					skip(pr.help("`<%s>` may contain %s. Wrap the text in one of those.", spec.Tag, contentWords(spec)).
						example("- %s:\n    - %s: %s", keyN.Value, kid, cut(string(t))))
				} else {
					skip(pr.help("`<%s>` is empty by definition: it may contain %s. Say what you mean with its attributes.", spec.Tag, contentWords(spec)).
						example("- %s:", keyN.Value))
				}
			}
		case *Element:
			if t.spec != nil && !spec.allows(t.spec) {
				at := keyN
				if t.src != nil && t.src.Line > 0 {
					at = t.src
				}
				pr := f.prob(at, "element-not-allowed", "`<%s>` is not allowed inside `<%s>`", t.Tag, spec.Tag).label("does not belong in `<%s>`", spec.Tag).
					help("`<%s>` may contain %s.", spec.Tag, contentWords(spec))
				if kid := firstChild(spec); kid != "" && kid != t.Tag {
					skip(pr.example("- %s:\n    - %s:\n        - %s:", spec.Tag, kid, t.Tag))
				} else {
					skip(pr.example("- %s:\n- %s:", spec.Tag, t.Tag))
				}
			}
		}
	}
	if failed {
		return nil, errReported
	}
	return el, nil
}

func (b *builder) unknownAttribute(f *File, k *yaml.Node, spec *Spec) *Problem {
	pr := f.prob(k, "unknown-attribute", "`<%s>` has no attribute `%s`", spec.Tag, k.Value).label("unknown attribute")
	names := append(keys(spec.Attrs), keys(spec.lib.globals)...)
	if c := camel(k.Value); c != k.Value {
		if _, ok := spec.lib.attrSpec(spec, c); ok {
			return pr.help("attributes are written in camelCase in yamldom and turned into the HTML spelling for you.").replace(c)
		}
	}
	if k.Value == "className" || k.Value == "htmlFor" {
		fixed := map[string]string{"className": "class", "htmlFor": "for"}[k.Value]
		return pr.help("yamldom uses the HTML names, not the JavaScript ones.").replace(fixed)
	}
	shown, _ := nearest(k.Value, names)
	pr.help("the closest attributes `<%s>` takes are %s.", spec.Tag, nameList("", shown)).suggest(k.Value, names, "")
	if !pr.HasReplace {
		pr.Help += " For a value of your own, use a `data…` attribute."
		pr.example("data%s: value", strings.ToUpper(k.Value[:1])+k.Value[1:])
	}
	return pr
}

const contentExample = "$root:\n  section:\n    - h2: ${title}\n    - p: Some text\n    - $slot: extra"

// content expands a content list inside a Component: text, Elements, $slot,
// $comment, $if and $each.
func (b *builder) content(list *yaml.Node, f *File, sc *Scope, fill fills) ([]Node, error) {
	p := b.p
	if list == nil {
		return nil, nil
	}
	if list.Kind != yaml.SequenceNode {
		return nil, f.prob(list, "content-shape", "expected a list of content").label("not a list").
			help("what is inside an Element is a list: text, Elements, `$slot`, `$if` and `$each`, each on its own line with `- `.").
			example(contentExample)
	}
	var out []Node
	var first error
	for _, item := range list.Content {
		var nodes []Node
		var err error
		switch item.Kind {
		case yaml.ScalarNode:
			var v any
			if v, err = p.eval(f, sc, item); err == nil && v != Missing {
				nodes = []Node{Text(text(v))}
			}
		case yaml.MappingNode:
			if c := get(item, "$comment"); c != nil {
				var v any
				if v, err = p.eval(f, sc, c); err == nil {
					nodes = []Node{Comment(commentEsc.Replace(text(v)))}
				}
				break
			}
			var handled bool
			nodes, handled, err = b.control(item, f, sc, &ectx{}, fill, func(body *yaml.Node, sc *Scope, _ *ectx) ([]Node, error) {
				return b.content(body, f, sc, fill)
			})
			if err == nil && !handled {
				if len(item.Content) != 2 {
					second := item
					if len(item.Content) > 2 {
						second = item.Content[2]
					}
					err = f.prob(second, "element-shape", "an Element is one name with its attributes beneath it").label("a second name in the same item").
						help("each Element is its own list item. Start `%s` on a new line with `- `; if it is meant as an attribute, indent it under the Element.", second.Value).
						example("- %s:\n- %s:", item.Content[0].Value, second.Value)
				} else {
					var el *Element
					if el, err = b.element(item.Content[0], item.Content[1], f, sc, fill); err == nil {
						nodes = []Node{el}
					}
				}
			}
		default:
			err = f.prob(item, "content-item", "a list cannot sit directly inside a list of content").label("a list in a list").
				help("an item of content is text, an Element or a keyword. Give the inner list an Element to be inside.").
				example("- ul:\n    - li: First\n    - li: Second")
		}
		if err != nil {
			p.catch(err)
			first = errReported
			continue
		}
		out = append(out, nodes...)
	}
	return out, first
}
