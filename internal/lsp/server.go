// Package lsp is yamldom's language server: it lets an editor show Problems as
// they are typed, complete names, describe what is under the cursor, jump to
// definitions and apply the fix a Problem suggests.
//
// It speaks the Language Server Protocol over standard input and output, and
// implements the small part of it that these features need. Everything it knows
// comes from the compiler, so an editor and a build can never disagree.
package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/rufreakde/yaml-dom/internal/compiler"
)

// Delay is how long the server waits after the last keystroke before it
// checks the Project again.
var Delay = 300 * time.Millisecond

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type textEdit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

type diagnostic struct {
	Range    span   `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
	Data     *fix   `json:"data,omitempty"`
}

// fix travels with a diagnostic so that a quick fix needs no second lookup.
type fix struct {
	Replace string `json:"replace"`
}

type document struct {
	uri   string
	path  string
	text  string
	lines []string
}

type server struct {
	out       *bufio.Writer
	docs      map[string]*document // by comparable path
	analyses  map[string]*compiler.Analysis
	dirty     map[string]bool
	published map[string]map[string]bool // root -> uris that show Problems
	shutdown  bool
}

// Serve runs the server until the editor ends the session.
func Serve(in io.Reader, out io.Writer) error {
	s := &server{out: bufio.NewWriter(out), docs: map[string]*document{}, analyses: map[string]*compiler.Analysis{},
		dirty: map[string]bool{}, published: map[string]map[string]bool{}}
	incoming := make(chan *message)
	failed := make(chan error, 1)
	go func() {
		r := bufio.NewReader(in)
		for {
			m, err := read(r)
			if err != nil {
				failed <- err
				return
			}
			incoming <- m
		}
	}()
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	for {
		select {
		case err := <-failed:
			if err == io.EOF {
				return nil
			}
			return err
		case <-timer.C:
			s.recheck()
		case m := <-incoming:
			if done := s.handle(m); done {
				return nil
			}
			if len(s.dirty) > 0 {
				timer.Reset(Delay)
			}
		}
	}
}

func read(r *bufio.Reader) (*message, error) {
	length := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if name, value, ok := strings.Cut(line, ":"); ok && strings.EqualFold(name, "Content-Length") {
			length, _ = strconv.Atoi(strings.TrimSpace(value))
		}
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	m := &message{}
	if err := json.Unmarshal(body, m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *server) send(m *message) {
	m.JSONRPC = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		return
	}
	fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n", len(body))
	s.out.Write(body)
	s.out.Flush()
}

// reply answers a request. A nil result is sent as null, which the protocol
// uses for "nothing here".
func (s *server) reply(id json.RawMessage, result any) {
	if result == nil {
		result = json.RawMessage("null")
	}
	s.send(&message{ID: id, Result: result})
}

func (s *server) notify(method string, params any) {
	raw, _ := json.Marshal(params)
	s.send(&message{Method: method, Params: raw})
}

type docParams struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
	Position       position `json:"position"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
	Context struct {
		Diagnostics []diagnostic `json:"diagnostics"`
	} `json:"context"`
}

func (s *server) handle(m *message) (done bool) {
	var p docParams
	if len(m.Params) > 0 {
		json.Unmarshal(m.Params, &p)
	}
	switch m.Method {
	case "initialize":
		s.reply(m.ID, map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":   map[string]any{"openClose": true, "change": 1},
				"completionProvider": map[string]any{"triggerCharacters": []string{"$", "{", ".", " ", "-"}},
				"hoverProvider":      true,
				"definitionProvider": true,
				"codeActionProvider": map[string]any{"codeActionKinds": []string{"quickfix"}},
			},
			"serverInfo": map[string]any{"name": "yamldom"},
		})
	case "shutdown":
		s.shutdown = true
		s.reply(m.ID, nil)
	case "exit":
		return true
	case "textDocument/didOpen":
		d := s.open(p.TextDocument.URI, p.TextDocument.Text)
		if root := s.rootOf(d.path); root != "" {
			s.dirty[root] = true
			s.recheck() // a file just opened shows its Problems at once
		}
	case "textDocument/didChange":
		if len(p.ContentChanges) > 0 {
			d := s.open(p.TextDocument.URI, p.ContentChanges[len(p.ContentChanges)-1].Text)
			if root := s.rootOf(d.path); root != "" {
				s.dirty[root] = true
			}
		}
	case "textDocument/didSave":
		if d := s.doc(p.TextDocument.URI); d != nil {
			if root := s.rootOf(d.path); root != "" {
				s.dirty[root] = true
			}
		}
	case "textDocument/didClose":
		if d := s.doc(p.TextDocument.URI); d != nil {
			delete(s.docs, key(d.path))
			if root := s.rootOf(d.path); root != "" {
				s.dirty[root] = true // the file on disk counts again
			}
		}
	case "textDocument/completion":
		s.reply(m.ID, s.completion(p))
	case "textDocument/hover":
		s.reply(m.ID, s.hover(p))
	case "textDocument/definition":
		s.reply(m.ID, s.definition(p))
	case "textDocument/codeAction":
		s.reply(m.ID, s.codeActions(p))
	default:
		if len(m.ID) > 0 && m.Method != "" {
			s.send(&message{ID: m.ID, Error: &rpcError{Code: -32601, Message: "yamldom does not handle " + m.Method}})
		}
	}
	return false
}

