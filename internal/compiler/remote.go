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
func download(url, version string) (string, error) {
	root, err := cacheRoot()
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(url + "@" + version))
	dir := filepath.Join(root, hex.EncodeToString(key[:8]))
	if dirExists(dir) {
		return dir, nil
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
		return "", fmt.Errorf("cannot fetch %s@%s: %v\n%s", url, version, err, strings.TrimSpace(string(out)))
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
		return "", fmt.Errorf("a remote import needs a version: %s@<version>", url)
	}
	dir, err := download(url, version)
	if err != nil {
		return "", err
	}
	got, err := hashDir(dir)
	if err != nil {
		return "", err
	}
	switch {
	case pinned == got:
	case pinned != "":
		return "", fmt.Errorf("hash mismatch for %s@%s: pinned %s, downloaded %s. The source changed after it was pinned", url, version, pinned, got)
	case f.External:
		return "", fmt.Errorf("%s@%s is not pinned inside the Package; its author must pin it", url, version)
	case !p.writePins:
		return "", fmt.Errorf("%s@%s is not pinned; run `yamldom build` to add the hash", url, version)
	default:
		if err := writePin(filepath.Join(f.Base, filepath.FromSlash(f.Rel)), src, got); err != nil {
			return "", err
		}
		p.warn("%s: pinned %s@%s", f.Rel, url, version)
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
		return fmt.Errorf("cannot find the import line to pin in %s", file)
	}
	lines[src.Line-1] = strings.Replace(lines[src.Line-1], src.Value, src.Value+"#"+hash, 1)
	src.Value += "#" + hash
	return os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0o644)
}
