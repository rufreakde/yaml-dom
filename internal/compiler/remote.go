package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// parseRemote splits "url@version#hash". Version and hash may be empty.
func parseRemote(s string) (url, version, hash string) {
	s, hash, _ = strings.Cut(s, "#")
	scheme := strings.Index(s, "://")
	if at := strings.LastIndex(s, "@"); at > scheme+2 {
		return s[:at], s[at+1:], hash
	}
	return s, "", hash
}

// cacheRoot is where downloaded Packages are kept. YAMLDOM_CACHE overrides it.
func cacheRoot() (string, error) {
	if dir := os.Getenv("YAMLDOM_CACHE"); dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "yamldom", "packages"), nil
}

// download returns the folder holding url at version, cloning it on first use.
// A remote Package is a git repository; the version is a tag or branch.
func download(url, version string, offline bool) (string, error) {
	root, err := cacheRoot()
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(url + "@" + version))
	dir := filepath.Join(root, hex.EncodeToString(key[:8]))
	if dirExists(dir) {
		return dir, nil
	}
	if offline {
		return "", prob("not-downloaded", "`%s@%s` is not downloaded yet", url, version).label("not on this computer yet").
			help("an editor never goes online for you. Build the Project once; after that the Package is kept on this computer.").
			example("yamldom build")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(root, "clone")
	if err != nil {
		return "", err
	}
	args := []string{"-c", "core.autocrlf=false", "clone", "--quiet", "--depth", "1"}
	if version != "" {
		args = append(args, "--branch", version)
	}
	if out, err := exec.Command("git", append(args, url, tmp)...).CombinedOutput(); err != nil {
		os.RemoveAll(tmp)
		return "", prob("fetch-failed", "cannot download `%s@%s`", url, version).label("download failed").output(string(out)).
			help("a remote Package is fetched with git. Check the address, that the version is a tag or branch that exists, that git is installed and that you are online.").
			example("git ls-remote --tags %s", url)
	}
	if err := os.RemoveAll(filepath.Join(tmp, ".git")); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dir); err != nil {
		return "", err
	}
	return dir, nil
}

// hashDir is the content hash of a Package: every file's path and bytes, in
// path order. It covers the Package's own pinned $import lines, so one hash
// fixes the whole tree beneath it.
func hashDir(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		rel, _ := filepath.Rel(dir, p)
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(raw))
		h.Write(raw)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// fetch resolves a remote import to a local folder and enforces its Pin: a
// version is required; a missing hash is added by a build (never inside a
// Package, never by a check); a hash that does not match is always an error.
func (p *Project) fetch(f *File, src *yaml.Node) (string, error) {
	url, version, pinned := parseRemote(src.Value)
	if version == "" {
		return "", prob("remote-no-version", "a remote import needs a version").label("no @version").
			help("the version, a tag or branch after an `@`, is what makes a build repeatable.").
			example("ui: %s@v1.0.0", url)
	}
	dir, err := download(url, version, p.offline)
	if err != nil {
		return "", err
	}
	got, err := hashDir(dir)
	if err != nil {
		return "", err
	}
	short := func(h string) string {
		if len(h) > 12 {
			return h[:12] + "…"
		}
		return h
	}
	switch {
	case pinned == got:
	case pinned != "":
		return "", prob("pin-mismatch", "`%s@%s` no longer matches its Pin", url, version).label("pinned to other content").
			help("what was downloaded (%s) is not what was pinned (%s): the source changed after you pinned it. If you trust the change, remove the `#…` part and build once to pin the new content.", short(got), short(pinned)).
			example("ui: %s@%s", url, version)
	case f.External:
		return "", prob("pin-missing-in-package", "`%s@%s` is not pinned inside the Package", url, version).label("no #hash").
			help("yamldom never edits a Package you import. Its author has to pin this line: building the Package once adds the hash.").
			example("ui: %s@%s#%s", url, version, got)
	case !p.writePins:
		return "", prob("pin-missing", "`%s@%s` is not pinned yet", url, version).label("no #hash").
			help("a check never changes your files. Build once: that writes the hash onto this line, and from then on the content cannot change unnoticed.").
			example("yamldom build")
	default:
		if err := writePin(f.Path, src, got); err != nil {
			return "", err
		}
		f.lines = nil
		if raw, err := os.ReadFile(f.Path); err == nil {
			f.lines = strings.Split(string(raw), "\n")
		}
		p.report(f.prob(src, "pinned", "pinned `%s@%s`", url, version).warning().label("hash added").
			help("the build wrote the content hash onto this line. Commit the change, so everyone builds exactly this content.").
			example("git add %s", f.Rel))
	}
	return dir, nil
}

// writePin appends #hash to one import line and changes nothing else in the file.
func writePin(file string, src *yaml.Node, hash string) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	if src.Line < 1 || src.Line > len(lines) || !strings.Contains(lines[src.Line-1], src.Value) {
		return prob("pin-write", "cannot add the Pin to this import").label("line not found as written").
			help("write the import on a single line, the address directly after the name, so the hash can be added to it.").
			example("ui: https://example.com/ui-kit.git@v1.0.0")
	}
	lines[src.Line-1] = strings.Replace(lines[src.Line-1], src.Value, src.Value+"#"+hash, 1)
	src.Value += "#" + hash
	return os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0o644)
}
