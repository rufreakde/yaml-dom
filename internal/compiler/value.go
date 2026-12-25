package compiler

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type missingT struct{}

// brokenImport stands in for an import that failed to load. Reading it fails
// without a word: the Problem is already reported at the import.
type brokenImport struct{}

// Missing is the value of an optional Input that was not passed, or of a field
// absent from a data item.
var Missing = missingT{}

// Scope resolves ${…} names: loop variables, Inputs and Data imports, plus State.
type Scope struct {
	vars   map[string]any
	state  map[string]any
	parent *Scope
	// pkg is the Standard library package Element names resolve in: "" for
	// HTML, "svg" inside <svg>, "mathml" inside <math>.
	pkg string
	// p receives what a lookup notices without failing: a name that is always
	// empty, a credential on its way into the page.
	p *Project
	// quiet is set while testing for presence: asking whether a value exists
	// is not a mistake when it does not.
	quiet bool
}

func (s *Scope) child(name string, v any) *Scope {
	return &Scope{vars: map[string]any{name: v}, state: s.state, parent: s, pkg: s.pkg, p: s.p}
}

// names is everything a ${…} can start with at this point.
func (s *Scope) names() map[string]any {
	out := map[string]any{}
	for sc := s; sc != nil; sc = sc.parent {
		for k, v := range sc.vars {
			if _, shadowed := out[k]; !shadowed {
				out[k] = v
			}
		}
	}
	if len(s.state) > 0 {
		out["state"] = s.state
	}
	return out
}

func (s *Scope) note(e *valErr) {
	if s.p != nil && !s.quiet {
		s.p.pending = append(s.p.pending, e)
	}
}

func (s *Scope) lookup(expr string) (any, error) {
	trim := strings.TrimSpace(expr)
	parts := strings.Split(trim, ".")
	offs := make([]int, len(parts))
	for i, o := 0, 0; i < len(parts); i++ {
		offs[i] = o
		o += len(parts[i]) + 1
	}
	mark := func(pr *Problem, i int) *valErr {
		return &valErr{Problem: pr, expr: trim, off: offs[i], n: len(parts[i])}
	}
	var cur any
	first := 0
	if parts[0] == "state" {
		if s.state == nil {
			name := parts[len(parts)-1]
			return nil, mark(prob("state-in-package", "a Package cannot read State").
				label("not available in a Package").
				help("a Package sees only its Inputs. Declare an Input here, and let the Project pass the value in.").
				example("$inputs:\n  %s: string", name), 0)
		}
		if len(parts) < 2 {
			return s.state, nil
		}
		v, ok := s.state[parts[1]]
		if !ok {
			pr := prob("unknown-state", "State has no entry named `%s`", parts[1]).label("unknown State entry")
			if len(s.state) == 0 {
				return nil, mark(pr.help("index.yaml declares no State. Add the entry under `$state` in index.yaml.").
					example("$state:\n  %s: value", parts[1]), 1)
			}
			return nil, mark(pr.help("`$state` in index.yaml has these entries.").rows(sampleRows(parts[1], s.state)).
				suggest(parts[1], keys(s.state), "${state.%s}"), 1)
		}
		cur, first = v, 1
	} else {
		found := false
		for sc := s; sc != nil && !found; sc = sc.parent {
			cur, found = sc.vars[parts[0]]
		}
		if _, broken := cur.(brokenImport); broken {
			return nil, errReported
		}
		if !found {
			names := s.names()
			pr := prob("unknown-name", "there is no value named `%s` here", parts[0]).label("unknown name")
			if len(names) == 0 {
				return nil, mark(pr.help("nothing can be read at this point: the file imports no data and has no Inputs or loop. Import a Data file under `$import` first.").
					example("$import:\n  %s: data/%s.data.yaml", parts[0], parts[0]), 0)
			}
			return nil, mark(pr.help("these values can be read here.").rows(sampleRows(parts[0], names)).
				suggest(parts[0], keys(names), "${%s}"), 0)
		}
	}
	for i := first + 1; i < len(parts); i++ {
		part := parts[i]
		// .length counts a list. It is the only thing that can be computed
		// from a value.
		if part == "length" {
			if list, ok := cur.([]any); ok {
				cur = len(list)
				continue
			}
			if cur == Missing {
				cur = 0
				continue
			}
		}
		m, ok := cur.(map[string]any)
		if !ok {
			return Missing, nil
		}
		if cur, ok = m[part]; !ok {
			s.alwaysEmpty(m, part, strings.Join(parts[:i], "."), mark, i)
			return Missing, nil
		}
		s.note(&valErr{expr: trim, off: offs[i], n: len(part), found: true})
	}
	if cur == nil {
		return Missing, nil
	}
	switch cur.(type) {
	case []any, map[string]any:
	default:
		for i, part := range parts {
			if IsCredential(part) {
				s.note(&valErr{Problem: prob("credential-published", "`%s` looks like a credential and will be published", trim).warning().
					label("ends up in the page").
					help("everything in a built page is public, and the Inputs passed to a Component are recorded in the HTML as well. Remove it. If it is not a secret, give it a name that does not sound like one.").
					example("# in the data\nreference: A1B2\n\n# in the page\n${%s}", strings.Join(append(append([]string{}, parts[:i]...), "reference"), ".")),
					expr: trim, n: len(trim)})
				break
			}
		}
	}
	return cur, nil
}

