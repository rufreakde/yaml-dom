package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func wantErr(t *testing.T, err error, want string) {
	t.Helper()
	// Every Problem says how to fix it.
	if err != nil && !strings.Contains(err.Error(), "help: ") {
		t.Errorf("the error carries no help:\n%v", err)
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want error containing %q, got %v", want, err)
	}
}

func hasWarning(res *Result, part string) bool {
	for _, w := range res.Warnings {
		if strings.Contains(w, part) {
			return true
		}
	}
	return false
}

var uikit = map[string]string{
	"exports.yaml":                "$export:\n  button: components/button.comp.yaml\n  plans: features/plans.feature.yaml\n  prices: data/prices.data.yaml\n",
	"components/button.comp.yaml": "$inputs:\n  label: string\n$root:\n  button:\n    type: button\n    $content:\n      - ${label}\n",
	"components/secret.comp.yaml": "$inputs:\n  name: string\n$root:\n  li: ${name}\n",
	"components/list.comp.yaml":   "$root:\n  ul:\n    - $slot: items\n",
	"data/prices.data.yaml":       "- Free\n- Pro\n",
	// Paths inside a Package resolve from the Package root.
	"features/plans.feature.yaml": `$import:
  list: components/list.comp.yaml
  secret: components/secret.comp.yaml
$inputs:
  names: list
$content:
  - list:
      $slots:
        items:
          - $each: n in ${names}
            $content:
              - secret: { name: "${n}" }
`,
}

func withPackage(pkg, site map[string]string) map[string]string {
	files := map[string]string{}
	for k, v := range pkg {
		files["uikit/"+k] = v
	}
	for k, v := range site {
		files["site/"+k] = v
	}
	return files
}

func TestLocalPackage(t *testing.T) {
	index := func(body string) map[string]string {
		return map[string]string{"index.yaml": "$import:\n  ui: ../uikit\n$state: { brand: X }\n$body:\n" + body}
	}
	dir := project(t, withPackage(uikit, index("  - ui.button: { label: Buy }\n  - ui.plans:\n      names: ${ui.prices}\n")))
	if _, err := Build(filepath.Join(dir, "site"), true); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "site", "dist", "index.html"))
	wantContains(t, string(raw),
		`<button id="index-button-1" type="button" data-yd="button">Buy</button>`,
		`<li id="index-plans-secret-1" data-yd="secret">Free</li>`, `>Pro</li></ul>`)

	_, err := Build(filepath.Join(project(t, withPackage(uikit, index("  - ui.secret: { name: A }\n"))), "site"), false)
	wantErr(t, err, "does not offer a Component or Feature named `secret`")

	leaky := map[string]string{}
	for k, v := range uikit {
		leaky[k] = v
	}
	leaky["components/button.comp.yaml"] = "$root:\n  button: ${state.brand}\n"
	_, err = Build(filepath.Join(project(t, withPackage(leaky, index("  - ui.button: {}\n"))), "site"), false)
	wantErr(t, err, "a Package cannot read State")

	leaky["components/button.comp.yaml"] = uikit["components/button.comp.yaml"]
	leaky["exports.yaml"] = uikit["exports.yaml"] + "$import:\n  x: components/list.comp.yaml\n"
	_, err = Build(filepath.Join(project(t, withPackage(leaky, index("  - ui.button: { label: A }\n"))), "site"), false)
	wantErr(t, err, "may contain only `$export`")
}

