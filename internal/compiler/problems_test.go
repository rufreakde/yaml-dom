package compiler

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the expected output of the Problem catalogue")

// The catalogue: testdata/problems/<id>.txt holds one small broken Project per
// kind of Problem and, after "-- expect --", exactly what yamldom prints for it.
// Run `go test ./internal/compiler -run Catalogue -update` after changing a
// message, and read the diff.
//
// A case file is a list of files, each introduced by "-- path --".

type problemCase struct {
	id     string
	files  map[string]string
	env    map[string]string
	expect string
}

func readCase(t *testing.T, path string) problemCase {
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c := problemCase{id: strings.TrimSuffix(filepath.Base(path), ".txt"), files: map[string]string{}, env: map[string]string{}}
	name := ""
	var body []string
	flush := func() {
		text := strings.Join(body, "\n")
		switch {
		case name == "expect":
			c.expect = strings.TrimRight(text, "\n")
		case name == "env":
			for _, line := range strings.Fields(text) {
				k, v, _ := strings.Cut(line, "=")
				c.env[k] = v
			}
		case name != "":
			c.files[name] = text
		}
		body = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "-- ") && strings.HasSuffix(line, " --") {
			flush()
			name = strings.TrimSuffix(strings.TrimPrefix(line, "-- "), " --")
			continue
		}
		body = append(body, line)
	}
	flush()
	return c
}

func TestProblemCatalogue(t *testing.T) {
	paths, _ := filepath.Glob("testdata/problems/*.txt")
	if len(paths) == 0 {
		t.Fatal("no catalogue cases found")
	}
	for _, path := range paths {
		c := readCase(t, path)
		t.Run(c.id, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "site")
			for rel, content := range c.files {
				full := filepath.Join(root, filepath.FromSlash(rel))
				os.MkdirAll(filepath.Dir(full), 0o755)
				os.WriteFile(full, []byte(content), 0o644)
			}
			os.MkdirAll(root, 0o755)
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			res, err := Check(root)
			problems := res.Problems
			if len(problems) == 0 {
				problems = AsProblems(err)
			}
			found := false
			for _, p := range problems {
				found = found || p.ID == c.id
				// The rule: every Problem says how to fix it, and shows it.
				if p.Help == "" {
					t.Errorf("%s: no help", p.ID)
				}
				if !p.HasReplace && p.Example == "" {
					t.Errorf("%s: the help shows no fix: neither a corrected line nor an example", p.ID)
				}
				if p.File != "" && p.Line > 0 && p.Source == "" {
					t.Errorf("%s: no source line for %s:%d", p.ID, p.File, p.Line)
				}
			}
			if !found {
				t.Errorf("the case does not produce the Problem %q", c.id)
			}
			got := Render(problems, false)
			if *update {
				raw, _ := os.ReadFile(path)
				text := strings.ReplaceAll(string(raw), "\r\n", "\n")
				if i := strings.Index(text, "-- expect --"); i >= 0 {
					text = text[:i]
				}
				text = strings.TrimRight(text, "\n") + "\n-- expect --\n" + got + "\n"
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			if got != c.expect {
				t.Errorf("output changed. Run with -update and review the diff.\n--- got ---\n%s\n--- want ---\n%s", got, c.expect)
			}
		})
	}
}

// Problems that need the network, git or another program to appear, so no
// self-contained case can produce them. Other tests cover them.
var outsideCatalogue = map[string]bool{
	"fetch-failed": true, "not-downloaded": true, "pin-mismatch": true, "pin-missing": true,
	"pin-missing-in-package": true, "pin-write": true, "pinned": true, "hook-failed": true,
	"system": true, "init-exists": true, "boilerplate-no-index": true,
	// reported by describe and create, which have their own tests
	"describe-what": true, "describe-unknown": true, "create-kind": true, "create-name": true,
	"create-input": true, "create-exists": true,
	// reported only when previews are built; TestPreview covers it
	"preview-shape": true,
}