// alwaysEmpty notes a field that no item has. A field some items lack is a
// missing value by design; one that none has is almost always a typo.
func (s *Scope) alwaysEmpty(m map[string]any, part, owner string, mark func(*Problem, int) *valErr, i int) {
	if s.p == nil || s.quiet {
		return
	}
	peers := s.p.peersOf(m)
	fields := map[string]any{}
	for _, peer := range peers {
		pm, _ := peer.(map[string]any)
		if _, has := pm[part]; has {
			return
		}
		for k, v := range pm {
			if _, seen := fields[k]; !seen {
				fields[k] = v
			}
		}
	}
	pr := prob("unknown-field", "`%s` has no value named `%s`, so this is always empty", owner, part).warning().label("never set")
	switch {
	case len(fields) == 0:
		pr.help("`%s` holds no values at all. Add the value to the data it comes from.", owner).example("%s: value", part)
	case len(peers) > 1:
		pr.help("the %d items `%s` stands for have these values.", len(peers), owner).rows(sampleRows(part, fields)).
			suggest(part, keys(fields), "${"+owner+".%s}")
	default:
		pr.help("`%s` has these values.", owner).rows(sampleRows(part, fields)).suggest(part, keys(fields), "${"+owner+".%s}")
	}
	s.note(mark(pr, i))
}

var interpRe = regexp.MustCompile(`\$\{([^}]*)\}`)

// interp evaluates a string. A string that is exactly one ${…} keeps the type of
// the value; ${…} inside longer text becomes text.
func (s *Scope) interp(str string) (any, error) {
	// $${ is a literal ${.
	const esc = "\x00yd\x00"
	str = strings.ReplaceAll(str, "$${", esc)
	v, err := s.interpRaw(str)
	if out, ok := v.(string); ok {
		v = strings.ReplaceAll(out, esc, "${")
	}
	return v, err
}

func (s *Scope) interpRaw(str string) (any, error) {
	// A ${ that is never closed would be written into the page as it stands.
	if rest := interpRe.ReplaceAllString(str, ""); strings.Contains(rest, "${") {
		open := strings.LastIndex(str, "${")
		tail := str[open:]
		name := "name"
		if words := strings.Fields(tail[2:]); len(words) > 0 {
			name = words[0]
		}
		return nil, &valErr{Problem: prob("unclosed-interp", "this `${` is never closed").label("no `}` after it").
			help("a value is inserted with `${name}`. Close it; to write a literal `${`, double the dollar: `$${`.").
			example("${%s}", name), expr: tail, n: 2}
	}
	if loc := interpRe.FindStringSubmatchIndex(str); loc != nil && loc[0] == 0 && loc[1] == len(str) {
		return s.lookup(str[loc[2]:loc[3]])
	}
	var firstErr error
	out := interpRe.ReplaceAllStringFunc(str, func(m string) string {
		v, err := s.lookup(m[2 : len(m)-1])
		if err != nil && firstErr == nil {
			firstErr = err
		}
		return text(v)
	})
	return out, firstErr
}

// eval turns a YAML node into a value, interpolating every string in it.
func (s *Scope) eval(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.AliasNode:
		return s.eval(n.Alias)
	case yaml.ScalarNode:
		if n.ShortTag() == "!!str" {
			return s.interp(n.Value)
		}
		var v any
		if err := n.Decode(&v); err != nil {
			return nil, err
		}
		if v == nil {
			return Missing, nil
		}
		return v, nil
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := s.eval(c)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case yaml.MappingNode:
		out := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			v, err := s.eval(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			if v != Missing {
				out[n.Content[i].Value] = v
			}
		}
		return out, nil
	}
	return Missing, nil
}

var compareRe = regexp.MustCompile(`^(.+?)\s+(==|!=)\s+(.+)$`)

// Operators that look as if $if might know them. Outside ${…} each is a
// mistake: the text would otherwise count as present and the test always hold.
var notAnOperator = regexp.MustCompile(`<=|>=|==|!=|&&|\|\||<|>|\b(?:and|or|not)\b`)

// unknownOperator reports an operator $if does not have.
func unknownOperator(value string) error {
	outside := interpRe.ReplaceAllStringFunc(value, func(m string) string { return strings.Repeat(" ", len(m)) })
	loc := notAnOperator.FindStringIndex(outside)
	if loc == nil {
		return nil
	}
	op := value[loc[0]:loc[1]]
	pr := prob("if-operator", "`$if` does not know `%s`", op).label("not something `$if` can do")
	switch op {
	case "==", "!=":
		pr.help("a comparison needs a space on each side of `%s`.", op).
			example("$if: %s %s %s", strings.TrimSpace(value[:loc[0]]), op, strings.TrimSpace(value[loc[1]:]))
	case "and", "&&":
		pr.help("`$if` tests one thing: whether a value is present, or whether two are equal (`==`, `!=`). For two conditions, put one `$if` inside the other.").
			example("- $if: %s\n  $content:\n    - $if: %s\n      $content:\n        - badge:", strings.TrimSpace(value[:loc[0]]), strings.TrimSpace(value[loc[1]:]))
	default:
		pr.help("`$if` tests whether a value is present, or whether two are equal (`==`, `!=`). Anything else is worked out in the data: add a value there that says what you want to know, and test that.").
			example("# in the data\nonSale: true\n\n# in the page\n- $if: ${product.onSale}")
	}
	return &valErr{Problem: pr, expr: value, off: loc[0], n: len(op)}
}

