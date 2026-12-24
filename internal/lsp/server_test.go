package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const indexText = `$import:
  card: components/card.comp.yaml
$body:
  - card:
      titel: Hello
`

const cardText = `$inputs:
  title: string
$root:
  article:
    - h2: ${title}
`

// editor plays the part of an editor talking to the server.
type editor struct {
	t    *testing.T
	in   io.Writer
	out  *bufio.Reader
	next int
	done chan error
}

func start(t *testing.T) *editor {
	t.Helper()
	Delay = 20 * time.Millisecond
	toServer, fromEditor := io.Pipe()
	toEditor, fromServer := io.Pipe()
	e := &editor{t: t, in: fromEditor, out: bufio.NewReader(toEditor), done: make(chan error, 1)}
	go func() { e.done <- Serve(toServer, fromServer) }()
	t.Cleanup(func() { fromEditor.Close() })
	return e
}

func (e *editor) send(method string, id any, params any) {
	e.t.Helper()
	m := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
	if id != nil {
		m["id"] = id
	}
	body, _ := json.Marshal(m)
	fmt.Fprintf(e.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
}

func (e *editor) read() map[string]any {
	e.t.Helper()
	type result struct {
		m   *message
		err error
	}
	ch := make(chan result, 1)
	go func() {
		m, err := read(e.out)
		ch <- result{m, err}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			e.t.Fatalf("reading from the server: %v", r.err)
		}
		raw, _ := json.Marshal(r.m)
		out := map[string]any{}
		json.Unmarshal(raw, &out)
		if len(r.m.Params) > 0 {
			var params any
			json.Unmarshal(r.m.Params, &params)
			out["params"] = params
		}
		return out
	case <-time.After(10 * time.Second):
		e.t.Fatal("the server did not answer")
		return nil
	}
}

// call sends a request and returns its result, skipping notifications.
func (e *editor) call(method string, params any) any {
	e.t.Helper()
	e.next++
	e.send(method, e.next, params)
	for {
		m := e.read()
		if id, ok := m["id"].(float64); ok && int(id) == e.next {
			if m["error"] != nil {
				e.t.Fatalf("%s failed: %v", method, m["error"])
			}
			return m["result"]
		}
	}
}

// diagnostics waits for the Problems of one file.
func (e *editor) diagnostics(uri string) []any {
	e.t.Helper()
	for {
		m := e.read()
		if m["method"] != "textDocument/publishDiagnostics" {
			continue
		}
		p := m["params"].(map[string]any)
		if p["uri"] == uri {
			list, _ := p["diagnostics"].([]any)
			return list
		}
	}
}

func site(t *testing.T) (root, indexURI string) {
	root = filepath.Join(t.TempDir(), "site")
	for rel, text := range map[string]string{"index.yaml": indexText, "components/card.comp.yaml": cardText} {
		full := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(text), 0o644)
	}
	return root, pathToURI(filepath.Join(root, "index.yaml"))
}

func doc(uri string) map[string]any { return map[string]any{"uri": uri} }

