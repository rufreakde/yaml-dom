package compiler

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Severity tells an error, which stops the build, from a warning.
type Severity int

const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "warning"
	}
	return "error"
}

// Row is one name with a sample of its value, listed in a Help.
type Row struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Problem is something the compiler reports. It says what is wrong in plain
// words, points at the exact place, and always carries a Help that shows how to
// fix it: either a replacement for the marked text or an example.
type Problem struct {
	// ID names the kind of Problem. It is never printed; the catalogue under
	// testdata/problems has one case per ID.
	ID       string
	Severity Severity
	Message  string

	File string // slash path as shown to the author; "" when no file is at fault
	Path string // the file on disk
	Line int    // 1-based; 0 when there is no position
	Col  int    // 1-based, in characters
	Len  int    // how many characters are marked
	// Source is the line the Problem is on.
	Source string
	Label  string // a few words under the marker

	Help string
	// Replace is the corrected text for the marked characters, when the fix is
	// that mechanical. An editor offers it as a one-click fix.
	Replace    string
	HasReplace bool
	// Example is a short piece of yamldom showing the right form.
	Example string
	Rows    []Row
	// Output is what an external tool printed; it is shown untouched.
	Output string
}

func (p *Problem) Error() string { return Render([]*Problem{p}, false) }

// Summary is the Problem on one line.
func (p *Problem) Summary() string {
	switch {
	case p.File == "":
		return p.Message
	case p.Line == 0:
		return p.File + ": " + p.Message
	}
	return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message)
}

// Problems is every Problem of one run. As an error it means the build failed.
type Problems []*Problem

func (ps Problems) Error() string { return Render(ps, false) }

// Count returns how many errors and warnings there are.
func (ps Problems) Count() (errors, warnings int) {
	for _, p := range ps {
		if p.Severity == Warning {
			warnings++
		} else {
			errors++
		}
	}
	return
}

// AsProblems returns the Problems behind an error a build returned.
func AsProblems(err error) Problems {
	if err == errReported {
		return nil
	}
	switch e := err.(type) {
	case nil:
		return nil
	case Problems:
		return e
	case *Problem:
		return Problems{e}
	case *valErr:
		return Problems{e.Problem}
	}
	return Problems{other(err)}
}

// other wraps a failure that is not about the author's yamldom, such as a file
// that cannot be read.
func other(err error) *Problem {
	return prob("system", "%v", err).
		help("this comes from the operating system, not from your yamldom. Check that the file or folder exists and can be read and written.").
		example("yamldom check .")
}

// prob starts a Problem. The id is a literal: a test collects every id from the
// source and demands a catalogue case for it.
func prob(id, format string, a ...any) *Problem {
	return &Problem{ID: id, Message: fmt.Sprintf(format, a...)}
}

func (p *Problem) warning() *Problem { p.Severity = Warning; return p }

func (p *Problem) label(format string, a ...any) *Problem {
	p.Label = fmt.Sprintf(format, a...)
	return p
}

func (p *Problem) help(format string, a ...any) *Problem {
	p.Help = fmt.Sprintf(format, a...)
	return p
}

func (p *Problem) replace(text string) *Problem {
	p.Replace, p.HasReplace = text, true
	return p
}

func (p *Problem) example(format string, a ...any) *Problem {
	p.Example = strings.TrimRight(fmt.Sprintf(format, a...), "\n")
	return p
}

func (p *Problem) rows(rows []Row) *Problem { p.Rows = rows; return p }

func (p *Problem) output(out string) *Problem {
	p.Output = strings.TrimRight(out, "\r\n")
	return p
}

// file names the file at fault when there is no line to point at.
func (p *Problem) file(rel, full string) *Problem {
	p.File, p.Path = rel, full
	return p
}

// in places the Problem in a file.
func (p *Problem) in(f *File, s span) *Problem {
	p.File, p.Path = f.Rel, f.Path
	p.Line, p.Col, p.Len = s.line, s.col, s.n
	p.Source = f.line(s.line)
	return p
}

// suggest finishes a Problem about a name that does not exist, after its Help
// sentence is set: the closest valid name becomes the fix, or else an example
// shows a valid name in use. use is a format with one %s for the name.
func (p *Problem) suggest(got string, names []string, use string) *Problem {
	if best := closest(got, names); best != "" {
		p.Help += " Did you mean `" + best + "`?"
		return p.replace(best)
	}
	if len(names) > 0 && use != "" {
		sorted := append([]string{}, names...)
		sort.Strings(sorted)
		return p.example(use, sorted[0])
	}
	return p
}