// test is the $if test. A value on its own is tested for presence. Two values
// joined by == or != are compared as text; those are the only operators.
func (s *Scope) test(n *yaml.Node) (bool, error) {
	if n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" {
		if m := compareRe.FindStringSubmatch(n.Value); m != nil {
			left, err := s.operand(m[1])
			if err != nil {
				return false, err
			}
			right, err := s.operand(m[3])
			if err != nil {
				return false, err
			}
			return (text(left) == text(right)) == (m[2] == "=="), nil
		}
		if err := unknownOperator(n.Value); err != nil {
			return false, err
		}
	}
	q := *s
	q.quiet = true
	v, err := q.eval(n)
	return present(v), err
}

// operand is one side of a comparison: ${…}, or a literal with optional quotes.
func (s *Scope) operand(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && (raw[0] == '"' || raw[0] == '\'') && raw[len(raw)-1] == raw[0] {
		return raw[1 : len(raw)-1], nil
	}
	return s.interp(raw)
}

// text is the textual form of a value.
func text(v any) string {
	switch x := v.(type) {
	case nil, missingT:
		return ""
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return fmt.Sprint(v)
}

// present is the $if test: false, empty text, an empty list and a missing value
// count as absent.
func present(v any) bool {
	switch x := v.(type) {
	case nil, missingT:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	}
	return true
}

// fits reports whether a passed value has the declared type of an Input.
func fits(d InputDecl, v any) bool {
	switch d.Type {
	case "any": // its declaration is already reported as wrong
		return true
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		switch v.(type) {
		case int, float64:
			return true
		}
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "list":
		_, ok := v.([]any)
		return ok
	case "map":
		_, ok := v.(map[string]any)
		return ok
	case "enum":
		s, ok := v.(string)
		for _, e := range d.Enum {
			if ok && e == s {
				return true
			}
		}
	}
	return false
}

// kindWord names the type of a value the way an author would.
func kindWord(v any) string {
	switch v.(type) {
	case string:
		return "text"
	case int, float64:
		return "a number"
	case bool:
		return "true or false"
	case []any:
		return "a list"
	case map[string]any:
		return "a map"
	}
	return "nothing"
}

// typeWord does the same for a declared type.
func typeWord(t string) string {
	switch t {
	case "string":
		return "text"
	case "number":
		return "a number"
	case "boolean":
		return "true or false"
	case "list":
		return "a list"
	case "map":
		return "a map"
	}
	return t
}

// literal is an example value of a declared type.
func literal(t string) string {
	switch t {
	case "number":
		return "12"
	case "boolean":
		return "true"
	case "list":
		return "[first, second]"
	case "map":
		return "{name: value}"
	}
	return "some text"
}

// eval evaluates a node written in file f, places any Problem it finds, and
// reports what the lookups noticed along the way.
func (p *Project) eval(f *File, sc *Scope, n *yaml.Node) (any, error) {
	v, err := sc.eval(n)
	p.flush(f, n)
	return v, f.locate(n, err)
}

func (p *Project) test(f *File, sc *Scope, n *yaml.Node) (bool, error) {
	ok, err := sc.test(n)
	p.flush(f, n)
	return ok, f.locate(n, err)
}

func (p *Project) lookup(f *File, sc *Scope, n *yaml.Node, expr string) (any, error) {
	v, err := sc.lookup(expr)
	p.flush(f, n)
	return v, f.locate(n, err)
}

func (p *Project) flush(f *File, n *yaml.Node) {
	for _, e := range p.pending {
		at := f.within(n, e.expr, e.off, e.n)
		key := fmt.Sprintf("%s\x00%d\x00%d", f.Path, at.line, at.col)
		switch {
		case e.found:
			p.fieldFound[key] = true
		case e.ID == "unknown-field":
			if p.maybeEmpty[key] == nil {
				p.maybeEmpty[key] = e.Problem.in(f, at)
			}
		default:
			p.report(e.Problem.in(f, at))
		}
	}
	p.pending = p.pending[:0]
}

// The items of a list know each other: a field one item lacks is only
// suspicious when none of them has it.
func (p *Project) knowPeers(items []any) {
	for _, it := range items {
		if m, ok := it.(map[string]any); ok && m != nil {
			p.peers[reflect.ValueOf(m).Pointer()] = items
		}
	}
}

func (p *Project) peersOf(m map[string]any) []any {
	if items, ok := p.peers[reflect.ValueOf(m).Pointer()]; ok {
		return items
	}
	return []any{m}
}
