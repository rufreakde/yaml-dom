package compiler

import (
	"encoding/json"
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

// control handles the items that are not a use or an Element: $slot, $if, $each.
func (b *builder) control(item *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills, body bodyFn) ([]Node, bool, error) {
	if n := get(item, "$slot"); n != nil {
		if f.Kind != KindComp && f.Kind != KindFeature {
			return nil, true, errAt(f, n, "$slot is only allowed in a Component or Feature")
		}
		return slots[n.Value], true, nil
	}
	if n := get(item, "$if"); n != nil {
		holds, err := sc.test(n)
		if err != nil {
			return nil, true, errAt(f, n, "%v", err)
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
			return nil, true, errAt(f, n, `$each must read "item in ${list}"`)
		}
		lv, err := sc.lookup(m[2])
		if err != nil {
			return nil, true, errAt(f, n, "%v", err)
		}
		items, ok := lv.([]any)
		if !ok && lv != Missing {
			return nil, true, errAt(f, n, "$each: %q is not a list", m[2])
		}
		keyN := get(item, "$key")
		seenKeys := map[string]bool{}
		var out []Node
		for _, it := range items {
			sc2 := sc.child(m[1], it)
			ex2 := *ex
			if keyN != nil {
				kv, err := sc2.lookup(keyN.Value)
				if err != nil {
					return nil, true, errAt(f, keyN, "%v", err)
				}
				k := strings.Join(strings.Fields(text(kv)), "-")
				if k == "" {
					return nil, true, errAt(f, keyN, "$key %q is missing on an item", keyN.Value)
				}
				if seenKeys[k] {
					return nil, true, errAt(f, keyN, "two items share the $key value %q", k)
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

// uses expands a list of Component and Feature uses, as found in an Index, a
// Page, a Feature or a Slot fill. f is the file the list is written in.
func (b *builder) uses(list *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills) ([]Node, error) {
	if list == nil {
		return nil, nil
	}
	if list.Kind != yaml.SequenceNode {
		return nil, errAt(f, list, "expected a list of Components and Features")
	}
	var out []Node
	for _, item := range list.Content {
		if item.Kind != yaml.MappingNode || len(item.Content) == 0 {
			return nil, errAt(f, item, "text is not allowed in a %s; only Components and Features", f.Kind)
		}
		nodes, handled, err := b.control(item, f, sc, ex, slots, func(body *yaml.Node, sc *Scope, ex *ectx) ([]Node, error) {
			return b.uses(body, f, sc, ex, slots)
		})
		if err != nil {
			return nil, err
		}
		if !handled {
			if len(item.Content) != 2 {
				return nil, errAt(f, item, "a use is a single name with its inputs beneath it")
			}
			if nodes, err = b.use(item.Content[0], item.Content[1], f, sc, ex, slots); err != nil {
				return nil, err
			}
		}
		out = append(out, nodes...)
	}
	return out, nil
}

type passedInput struct {
	name string
	val  any
}

func (b *builder) use(nameN, val *yaml.Node, f *File, sc *Scope, ex *ectx, slots fills) ([]Node, error) {
	name := nameN.Value
	target := f.Imports[name]
	if target == nil {
		return nil, errAt(f, nameN, "%q is not an imported Component or Feature (Elements are only allowed in Components)", name)
	}
	var passed []passedInput
	fill := fills{}
	explicitID := ""
	switch {
	case val.Kind == yaml.MappingNode:
		for i := 0; i+1 < len(val.Content); i += 2 {
			k, v := val.Content[i], val.Content[i+1]
			switch {
			case k.Value == "$slots":
				for j := 0; j+1 < len(v.Content); j += 2 {
					sn := v.Content[j]
					if !target.Slots[sn.Value] {
						return nil, errAt(f, sn, "%s has no Slot %q", name, sn.Value)
					}
					nodes, err := b.uses(v.Content[j+1], f, sc, ex, slots)
					if err != nil {
						return nil, err
					}
					// Fills written in an Index or Page are marked so the importer
					// can tell them from what a definition produced itself.
					if !b.release && (f.Kind == KindIndex || f.Kind == KindPage) {
						nodes = append(append([]Node{Comment("yd-slot:" + sn.Value)}, nodes...), Comment("/yd-slot"))
					}
					fill[sn.Value] = nodes
				}
			case k.Value == "$id":
				x, err := sc.eval(v)
				if err != nil {
					return nil, errAt(f, v, "%v", err)
				}
				explicitID = text(x)
			case strings.HasPrefix(k.Value, "$"):
				return nil, errAt(f, k, "%q is not allowed on a use", k.Value)
			default:
				x, err := sc.eval(v)
				if err != nil {
					return nil, errAt(f, v, "%v", err)
				}
				if x != Missing {
					passed = append(passed, passedInput{k.Value, x})
				}
			}
		}
	case val.Kind == yaml.ScalarNode && val.ShortTag() == "!!null":
	default:
		return nil, errAt(f, val, "the inputs of %q must be a map", name)
	}

	// Bind the Inputs.
	vars := map[string]any{}
	decl := map[string]InputDecl{}
	for _, d := range target.Inputs {
		decl[d.Name] = d
	}
	for _, in := range passed {
		d, ok := decl[in.name]
		if !ok {
			return nil, errAt(f, nameN, "%s has no input %q", name, in.name)
		}
		if err := checkType(d, in.val); err != nil {
			return nil, errAt(f, nameN, "%s: %v", name, err)
		}
		vars[in.name] = in.val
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
		default:
			return nil, errAt(f, nameN, "%s: required input %q is missing", name, d.Name)
		}
	}
	for k, v := range target.Data {
		vars[k] = v
	}
	short := name[strings.LastIndex(name, ".")+1:] // a Package namespace is not part of an id
	tsc := &Scope{vars: vars, state: b.p.State}
	if target.External {
		tsc.state = nil // a Package sees only its Inputs
	}
	meta := passed
	if explicitID != "" {
		meta = append(append([]passedInput{}, passed...), passedInput{"$id", explicitID})
	}

	if target.Kind == KindFeature {
		if explicitID != "" {
			return nil, errAt(f, nameN, "$id can only be set on a Component; %s is a Feature", name)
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
		return nil, errAt(f, nameN, "duplicate id %q; set $id or a $key to tell the uses apart", id)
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

// element expands one Element of a Component (or of $head), checking it against
// its Spec: the Element must exist, its attributes must be declared and of the
// right type, and its content must fit the content model.
func (b *builder) element(keyN, val *yaml.Node, f *File, sc *Scope, fill fills) (*Element, error) {
	spec, err := b.p.findSpec(f, sc.pkg, keyN.Value)
	if err != nil {
		return nil, errAt(f, keyN, "%v", err)
	}
	if pkg := spec.childPackage(sc.pkg); pkg != sc.pkg {
		inner := *sc
		inner.pkg = pkg
		sc = &inner
	}
	el := &Element{Tag: spec.Tag, spec: spec}
	setText := func(n *yaml.Node) error {
		v, err := sc.eval(n)
		if err != nil {
			return errAt(f, n, "%v", err)
		}
		if v != Missing {
			el.Children = []Node{Text(text(v))}
		}
		return nil
	}
	seen := map[string]bool{}
	switch val.Kind {
	case yaml.ScalarNode:
		err = setText(val)
	case yaml.SequenceNode:
		el.Children, err = b.content(val, f, sc, fill)
	case yaml.MappingNode:
		for i := 0; i+1 < len(val.Content) && err == nil; i += 2 {
			k, v := val.Content[i], val.Content[i+1]
			switch {
			case k.Value == "$content" && v.Kind == yaml.SequenceNode:
				el.Children, err = b.content(v, f, sc, fill)
			case k.Value == "$content":
				err = setText(v)
			case strings.HasPrefix(k.Value, "$"):
				err = errAt(f, k, "%q is not allowed on an Element", k.Value)
			default:
				decl, ok := spec.lib.attrSpec(spec, k.Value)
				if !ok {
					err = errAt(f, k, "<%s> has no attribute %q", spec.Tag, k.Value)
					break
				}
				var x any
				if x, err = sc.eval(v); err != nil {
					err = errAt(f, v, "%v", err)
					break
				}
				if x == Missing {
					break // left out
				}
				txt, bare, verr := attrValue(decl, x)
				if verr != nil {
					err = errAt(f, v, "%s on <%s> %v", k.Value, spec.Tag, verr)
					break
				}
				if bare && x == false {
					break // left out
				}
				seen[k.Value] = true
				name := decl.Name
				if name == "" {
					name = b.p.htmlName(k.Value)
				}
				el.Attrs = append(el.Attrs, Attr{Name: name, Value: txt, Bare: bare})
			}
		}
	}
	if err != nil {
		return nil, err
	}
	for name, a := range spec.Attrs {
		if a.Required && !seen[name] {
			return nil, errAt(f, keyN, "<%s> requires the attribute %q", spec.Tag, name)
		}
	}
	for _, c := range el.Children {
		switch t := c.(type) {
		case Text:
			if strings.TrimSpace(string(t)) != "" && !spec.allowsText() {
				return nil, errAt(f, keyN, "<%s> cannot contain text", spec.Tag)
			}
		case *Element:
			if t.spec != nil && !spec.allows(t.spec) {
				return nil, errAt(f, keyN, "<%s> is not allowed inside <%s>", t.Tag, spec.Tag)
			}
		}
	}
	return el, nil
}

// content expands a content list inside a Component: text, Elements, $slot,
// $comment, $if and $each.
func (b *builder) content(list *yaml.Node, f *File, sc *Scope, fill fills) ([]Node, error) {
	if list == nil {
		return nil, nil
	}
	if list.Kind != yaml.SequenceNode {
		return nil, errAt(f, list, "expected a content list")
	}
	var out []Node
	for _, item := range list.Content {
		switch item.Kind {
		case yaml.ScalarNode:
			v, err := sc.eval(item)
			if err != nil {
				return nil, errAt(f, item, "%v", err)
			}
			if v != Missing {
				out = append(out, Text(text(v)))
			}
		case yaml.MappingNode:
			if c := get(item, "$comment"); c != nil {
				v, err := sc.eval(c)
				if err != nil {
					return nil, errAt(f, c, "%v", err)
				}
				out = append(out, Comment(commentEsc.Replace(text(v))))
				continue
			}
			nodes, handled, err := b.control(item, f, sc, &ectx{}, fill, func(body *yaml.Node, sc *Scope, _ *ectx) ([]Node, error) {
				return b.content(body, f, sc, fill)
			})
			if err != nil {
				return nil, err
			}
			if !handled {
				if len(item.Content) != 2 {
					return nil, errAt(f, item, "an Element is a single name with its attributes beneath it")
				}
				el, err := b.element(item.Content[0], item.Content[1], f, sc, fill)
				if err != nil {
					return nil, err
				}
				nodes = []Node{el}
			}
			out = append(out, nodes...)
		default:
			return nil, errAt(f, item, "unexpected item in a content list")
		}
	}
	return out, nil
}