func TestSessionProblemsFixAndClear(t *testing.T) {
	root, uri := site(t)
	e := start(t)
	caps := e.call("initialize", map[string]any{}).(map[string]any)["capabilities"].(map[string]any)
	for _, c := range []string{"completionProvider", "hoverProvider", "definitionProvider", "codeActionProvider", "textDocumentSync"} {
		if caps[c] == nil {
			t.Errorf("the server does not announce %s", c)
		}
	}

	// Opening a file shows its Problems.
	e.send("textDocument/didOpen", nil, map[string]any{"textDocument": map[string]any{"uri": uri, "text": indexText}})
	problems := e.diagnostics(uri)
	if len(problems) != 1 {
		t.Fatalf("want the one typo, got %v", problems)
	}
	p := problems[0].(map[string]any)
	msg := p["message"].(string)
	if !strings.Contains(msg, "`card` has no Input named `titel`") || !strings.Contains(msg, "help: ") || !strings.Contains(msg, "change it to: title") {
		t.Errorf("the Problem should carry its help and fix:\n%s", msg)
	}
	rng := p["range"].(map[string]any)
	if s := rng["start"].(map[string]any); s["line"].(float64) != 4 || s["character"].(float64) != 6 {
		t.Errorf("the Problem should mark `titel` at 5:7, got %v", rng)
	}

	// The fix is offered as a one-click change.
	actions := e.call("textDocument/codeAction", map[string]any{
		"textDocument": doc(uri), "range": rng, "context": map[string]any{"diagnostics": problems},
	}).([]any)
	if len(actions) != 1 {
		t.Fatalf("want one quick fix, got %v", actions)
	}
	action := actions[0].(map[string]any)
	edits := action["edit"].(map[string]any)["changes"].(map[string]any)[uri].([]any)
	if action["title"] != "Change to `title`" || edits[0].(map[string]any)["newText"] != "title" {
		t.Errorf("unexpected quick fix: %v", action)
	}

	// Typing the fix, without saving, clears the Problem.
	fixed := strings.Replace(indexText, "titel", "title", 1)
	e.send("textDocument/didChange", nil, map[string]any{"textDocument": doc(uri), "contentChanges": []any{map[string]any{"text": fixed}}})
	if left := e.diagnostics(uri); len(left) != 0 {
		t.Errorf("the Problem should be gone once the text is right, got %v", left)
	}
	if raw, _ := os.ReadFile(filepath.Join(root, "index.yaml")); string(raw) != indexText {
		t.Error("the server must never write the file")
	}
	if _, err := os.Stat(filepath.Join(root, "dist")); err == nil {
		t.Error("the server must not build into dist")
	}

	// The file stays understood while it is not valid YAML.
	typing := fixed + "  - card:\n      ti"
	e.send("textDocument/didChange", nil, map[string]any{"textDocument": doc(uri), "contentChanges": []any{map[string]any{"text": typing}}})
	list := e.call("textDocument/completion", map[string]any{"textDocument": doc(uri), "position": map[string]any{"line": 6, "character": 8}}).(map[string]any)["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["label"] != "title" {
		t.Fatalf("typing `ti` under a use should offer `title`, got %v", list)
	}
	edit := list[0].(map[string]any)["textEdit"].(map[string]any)
	if edit["newText"] != "title:" || edit["range"].(map[string]any)["start"].(map[string]any)["character"].(float64) != 6 {
		t.Errorf("the completion should replace the typed letters: %v", edit)
	}

	hover := e.call("textDocument/hover", map[string]any{"textDocument": doc(uri), "position": map[string]any{"line": 3, "character": 6}}).(map[string]any)
	if text := hover["contents"].(map[string]any)["value"].(string); !strings.Contains(text, "components/card.comp.yaml") || !strings.Contains(text, "`title`: string, required") {
		t.Errorf("hover on the use should describe the Component:\n%s", text)
	}
	def := e.call("textDocument/definition", map[string]any{"textDocument": doc(uri), "position": map[string]any{"line": 3, "character": 6}}).(map[string]any)
	if !strings.HasSuffix(def["uri"].(string), "components/card.comp.yaml") {
		t.Errorf("definition should lead to the Component file, got %v", def)
	}

	if got := e.call("shutdown", nil); got != nil {
		t.Errorf("shutdown answers null, got %v", got)
	}
	e.send("exit", nil, nil)
	select {
	case err := <-e.done:
		if err != nil {
			t.Errorf("the server should end cleanly: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the server did not stop on exit")
	}
}

func TestFileOutsideAProjectGetsNoHelp(t *testing.T) {
	dir := t.TempDir()
	uri := pathToURI(filepath.Join(dir, "notes.yaml"))
	e := start(t)
	e.call("initialize", map[string]any{})
	e.send("textDocument/didOpen", nil, map[string]any{"textDocument": map[string]any{"uri": uri, "text": "a: 1\n"}})
	if got := e.call("textDocument/completion", map[string]any{"textDocument": doc(uri), "position": map[string]any{"line": 0, "character": 0}}); got != nil {
		t.Errorf("a YAML file outside any Project is left alone, got %v", got)
	}
}

func TestPositionsCountUTF16(t *testing.T) {
	line := `title: "😀 ${name}"`
	chars := len([]rune(line[:strings.Index(line, "${")]))
	if units := toUnits(line, chars); units != chars+1 {
		t.Errorf("an emoji is two units: want %d, got %d", chars+1, units)
	}
	if back := toChars(line, chars+1); back != chars {
		t.Errorf("and back: want %d, got %d", chars, back)
	}
	if p := uriToPath(pathToURI(filepath.Join(os.TempDir(), "a b", "index.yaml"))); p != filepath.Join(os.TempDir(), "a b", "index.yaml") {
		t.Errorf("a path survives the trip through a URI, got %q", p)
	}
}

func TestAForeignIndexYamlIsLeftAlone(t *testing.T) {
	dir := t.TempDir()
	text := "openapi: 3.0.0\npaths: {}\n"
	os.WriteFile(filepath.Join(dir, "index.yaml"), []byte(text), 0o644)
	uri := pathToURI(filepath.Join(dir, "index.yaml"))
	e := start(t)
	e.call("initialize", map[string]any{})
	e.send("textDocument/didOpen", nil, map[string]any{"textDocument": map[string]any{"uri": uri, "text": text}})
	if got := e.call("textDocument/completion", map[string]any{"textDocument": doc(uri), "position": map[string]any{"line": 0, "character": 0}}); got != nil {
		t.Errorf("an index.yaml that is not yamldom gets no help and no Problems, got %v", got)
	}
}
