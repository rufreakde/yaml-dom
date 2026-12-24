// Command yamldom is the yamldom compiler.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/rufreakde/yaml-dom/internal/compiler"
	"github.com/rufreakde/yaml-dom/internal/lsp"
	"github.com/rufreakde/yaml-dom/internal/watch"
)

const usage = `usage:
  yamldom init [dir]                        write a new Project
  yamldom init <git-url[@version]> [dir]    copy a Boilerplate
  yamldom build [--release] [dir]           yamldom to html5, into dist/
  yamldom watch [--port N] [--direct] [dir ...]
                                            serve the site and rebuild on every change;
                                            --direct serves without writing dist/;
                                            several Projects get one port each, counting
                                            up from N. A folder stands for the Projects
                                            directly inside it; dir/... for all below it
  yamldom check [dir]                       validate without writing anything
  yamldom import <file.html> [dir]          html5 to yamldom
  yamldom lsp                               serve an editor: Problems as you type,
                                            completion, hover, go to definition
  yamldom version                           print the version`

// version is set by the release build. Otherwise it comes from the module
// version that `go install …@version` records, or is "dev".
var version = ""

func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail(2, usage)
	}
	cmd, rest := args[0], args[1:]
	release, direct := false, false
	port := 8000
	var pos []string
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--release":
			release = true
		case a == "--direct":
			direct = true
		case a == "--port" && i+1 < len(rest):
			i++
			port = parsePort(rest[i])
		case strings.HasPrefix(a, "--port="):
			port = parsePort(strings.TrimPrefix(a, "--port="))
		case strings.HasPrefix(a, "--"):
			fail(2, "unknown option "+a+"\n"+usage)
		default:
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
	case "version":
		fmt.Println("yamldom", versionString())
		return
	case "lsp":
		// An editor starts this and talks to it over standard input and output.
		if err := lsp.Serve(os.Stdin, os.Stdout); err != nil {
			fail(1, "yamldom lsp: "+err.Error())
		}
		return
	case "build":
		res, err = compiler.Build(arg(0, "."), release)
	case "check":
		res, err = compiler.Check(arg(0, "."))
	case "watch":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		if len(pos) == 0 {
			pos = []string{"."}
		}
		var roots []string
		listed := map[string]bool{}
		for _, dir := range pos {
			found, err := watch.Projects(dir)
			if err != nil {
				failWith(err)
			}
			for _, r := range found { // a Project named twice is watched once
				if abs, err := filepath.Abs(r); err == nil && !listed[abs] {
					listed[abs] = true
					roots = append(roots, r)
				}
			}
		}
		opt := watch.Options{Port: port, Out: os.Stdout, Direct: direct, Colour: pretty(os.Stdout)}
		if len(roots) == 1 {
			err = watch.Run(ctx, roots[0], opt)
		} else {
			err = watch.RunAll(ctx, roots, opt)
		}
		if err != nil {
			failWith(err)
		}
		return
	case "init":
		if strings.Contains(arg(0, ""), "://") {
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
	// Problems go to the error stream: warnings always, errors when the run failed.
	colour := pretty(os.Stderr)
	var problems compiler.Problems
	if res != nil {
		problems = res.Problems
		if len(problems) == 0 { // the importer reports its warnings as plain lines
			for _, w := range res.Warnings {
				fmt.Fprintln(os.Stderr, "warning:", w)
			}
		}
	}
	if err != nil && len(problems) == 0 {
		problems = compiler.AsProblems(err)
	}
	if len(problems) > 0 {
		fmt.Fprintln(os.Stderr, compiler.Render(problems, colour))
		fmt.Fprintln(os.Stderr)
	}
	if err != nil {
		fail(1, mark(colour, "❌ ")+compiler.Tally(problems))
	}
	for _, f := range res.Written {
		fmt.Println("wrote", f)
	}
	done := "ok"
	if cmd == "build" {
		done = fmt.Sprintf("built %d files", len(res.Written))
	}
	if tally := compiler.Tally(problems); tally != "" {
		done += ", " + tally
	}
	if cmd == "build" || cmd == "check" {
		fmt.Println(mark(pretty(os.Stdout), "✅ ") + done)
	}
}

// pretty reports whether colour and emojis suit the stream: it is a terminal,
// and NO_COLOR is not set.
func pretty(f *os.File) bool {
	return os.Getenv("NO_COLOR") == "" && enableColour(f)
}

// mark returns the emoji of a status line, or nothing in plain output.
func mark(on bool, emoji string) string {
	if on {
		return emoji
	}
	return ""
}

// failWith prints the Problems behind an error and exits.
func failWith(err error) {
	problems := compiler.AsProblems(err)
	colour := pretty(os.Stderr)
	fmt.Fprintln(os.Stderr, compiler.Render(problems, colour))
	fmt.Fprintln(os.Stderr)
	fail(1, mark(colour, "❌ ")+compiler.Tally(problems))
}

func parsePort(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 65535 {
		fail(2, "--port needs a number between 0 and 65535")
	}
	return n
}

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(code)
}