func TestRemotePackageIsPinned(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("YAMLDOM_CACHE", t.TempDir())
	repo := project(t, uikit)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "core.autocrlf=false"}, args...)...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "--quiet")
	git("add", ".")
	git("commit", "--quiet", "-m", "v1")
	git("tag", "v1.0.0")
	url := "file:///" + strings.TrimPrefix(filepath.ToSlash(repo), "/")

	index := "# my site\n$import:\n  ui: " + url + "@v1.0.0   # the kit\n$body:\n  - ui.button: { label: Buy }\n"
	dir := project(t, map[string]string{"index.yaml": index})
	indexPath := filepath.Join(dir, "index.yaml")

	_, err := Check(dir)
	wantErr(t, err, "is not pinned")
	if raw, _ := os.ReadFile(indexPath); string(raw) != index {
		t.Fatal("check must not write to the Project")
	}

	if _, err := Build(dir, false); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(indexPath)
	pinned := regexp.MustCompile(`@v1\.0\.0#[0-9a-f]{64}   # the kit\n`)
	if !pinned.Match(raw) || !strings.HasPrefix(string(raw), "# my site\n$import:\n  ui: "+url) || !strings.HasSuffix(string(raw), "$body:\n  - ui.button: { label: Buy }\n") {
		t.Fatalf("the build should append the hash to the import line and change nothing else:\n%s", raw)
	}
	if _, err := Check(dir); err != nil {
		t.Fatalf("a pinned Project should check clean: %v", err)
	}

	tampered := regexp.MustCompile(`#[0-9a-f]{4}`).ReplaceAllString(string(raw), "#0000")
	os.WriteFile(indexPath, []byte(tampered), 0o644)
	_, err = Build(dir, false)
	wantErr(t, err, "no longer matches its Pin")
	if after, _ := os.ReadFile(indexPath); string(after) != tampered {
		t.Fatal("a mismatching hash must never be rewritten")
	}

	os.WriteFile(indexPath, []byte(strings.Replace(index, "@v1.0.0", "", 1)), 0o644)
	_, err = Build(dir, false)
	wantErr(t, err, "needs a version")
}

const tinyComp = "$root:\n  div: x\n"
const tinyIndex = "$import:\n  c: components/c.comp.yaml\n$body:\n  - c: {}\n"

func TestFolderCheck(t *testing.T) {
	base := map[string]string{"index.yaml": tinyIndex, "components/c.comp.yaml": tinyComp}
	with := func(extra map[string]string) string {
		files := map[string]string{}
		for k, v := range base {
			files[k] = v
		}
		for k, v := range extra {
			files[k] = v
		}
		return project(t, files)
	}

	_, err := Build(with(map[string]string{"pages/sub/index.yaml": tinyIndex}), false)
	wantErr(t, err, "a Project has exactly one")

	_, err = Build(with(map[string]string{"features/stray.comp.yaml": tinyComp}), false)
	wantErr(t, err, "those live in `components/`")

	deep := with(map[string]string{"components/a/b/c/d.comp.yaml": tinyComp, "yamldom.config.yaml": "depth: 3\n"})
	_, err = Build(deep, false)
	wantErr(t, err, "the limit is 3")
	t.Setenv("YAML_DOM_PROJ_DEPTH", "4")
	res, err := Build(deep, false)
	if err != nil {
		t.Fatalf("YAML_DOM_PROJ_DEPTH should override the config: %v", err)
	}
	if !hasWarning(res, "`components/a/b/c/d.comp.yaml` is not used") {
		t.Errorf("want an unused-file warning, got %v", res.Warnings)
	}
	t.Setenv("YAML_DOM_PROJ_DEPTH", "")

	res, err = Build(with(map[string]string{"styles/_partial.scss": "x", "scripts/helper.ts": "x", "assets/a.txt": "x"}), false)
	if err != nil || len(res.Warnings) != 0 {
		t.Errorf("files in styles, scripts and assets are never warned about: %v %v", err, res.Warnings)
	}
}

func TestInitWritesABuildableProject(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, ""); err != nil {
		t.Fatal(err)
	}
	res, err := Build(dir, false)
	if err != nil {
		t.Fatalf("a fresh Project should build: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("a fresh Project should build without warnings: %v", res.Warnings)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "dist", "index.html"))
	wantContains(t, string(html), `<title>My site</title>`, `<h1>Hello from yamldom</h1>`, `--color-text:#1a1a1a`)
	_, err = Init(dir, "")
	wantErr(t, err, "already has an index.yaml")
}