// span is a stretch of one line.
type span struct{ line, col, n int }

func (f *File) line(n int) string {
	if n < 1 || n > len(f.lines) {
		return ""
	}
	return strings.TrimRight(f.lines[n-1], "\r")
}

// span marks a node: a scalar as written, a map by its first key.
func (f *File) span(n *yaml.Node) span {
	if n == nil || n.Line == 0 {
		return span{}
	}
	if n.Kind == yaml.MappingNode && len(n.Content) > 0 {
		return f.span(n.Content[0])
	}
	w, col := 1, n.Column
	if n.Kind == yaml.ScalarNode && !strings.Contains(n.Value, "\n") && n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) == 0 {
		w = utf8.RuneCountInString(n.Value)
		// A quoted text is marked without its quotes, so a replacement keeps them.
		if n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 && w > 0 {
			col++
		}
	}
	if rest := utf8.RuneCountInString(f.line(n.Line)) - (col - 1); w > rest {
		w = rest
	}
	if w < 1 {
		w = 1
	}
	return span{n.Line, col, w}
}

// within marks part of a value: the characters expr[off:off+length], found by
// looking for expr in the lines the node covers. It falls back to the whole node.
func (f *File) within(n *yaml.Node, expr string, off, length int) span {
	if n == nil || n.Line == 0 || expr == "" || off+length > len(expr) {
		return f.span(n)
	}
	last := n.Line + strings.Count(n.Value, "\n") + 1
	for ln := n.Line; ln <= last && ln <= len(f.lines); ln++ {
		line := f.line(ln)
		from := 0
		if ln == n.Line {
			for col := 1; col < n.Column && from < len(line); col++ {
				_, size := utf8.DecodeRuneInString(line[from:])
				from += size
			}
		}
		if i := strings.Index(line[from:], expr); i >= 0 {
			col := utf8.RuneCountInString(line[:from+i+off]) + 1
			return span{ln, col, max(1, utf8.RuneCountInString(expr[off:off+length]))}
		}
	}
	return f.span(n)
}

// prob starts a Problem at a node of the file.
func (f *File) prob(n *yaml.Node, id, format string, a ...any) *Problem {
	return prob(id, format, a...).in(f, f.span(n))
}

// valErr is a Problem found while evaluating a value, before the file is known.
// It marks expr[off:off+n] of the text the value was written as.
type valErr struct {
	*Problem
	expr   string
	off, n int
	// found marks a field that was read successfully: it has no Problem, and
	// withdraws an "always empty" warning for the same place.
	found bool
}

// locate gives a Problem found inside node n its place in the file.
func (f *File) locate(n *yaml.Node, err error) error {
	if err == errReported {
		return err
	}
	switch e := err.(type) {
	case nil:
		return nil
	case *valErr:
		return e.Problem.in(f, f.within(n, e.expr, e.off, e.n))
	case *Problem:
		if e.File == "" {
			return e.in(f, f.span(n))
		}
		return e
	case Problems:
		return e
	}
	return other(err).in(f, f.span(n))
}

// report records a Problem. One place is reported once per kind, however many
// loop items or Documents run into it.
func (p *Project) report(pr *Problem) {
	p.probMu.Lock()
	defer p.probMu.Unlock()
	key := fmt.Sprintf("%s\x00%s\x00%d\x00%d", pr.ID, pr.File, pr.Line, pr.Col)
	// A Problem about a whole file is not repeated when the same thing was
	// already said at the line that refers to the file.
	said := pr.ID + "\x00" + pr.Message
	if pr.Line == 0 {
		key = said
	}
	if p.reported[key] {
		return
	}
	p.reported[key], p.reported[said] = true, true
	p.problems = append(p.problems, pr)
}

// catch records an error as Problems so the work can go on to find the next one.
func (p *Project) catch(err error) {
	for _, pr := range AsProblems(err) {
		p.report(pr)
	}
}

