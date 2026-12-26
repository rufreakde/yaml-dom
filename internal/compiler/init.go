package compiler

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rufreakde/yaml-dom/internal/skill"
)

// starter is what `yamldom init` writes. Every default is spelled out here so
// that nothing about a build is hidden in the compiler.
var starter = map[string]string{
	"yamldom.config.yaml": `# Everything that affects a build is written in this Project.
depth: 10                 # deepest folder nesting; YAML_DOM_PROJ_DEPTH overrides it
stdlib:
  - html5                 # the Standard library ships with the compiler; add svg and mathml for inline SVG and MathML
names: {}                 # overrides for the camelCase to HTML name mapping
preprocess:               # file extension to command; ${in} and ${out} are filled in
  .scss: sass --no-source-map ${in} ${out}
  .ts: esbuild ${in} --outfile=${out}
`,
	"index.yaml": `$import:
  hello: components/hello.comp.yaml

$state:
  siteName: My site

$head:
  title: ${state.siteName}
  lang: en
  charset: utf-8
  meta:
    viewport: width=device-width, initial-scale=1
  tokens:
    colorText: "#1a1a1a"
    space: 1.5rem

$body:
  - hello:
      title: Hello from yamldom
`,
	"components/hello.comp.yaml": `$style: styles/hello.css
$inputs:
  title: string
$root:
  main:
    class: hello
    $content:
      - h1: ${title}
      - p: Edit index.yaml and components/hello.comp.yaml, then run yamldom build.
`,
	"styles/hello.css": `:scope { color: var(--color-text); padding: var(--space); font-family: system-ui, sans-serif; }
`,
	".gitignore": "dist/\npreviews/\nsnapshots/\n",
}

var starterFolders = []string{"specs", "components", "features", "pages", "data", "scripts", "styles", "assets"}

// Init writes a new Project into dir, or, given from (a git URL with an
// optional @version), copies that Boilerplate as the starting point.
func Init(dir, from string) (*Result, error) {
	res := &Result{}
	if _, err := os.Stat(filepath.Join(dir, "index.yaml")); err == nil {
		return res, prob("init-exists", "`%s` already has an index.yaml", dir).
			help("init never overwrites a Project. Choose a folder that has none.").
			example("yamldom init my-site")
	}
	if from != "" {
		url, version, _ := parseRemote(from)
		src, err := download(url, version, false)
		if err != nil {
			return res, err
		}
		if _, err := os.Stat(filepath.Join(src, "index.yaml")); err != nil {
			return res, prob("boilerplate-no-index", "`%s` is not a Project: it has no index.yaml", url).
				help("a Boilerplate is an ordinary Project in a git repository, with its index.yaml at the top.").
				example("yamldom init https://example.com/starter.git@v1.0.0 my-site")
		}
		if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
			return res, err
		}
		res.Written = append(res.Written, "copied "+url)
		return res, nil
	}
	for _, folder := range starterFolders {
		if err := os.MkdirAll(filepath.Join(dir, folder), 0o755); err != nil {
			return res, err
		}
	}
	for rel, content := range starter {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if _, err := os.Stat(full); err == nil {
			continue // never overwrite
		}
		if err := os.WriteFile(full, []byte(strings.ReplaceAll(content, "\r\n", "\n")), 0o644); err != nil {
			return res, err
		}
		res.Written = append(res.Written, rel)
	}
	// The skill that teaches an AI assistant to work in the Project.
	if full := filepath.Join(dir, filepath.FromSlash(skill.Path)); !exists(full) {
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(full, []byte(skill.Text), 0o644); err != nil {
			return res, err
		}
		res.Written = append(res.Written, skill.Path)
	}
	if full := filepath.Join(dir, skill.AgentsPath); !exists(full) {
		if err := os.WriteFile(full, []byte(skill.Agents), 0o644); err != nil {
			return res, err
		}
		res.Written = append(res.Written, skill.AgentsPath)
	}
	sort.Strings(res.Written)
	return res, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
