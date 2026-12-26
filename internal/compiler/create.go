package compiler

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Created is what `yamldom create` wrote, and the lines that put it to use.
type Created struct {
	Written []string `json:"written"`
	// Next is what to add to the file that will use the new one.
	Next string `json:"next"`
}

var nameRe = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)

var createKinds = []string{"component", "feature", "page", "data"}

// Create writes a new file of the given kind into the Project in root, in the
// folder that kind belongs in. inputs are "name:type" words. It never
// overwrites a file.
func Create(root, kind, name string, inputs []string, withStyle bool) (*Created, error) {
	if _, err := os.Stat(filepath.Join(root, "index.yaml")); err != nil {
		return nil, prob("no-index", "`%s` is not a Project: it has no index.yaml", filepath.Base(absOr(root))).
			help("`create` adds a file to an existing Project. Run it inside one, or make one first.").example("yamldom init my-site")
	}
	folder, suffix := "", ""
	switch kind {
	case "component":
		folder, suffix = "components", ".comp.yaml"
	case "feature":
		folder, suffix = "features", ".feature.yaml"
	case "page":
		folder, suffix = "pages", ".page.yaml"
	case "data":
		folder, suffix = "data", ".data.yaml"
	default:
		pr := prob("create-kind", "`%s` is not something `create` can make", kind).
			help("it makes %s.", nameList(kind, createKinds)).suggest(kind, createKinds, "yamldom create %s card")
		if pr.HasReplace {
			pr.example("yamldom create %s %s", pr.Replace, name)
			pr.HasReplace, pr.Replace = false, ""
		}
		return nil, pr
	}
	// A name may carry subfolders: cards/productCard.
	sub, base := path.Split(filepath.ToSlash(name))
	if !nameRe.MatchString(base) {
		return nil, prob("create-name", "`%s` cannot be used as a name", base).
			help("a name is written in camelCase: it starts with a small letter and has only letters and digits.").
			example("yamldom create %s %s", kind, camel(strings.ToLower(base[:min(1, len(base))])+base[min(1, len(base)):]))
	}
	var decls []InputDecl
	for _, word := range inputs {
		in, typ, ok := strings.Cut(word, ":")
		valid := false
		for _, t := range inputTypes {
			valid = valid || t == typ
		}
		if !ok || !nameRe.MatchString(in) || !valid {
			return nil, prob("create-input", "`%s` is not an Input written as name:type", word).
				help("each Input is a camelCase name, a colon and one of %s.", nameList(typ, inputTypes)).
				example("yamldom create %s %s title:string price:number", kind, name)
		}
		decls = append(decls, InputDecl{Name: in, Type: typ})
	}
	if kind != "component" && kind != "feature" && len(decls) > 0 {
		return nil, prob("create-input", "a %s file takes no Inputs", kind).
			help("only a Component and a Feature are given Inputs by what uses them.").example("yamldom create %s %s", kind, name)
	}

	rel := path.Join(folder, sub, base+suffix)
	full := filepath.Join(root, filepath.FromSlash(rel))
	if _, err := os.Stat(full); err == nil {
		return nil, prob("create-exists", "`%s` already exists", rel).
			help("`create` never overwrites a file. Choose another name, or edit the file that is there.").
			example("yamldom describe %s", base)
	}

	var sb strings.Builder
	created := &Created{}
	inputsBlock := func() {
		if len(decls) == 0 {
			return
		}
		sb.WriteString("$inputs:\n")
		for _, d := range decls {
			fmt.Fprintf(&sb, "  %s: %s\n", d.Name, d.Type)
		}
	}
	useLines := func() string {
		var use strings.Builder
		fmt.Fprintf(&use, "$import:\n  %s: %s\n$body:\n  - %s:\n", base, rel, base)
		for _, d := range decls {
			fmt.Fprintf(&use, "      %s: %s\n", d.Name, literal(d.Type))
		}
		return use.String()
	}
	switch kind {
	case "component":
		if withStyle {
			style := path.Join("styles", sub, base+".css")
			fmt.Fprintf(&sb, "$style: %s\n", style)
			styleFull := filepath.Join(root, filepath.FromSlash(style))
			if _, err := os.Stat(styleFull); err != nil {
				if err := writeNew(styleFull, ":scope {\n}\n"); err != nil {
					return nil, err
				}
				created.Written = append(created.Written, style)
			}
		}
		inputsBlock()
		fmt.Fprintf(&sb, "$root:\n  section:\n    class: %s\n    $content:\n", base)
		shown := false
		for _, d := range decls {
			if d.Type == "string" || d.Type == "number" {
				tag := "p"
				if !shown {
					tag = "h2"
				}
				fmt.Fprintf(&sb, "      - %s: ${%s}\n", tag, d.Name)
				shown = true
			}
		}
		if !shown {
			fmt.Fprintf(&sb, "      - p: %s\n", base)
		}
		created.Next = useLines()
	case "feature":
		inputsBlock()
		sb.WriteString("$content:\n  - $slot: content\n")
		created.Next = useLines() + "      $slots:\n        content: []\n"
	case "page":
		fmt.Fprintf(&sb, "$head:\n  title: %s\n$body: []\n", strings.ToUpper(base[:1])+base[1:])
		created.Next = fmt.Sprintf("# written to /%s/ ; add what the page shows under $body\n", base)
	case "data":
		sb.WriteString("- id: first\n  name: First item\n- id: second\n  name: Second item\n")
		created.Next = fmt.Sprintf("$import:\n  %s: %s\n$body:\n  - $each: item in ${%s}\n    $key: item.id\n    $content: []\n", base, rel, base)
	}
	if err := writeNew(full, sb.String()); err != nil {
		return nil, err
	}
	created.Written = append([]string{rel}, created.Written...)
	return created, nil
}

func absOr(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

func writeNew(full, text string) error {
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(text), 0o644)
}
