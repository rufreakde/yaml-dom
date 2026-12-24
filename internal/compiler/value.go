package compiler

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type missingT struct{}

// Missing is the value of an optional Input that was not passed, or of a field
// absent from a data item.
var Missing = missingT{}

// Scope resolves ${…} names: loop variables, Inputs and Data imports, plus State.
type Scope struct {
	vars   map[string]any
	state  map[string]any
	parent *Scope
}

func (s *Scope) child(name string, v any) *Scope {
	return &Scope{vars: map[string]any{name: v}, state: s.state, parent: s}
}

func (s *Scope) lookup(expr string) (any, error) {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	var cur any
	if parts[0] == "state" {
		if s.state == nil {
			return nil, fmt.Errorf("a Package cannot read State; pass the value as an Input")
		}
		if len(parts) < 2 {
			return s.state, nil
		}
		v, ok := s.state[parts[1]]
		if !ok {
			return nil, fmt.Errorf("unknown State entry %q", parts[1])
		}
		cur, parts = v, parts[1:]
	} else {
		found := false
		for sc := s; sc != nil && !found; sc = sc.parent {
			cur, found = sc.vars[parts[0]]
		}
		if !found {
			return nil, fmt.Errorf("unknown name %q", parts[0])
		}
	}
	for _, part := range parts[1:] {
		m, ok := cur.(map[string]any)
		if !ok {
			return Missing, nil
		}
		if cur, ok = m[part]; !ok {
			return Missing, nil
		}
	}
	if cur == nil {
		return Missing, nil
	}
	return cur, nil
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

func checkType(d InputDecl, v any) error {
	ok := false
	switch d.Type {
	case "string":
		_, ok = v.(string)
	case "number":
		switch v.(type) {
		case int, float64:
			ok = true
		}
	case "boolean":
		_, ok = v.(bool)
	case "list":
		_, ok = v.([]any)
	case "map":
		_, ok = v.(map[string]any)
	case "enum":
		s, isStr := v.(string)
		for _, e := range d.Enum {
			ok = ok || (isStr && e == s)
		}
		if !ok {
			return fmt.Errorf("input %q must be one of %v, got %q", d.Name, d.Enum, text(v))
		}
	}
	if !ok {
		return fmt.Errorf("input %q must be a %s, got %T", d.Name, d.Type, v)
	}
	return nil
}