// ---- documents and Projects ----

func key(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	return path
}

var drivePath = regexp.MustCompile(`^/[A-Za-z]:`)

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if drivePath.MatchString(p) {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

func pathToURI(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

func (s *server) open(uri, text string) *document {
	d := &document{uri: uri, path: uriToPath(uri), text: text, lines: strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")}
	s.docs[key(d.path)] = d
	return d
}

func (s *server) doc(uri string) *document { return s.docs[key(uriToPath(uri))] }

func (s *server) uriOf(path string) string {
	if d := s.docs[key(path)]; d != nil {
		return d.uri // the editor's own spelling, so the Problems land on its tab
	}
	return pathToURI(path)
}

func (s *server) exists(path string) bool {
	if s.docs[key(path)] != nil {
		return true
	}
	_, err := os.Stat(path)
	return err == nil
}

// isProject tells a yamldom Project from a folder that merely has a file
// called index.yaml: there is a yamldom.config.yaml beside it, or the index
// starts a line with a reserved root.
func (s *server) isProject(dir string) bool {
	index := filepath.Join(dir, "index.yaml")
	raw, open := s.unsaved(index)
	if !open {
		var err error
		if raw, err = os.ReadFile(index); err != nil {
			return false
		}
	}
	if s.exists(filepath.Join(dir, "yamldom.config.yaml")) {
		return true
	}
	for _, line := range strings.Split(string(raw), "\n") {
		for _, root := range []string{"$body", "$head", "$import", "$state"} {
			if strings.HasPrefix(line, root+":") {
				return true
			}
		}
	}
	return false
}

// rootOf finds the Project a file belongs to: the nearest folder above it that
// holds the index.yaml of a yamldom Project. A file outside any Project gets
// no help.
func (s *server) rootOf(path string) string {
	if path == "" {
		return ""
	}
	dir := filepath.Dir(path)
	for {
		if s.isProject(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func (s *server) unsaved(path string) ([]byte, bool) {
	if d := s.docs[key(path)]; d != nil {
		return []byte(d.text), true
	}
	return nil, false
}

// recheck analyses every Project whose text changed and shows its Problems.
func (s *server) recheck() {
	for root := range s.dirty {
		delete(s.dirty, root)
		a := compiler.Analyze(root, s.unsaved)
		s.analyses[key(root)] = a
		s.publish(root, a)
	}
}

// analysis returns the latest analysis of a document's Project. It may be a
// moment behind the text; names are completed from the text as it is now.
func (s *server) analysis(d *document) *compiler.Analysis {
	root := s.rootOf(d.path)
	if root == "" {
		return nil
	}
	if a := s.analyses[key(root)]; a != nil {
		return a
	}
	delete(s.dirty, root)
	a := compiler.Analyze(root, s.unsaved)
	s.analyses[key(root)] = a
	s.publish(root, a)
	return a
}

// ---- positions ----

// The protocol counts a position in UTF-16 units; the compiler in characters.

func toChars(line string, units int) int {
	n, chars := 0, 0
	for _, r := range line {
		if n >= units {
			break
		}
		n += len(utf16.Encode([]rune{r}))
		chars++
	}
	return chars
}

func toUnits(line string, chars int) int {
	n, i := 0, 0
	for _, r := range line {
		if i >= chars {
			break
		}
		n += len(utf16.Encode([]rune{r}))
		i++
	}
	if i < chars {
		n += chars - i
	}
	return n
}

func (d *document) line(n int) string {
	if n < 0 || n >= len(d.lines) {
		return ""
	}
	return d.lines[n]
}

func (d *document) cursor(p position) (int, int) {
	return p.Line, toChars(d.line(p.Line), p.Character)
}

// ---- Problems ----

func (s *server) publish(root string, a *compiler.Analysis) {
	byURI := map[string][]diagnostic{}
	for _, p := range a.Problems {
		path := p.Path
		if path == "" {
			path = filepath.Join(a.Root, "index.yaml") // not about one file: shown on the Index
		}
		uri := s.uriOf(path)
		dg := diagnostic{Severity: 1, Source: "yamldom", Message: describe(p)}
		if p.Severity == compiler.Warning {
			dg.Severity = 2
		}
		if p.Line > 0 {
			from := toUnits(p.Source, p.Col-1)
			to := toUnits(p.Source, p.Col-1+max(1, p.Len))
			dg.Range = span{position{p.Line - 1, from}, position{p.Line - 1, to}}
			if p.HasReplace {
				dg.Data = &fix{Replace: p.Replace}
			}
		} else {
			dg.Range = span{position{0, 0}, position{0, 1}}
		}
		byURI[uri] = append(byURI[uri], dg)
	}
	shown := map[string]bool{}
	for uri, list := range byURI {
		shown[uri] = true
		s.notify("textDocument/publishDiagnostics", map[string]any{"uri": uri, "diagnostics": list})
	}
	for uri := range s.published[key(root)] {
		if !shown[uri] {
			s.notify("textDocument/publishDiagnostics", map[string]any{"uri": uri, "diagnostics": []diagnostic{}})
		}
	}
	s.published[key(root)] = shown
}

// describe is a Problem as an editor shows it: what is wrong, then the help.
func describe(p *compiler.Problem) string {
	var sb strings.Builder
	sb.WriteString(p.Message)
	if p.Output != "" {
		sb.WriteString("\n\n" + p.Output)
	}
	sb.WriteString("\n\nhelp: " + p.Help)
	wide := 0
	for _, r := range p.Rows {
		wide = max(wide, len([]rune(r.Name)))
	}
	for _, r := range p.Rows {
		sb.WriteString("\n  " + r.Name + strings.Repeat(" ", wide-len([]rune(r.Name))+2) + r.Value)
	}
	switch {
	case p.HasReplace && p.Line > 0:
		sb.WriteString("\n\nchange it to: " + p.Replace)
	case p.Example != "":
		sb.WriteString("\n\n" + p.Example)
	}
	return sb.String()
}

// codeActions offers the fix of each Problem that has a mechanical one.
func (s *server) codeActions(p docParams) any {
	actions := []map[string]any{}
	for _, dg := range p.Context.Diagnostics {
		if dg.Source != "yamldom" || dg.Data == nil {
			continue
		}
		title := "Change to `" + dg.Data.Replace + "`"
		if dg.Data.Replace == "" {
			title = "Remove it"
		}
		actions = append(actions, map[string]any{
			"title":       title,
			"kind":        "quickfix",
			"isPreferred": true,
			"diagnostics": []diagnostic{dg},
			"edit": map[string]any{"changes": map[string][]textEdit{
				p.TextDocument.URI: {{Range: dg.Range, NewText: dg.Data.Replace}},
			}},
		})
	}
	return actions
}

// ---- completion, hover, definition ----

var itemKinds = map[compiler.ItemKind]int{
	compiler.ItemKeyword: 14, compiler.ItemComponent: 9, compiler.ItemInput: 5, compiler.ItemElement: 7,
	compiler.ItemAttribute: 10, compiler.ItemValue: 12, compiler.ItemFile: 17, compiler.ItemSlot: 8,
}

func (s *server) completion(p docParams) any {
	d := s.doc(p.TextDocument.URI)
	if d == nil {
		return nil
	}
	a := s.analysis(d)
	if a == nil {
		return nil
	}
	line, col := d.cursor(p.Position)
	items := []map[string]any{}
	for i, it := range a.Complete(d.path, d.lines, line, col) {
		insert := it.Insert
		if insert == "" {
			insert = it.Label
		}
		item := map[string]any{
			"label":      it.Label,
			"kind":       itemKinds[it.Kind],
			"filterText": it.Label,
			"sortText":   fmt.Sprintf("%04d", i),
			"textEdit": textEdit{
				Range:   span{position{line, toUnits(d.line(line), it.Start)}, p.Position},
				NewText: insert,
			},
		}
		if it.Detail != "" {
			item["detail"] = it.Detail
		}
		if it.Doc != "" {
			item["documentation"] = map[string]string{"kind": "markdown", "value": it.Doc}
		}
		items = append(items, item)
	}
	return map[string]any{"isIncomplete": false, "items": items}
}

func (s *server) hover(p docParams) any {
	d := s.doc(p.TextDocument.URI)
	if d == nil {
		return nil
	}
	a := s.analysis(d)
	if a == nil {
		return nil
	}
	line, col := d.cursor(p.Position)
	info := a.Hover(d.path, d.lines, line, col)
	if info == nil {
		return nil
	}
	text := d.line(line)
	return map[string]any{
		"contents": map[string]string{"kind": "markdown", "value": info.Text},
		"range":    span{position{line, toUnits(text, info.Start)}, position{line, toUnits(text, info.End)}},
	}
}

func (s *server) definition(p docParams) any {
	d := s.doc(p.TextDocument.URI)
	if d == nil {
		return nil
	}
	a := s.analysis(d)
	if a == nil {
		return nil
	}
	line, col := d.cursor(p.Position)
	loc := a.Definition(d.path, d.lines, line, col)
	if loc == nil {
		return nil
	}
	return map[string]any{
		"uri":   s.uriOf(loc.Path),
		"range": span{position{loc.Line, loc.Col}, position{loc.Line, loc.Col + loc.Len}},
	}
}
