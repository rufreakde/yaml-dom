// Package importer turns HTML back into yamldom (SPEC section 14). HTML that
// carries Round-trip metadata yields the Index it was built from; any other HTML
// yields one Component per element of <body> and an Index that uses them.
package importer

import (
	"github.com/rufreakde/yaml-dom/internal/compiler"

	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"gopkg.in/yaml.v3"
)

// Result reports what an import wrote. Paths are relative to the output folder.
type Result struct {
	Written  []string
	Warnings []string
}

type output struct {
	rel  string
	data []byte
}

type importer struct {
	warnings []string
	files    []output
	imports  *yaml.Node // the Index's $import map
	paths    map[string]string
	specs    map[string]*elementSpec // by yamldom Element name
	needs    map[string]bool         // Specs the Component being written must import
	imported []string                // Specs any Component imports, in order
	packages map[string]bool         // svg, mathml: Standard library packages in use
}

func (im *importer) warn(format string, a ...any) {
	if w := fmt.Sprintf(format, a...); !slices.Contains(im.warnings, w) {
		im.warnings = append(im.warnings, w)
	}
}

// addImport records name → path once, in order of first use.
func (im *importer) addImport(name, path string) {
	if old, ok := im.paths[name]; ok {
		if old != path {
			im.warn("%q is used both as a Component and as a Feature; only %s is imported", name, old)
		}
		return
	}
	im.paths[name] = path
	add(im.imports, name, str(path))
}

func (im *importer) addYAML(rel string, n *yaml.Node) error {
	data, err := encode(n)
	if err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	im.files = append(im.files, output{rel, data})
	return nil
}

// Import reads one HTML file and writes a yamldom Project (or the recoverable
// part of one) into outDir. It never overwrites an existing file.
func Import(htmlPath, outDir string) (*Result, error) {
	raw, err := os.ReadFile(htmlPath)
	if err != nil {
		return &Result{}, compiler.NewProblem("import-no-file",
			fmt.Sprintf("the HTML file `%s` cannot be read", htmlPath),
			"give the path of an .html file, then the folder to write the yamldom Project into.",
			"yamldom import page.html my-site")
	}
	im := &importer{imports: mapping(), paths: map[string]string{}}
	err = im.run(raw)
	res := &Result{Warnings: im.warnings}
	if err != nil {
		if _, isProblem := err.(*compiler.Problem); isProblem {
			return res, err
		}
		return res, compiler.NewProblem("import-failed",
			fmt.Sprintf("`%s` could not be turned into yamldom: %v", htmlPath, err),
			"the importer reads a complete HTML page. Check that the file is one, and that it opens in a browser.",
			"<!DOCTYPE html>\n<html>\n<head><title>Home</title></head>\n<body><h1>Hello</h1></body>\n</html>")
	}

	for _, f := range im.files {
		full := filepath.Join(outDir, filepath.FromSlash(f.rel))
		if _, err := os.Lstat(full); err == nil {
			return res, compiler.NewProblem("import-exists",
				fmt.Sprintf("`%s` already exists, and an import never overwrites a file", full),
				"import into a folder that is empty or does not exist yet.",
				"yamldom import "+filepath.Base(htmlPath)+" "+filepath.Base(outDir)+"-imported")
		} else if !errors.Is(err, fs.ErrNotExist) {
			return res, err
		}
	}
	for _, f := range im.files {
		full := filepath.Join(outDir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(full, f.data, 0o644); err != nil {
			return res, err
		}
		res.Written = append(res.Written, f.rel)
	}
	return res, nil
}

// parse reads HTML with scripting disabled, so that the content of <noscript>
// is parsed as Elements: the compiler would escape it if it were one raw text.
func parse(raw []byte) (*html.Node, error) {
	return html.ParseWithOptions(bytes.NewReader(raw), html.ParseOptionEnableScripting(false))
}

func (im *importer) run(raw []byte) error {
	valid := bytes.ToValidUTF8(raw, []byte("\uFFFD"))
	if !bytes.Equal(valid, raw) {
		im.warn("the file is not valid UTF-8; invalid bytes were replaced")
	}
	doc, err := parse(valid)
	if err != nil {
		return err
	}
	root := child(doc, atom.Html)
	if root == nil {
		return compiler.NewProblem("import-no-html", "the file has no `<html>` element",
			"the importer reads a whole page, not a fragment. Wrap the fragment in a page.",
			"<!DOCTYPE html>\n<html>\n<head><title>Home</title></head>\n<body>\n  …your fragment…\n</body>\n</html>")
	}
	headEl, body := child(root, atom.Head), child(root, atom.Body)
	if body == nil {
		return compiler.NewProblem("import-no-body", "the page has no `<body>`: it is a frameset, which yamldom cannot express",
			"import each framed page on its own; a frameset only arranges other pages.",
			"yamldom import content.html my-site")
	}

	head, css := im.head(root, headEl)
	var list *yaml.Node
	if hasMetadata(body) {
		unwrapImplied(body)
		list = im.uses(children(body))
		if len(im.imports.Content) > 0 {
			var assumed []string
			for i := 1; i < len(im.imports.Content); i += 2 {
				assumed = append(assumed, im.imports.Content[i].Value)
			}
			im.warn("definitions and $state cannot be recovered from HTML; assumed paths: %s", strings.Join(assumed, ", "))
		}
	} else {
		var bodyCSS []string
		if list, bodyCSS, err = im.foreign(body); err != nil {
			return err
		}
		css = append(css, bodyCSS...)
	}

	index := mapping()
	if len(im.imports.Content) > 0 {
		add(index, "$import", im.imports)
	}
	if len(head.Content) > 0 {
		add(index, "$head", head)
	}
	bodySpec, _ := im.spec("body", "body")
	if attrs, _ := im.attributes(bodySpec, body.Attr, false); len(attrs.Content) > 0 {
		add(attrs, "$content", list)
		list = attrs
	}
	add(index, "$body", list)
	if err := im.addYAML("index.yaml", index); err != nil {
		return err
	}
	if len(im.packages) > 0 {
		if err := im.addYAML("yamldom.config.yaml", im.config()); err != nil {
			return err
		}
	}
	if len(css) > 0 {
		im.files = append(im.files, output{"styles/imported.css", []byte(strings.Join(css, "\n"))})
		im.warn("<style> text was written to styles/imported.css, which is not attached to any Component")
	}
	return nil
}

func children(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}
	return out
}

func child(n *html.Node, a atom.Atom) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == a {
			return c
		}
	}
	return nil
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// textOf is the concatenated text directly inside n.
func textOf(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return b.String()
}