// sorted returns the recorded Problems in reading order: by file, then by line.
func (p *Project) sorted() Problems {
	// A field is "always empty" only if no evaluation of that place found it:
	// one list of a nested loop may lack what another has.
	for key, pr := range p.maybeEmpty {
		if !p.fieldFound[key] {
			p.report(pr)
		}
	}
	p.maybeEmpty = map[string]*Problem{}
	p.probMu.Lock()
	defer p.probMu.Unlock()
	out := append(Problems{}, p.problems...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			if a.File == "index.yaml" || b.File == "index.yaml" {
				return a.File == "index.yaml"
			}
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	return out
}

// outcome splits what was recorded: warnings for the Result, and an error if
// anything stops the build.
func (p *Project) outcome(err error) (Problems, error) {
	if err != nil {
		p.catch(err)
	}
	all := p.sorted()
	if n, _ := all.Count(); n > 0 {
		return all, all
	}
	return all, nil
}

// ---- names ----

// closest returns the candidate nearest to got, if it is near enough to be a typo.
func closest(got string, names []string) string {
	best, bestD := "", 1<<30
	for _, n := range names {
		if d := distance(strings.ToLower(got), strings.ToLower(n)); d < bestD || (d == bestD && n < best) {
			best, bestD = n, d
		}
	}
	if limit := max(1, (utf8.RuneCountInString(got)+1)/3); bestD > limit {
		return ""
	}
	return best
}

// distance is the number of single-character edits between two words; swapping
// two neighbours counts as one.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}

const listed = 8 // how many names a Help lists before it shortens

// nearest returns up to `listed` names: all of them in order, or, when there
// are more, the ones closest to got.
func nearest(got string, names []string) (shown []string, more int) {
	sorted := append([]string{}, names...)
	sort.Strings(sorted)
	if len(sorted) <= listed {
		return sorted, 0
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		return distance(strings.ToLower(got), strings.ToLower(sorted[i])) < distance(strings.ToLower(got), strings.ToLower(sorted[j]))
	})
	shown = sorted[:listed]
	sort.Strings(shown)
	return shown, len(sorted) - listed
}

// nameList writes names as "`a`, `b` and `c`", shortened when there are many.
func nameList(got string, names []string) string {
	shown, more := nearest(got, names)
	quoted := make([]string, len(shown))
	for i, n := range shown {
		quoted[i] = "`" + n + "`"
	}
	if more > 0 {
		return strings.Join(quoted, ", ") + " and " + strconv.Itoa(more) + " more"
	}
	if len(quoted) == 1 {
		return quoted[0]
	}
	return strings.Join(quoted[:len(quoted)-1], ", ") + " and " + quoted[len(quoted)-1]
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---- sample values ----

// credentialWords are the name parts that mark a value as a credential. A
// value with such a name is shown as ****** wherever yamldom displays data.
var credentialWords = map[string]bool{
	"password": true, "passwd": true, "pwd": true, "pass": true, "secret": true, "token": true,
	"credential": true, "auth": true, "session": true, "cookie": true, "pin": true, "iban": true,
	"ssn": true, "key": true, "private": true, "login": true, "jwt": true,
}

// IsCredential reports whether a name looks like a credential: one of its
// words (split at capitals, _ and -) is on the list, with or without a plural s.
func IsCredential(name string) bool {
	var words []string
	start := 0
	runes := []rune(name)
	flush := func(end int) {
		if end > start {
			words = append(words, strings.ToLower(string(runes[start:end])))
		}
	}
	for i, r := range runes {
		switch {
		case r == '_' || r == '-' || r == '.' || r == ' ':
			flush(i)
			start = i + 1
		case unicode.IsUpper(r) && i > start && !unicode.IsUpper(runes[i-1]):
			flush(i)
			start = i
		}
	}
	flush(len(runes))
	for _, w := range words {
		if credentialWords[w] || (strings.HasSuffix(w, "s") && credentialWords[strings.TrimSuffix(w, "s")]) {
			return true
		}
	}
	return false
}

const sampleWidth = 40

// Sample is a short display form of a value. A credential is masked.
func Sample(name string, v any) string {
	if IsCredential(name) {
		return "******"
	}
	switch x := v.(type) {
	case nil, missingT:
		return "(empty)"
	case string:
		return strconv.Quote(cut(x))
	case []any:
		if len(x) == 1 {
			return "list of 1 item"
		}
		return fmt.Sprintf("list of %d items", len(x))
	case map[string]any:
		return "map with " + cut(strings.Join(keys(x), ", "))
	}
	return cut(text(v))
}

func cut(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > sampleWidth {
		return string(r[:sampleWidth-1]) + "…"
	}
	return s
}

// sampleRows lists the names of a map with a sample each, the ones closest to
// got when there are many.
func sampleRows(got string, m map[string]any) []Row {
	shown, _ := nearest(got, keys(m))
	rows := make([]Row, len(shown))
	for i, k := range shown {
		rows[i] = Row{k, Sample(k, m[k])}
	}
	return rows
}

// NewProblem makes a Problem that is not about a place in a file, for the
// commands around the compiler: a folder that is no Project, a port in use.
// Like every Problem it must say how to fix it.
func NewProblem(id, message, help, example string) *Problem {
	return prob(id, "%s", message).help("%s", help).example("%s", example)
}
