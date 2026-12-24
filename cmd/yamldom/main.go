// Command yamldom is the yamldom compiler.
package main

import (
	"fmt"
	"os"

	"yamldom/internal/compiler"
)

const usage = `usage:
  yamldom init [dir]              write a new Project
  yamldom init <git-url[@version]> [dir]   copy a Boilerplate
  yamldom build [--release] [dir] yamldom to html5, into dist/
  yamldom check [dir]             validate without writing anything
  yamldom import <file.html> [dir]  html5 to yamldom`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail(2, usage)
	}
	cmd, rest := args[0], args[1:]
	release := false
	var pos []string
	for _, a := range rest {
		if a == "--release" {
			release = true
		} else {
			pos = append(pos, a)
		}
	}
	arg := func(i int, def string) string {
		if i < len(pos) {
			return pos[i]
		}
		return def
	}

	var res *compiler.Result
	var err error
	switch cmd {
	case "build":
		res, err = compiler.Build(arg(0, "."), release)
	case "check":
		res, err = compiler.Check(arg(0, "."))
	case "init":
		if isURL(arg(0, "")) {
			res, err = compiler.Init(arg(1, "."), pos[0])
		} else {
			res, err = compiler.Init(arg(0, "."), "")
		}
	case "import":
		if len(pos) == 0 {
			fail(2, usage)
		}
		res, err = runImport(pos[0], arg(1, "."))
	default:
		fail(2, usage)
	}
	if res != nil {
		for _, w := range res.Warnings {
			fmt.Fprintln(os.Stderr, "warning:", w)
		}
	}
	if err != nil {
		fail(1, "error: "+err.Error())
	}
	for _, f := range res.Written {
		fmt.Println("wrote", f)
	}
	if cmd == "check" {
		fmt.Println("ok")
	}
}

func isURL(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i:i+3] == "://" {
			return true
		}
	}
	return false
}

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(code)
}