var probIDRe = regexp.MustCompile(`\bprob\([^"\n]*?"([a-z0-9-]+)"`)

// Every kind of Problem the compiler can report has a case in the catalogue.
func TestEveryProblemHasACase(t *testing.T) {
	sources, _ := filepath.Glob("*.go")
	ids := map[string]bool{}
	for _, src := range sources {
		if strings.HasSuffix(src, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range probIDRe.FindAllStringSubmatch(string(raw), -1) {
			ids[m[1]] = true
		}
	}
	if len(ids) < 50 {
		t.Fatalf("found only %d Problem ids in the source; the pattern no longer matches", len(ids))
	}
	var missing []string
	for id := range ids {
		if outsideCatalogue[id] {
			continue
		}
		if _, err := os.Stat(filepath.Join("testdata", "problems", id+".txt")); err != nil {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("no catalogue case for: %s\nadd testdata/problems/<id>.txt for each", strings.Join(missing, ", "))
	}
	cases, _ := filepath.Glob("testdata/problems/*.txt")
	for _, c := range cases {
		if id := strings.TrimSuffix(filepath.Base(c), ".txt"); !ids[id] {
			t.Errorf("testdata/problems/%s.txt is a case for a Problem that no longer exists", id)
		}
	}
}

func TestClosestAndCredentials(t *testing.T) {
	if got := closest("titel", []string{"title", "price", "image"}); got != "title" {
		t.Errorf("closest = %q", got)
	}
	if got := closest("zzz", []string{"title", "price"}); got != "" {
		t.Errorf("a far name should suggest nothing, got %q", got)
	}
	for name, want := range map[string]bool{
		"password": true, "userPassword": true, "apiKey": true, "api_key": true, "key": true, "keys": true,
		"authToken": true, "jwt": true, "login": true, "privateNote": true, "pin": true, "sessionId": true,
		"keyword": false, "author": false, "shipping": false, "passenger": false, "monkey": false, "name": false,
		"tokenizer": false, "loginCount": true,
	} {
		if got := IsCredential(name); got != want {
			t.Errorf("IsCredential(%q) = %v, want %v", name, got, want)
		}
	}
	if got := Sample("password", "hunter2"); got != "******" {
		t.Errorf("a credential is masked, got %q", got)
	}
	if got := Sample("name", strings.Repeat("x", 80)); len([]rune(got)) > sampleWidth+2 {
		t.Errorf("a long value is cut, got %d characters", len([]rune(got)))
	}
}

func TestRenderColoursPairs(t *testing.T) {
	p := prob("unknown-field", "`product` has no value named `nmae`").help("these exist.").
		rows([]Row{{"name", `"Oak Stool"`}, {"price", "129"}}).replace("name")
	p.File, p.Line, p.Col, p.Len, p.Source = "index.yaml", 3, 20, 4, "  title: ${product.nmae}"
	plain := Render([]*Problem{p}, false)
	if strings.Contains(plain, "\x1b[") {
		t.Errorf("plain output must carry no colour codes:\n%q", plain)
	}
	if !strings.Contains(plain, "   |   name   \"Oak Stool\"\n   |   price  129") {
		t.Errorf("rows must line up in columns without colour:\n%s", plain)
	}
	if !strings.Contains(plain, " 3 |   title: ${product.name}") {
		t.Errorf("the corrected line is missing:\n%s", plain)
	}
	coloured := Render([]*Problem{p}, true)
	first, second := rowColours[0], rowColours[1]
	if strings.Count(coloured, first+"name"+cReset) != 2 || !strings.Contains(coloured, first+`"Oak Stool"`+cReset) {
		t.Errorf("a name, its value and its use in the corrected line share one colour:\n%q", coloured)
	}
	if !strings.Contains(coloured, second+"price"+cReset) || !strings.Contains(coloured, second+"129"+cReset) {
		t.Errorf("the second row has its own colour:\n%q", coloured)
	}
}
