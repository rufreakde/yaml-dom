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

	"github.com/rufreakde/yaml-dom/internal/cli"
	"github.com/rufreakde/yaml-dom/internal/compiler"
	"github.com/rufreakde/yaml-dom/internal/lsp"
	"github.com/rufreakde/yaml-dom/internal/skill"
	"github.com/rufreakde/yaml-dom/internal/snapshot"
	"github.com/rufreakde/yaml-dom/internal/watch"
)

const usage = cli.Usage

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
	asJSON, withStyle, install, impact, compare := false, false, false, false, false
	dir := "."
	port := 8000
	var pos []string
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--release":
			release = true
		case a == "--direct":
			direct = true
		case a == "--json":
			asJSON = true
		case a == "--style":
			withStyle = true
		case a == "--impact" || a == "--blast-radius":
			impact = true
		case a == "--compare":
			compare = true
		case a == "--install":
			install = true
		case a == "--dir" && i+1 < len(rest):
			i++
			dir = rest[i]
		case strings.HasPrefix(a, "--dir="):
			dir = strings.TrimPrefix(a, "--dir=")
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
	case "describe":
		text, data, err := compiler.DescribeWith(dir, pos, impact)
		if err != nil {
			failData(err, asJSON)
		}
		if asJSON {
			fmt.Println(compiler.JSON(data))
		} else {
			fmt.Print(text)
		}
		return
	case "create":
		if len(pos) < 2 {
			failData(compiler.NewProblem("create-what", "`create` needs a kind and a name",
				"say what to make (component, feature, page or data) and what to call it. Inputs follow as name:type.",
				"yamldom create component card title:string price:number"), asJSON)
		}
		made, err := compiler.Create(dir, pos[0], pos[1], pos[2:], withStyle)
		if err != nil {
			failData(err, asJSON)
		}
		if asJSON {
			fmt.Println(compiler.JSON(made))
			return
		}
		for _, f := range made.Written {
			fmt.Println("wrote", f)
		}
		fmt.Print("\nto use it:\n\n" + made.Next)
		return
	case "skill":
		if !install {
			fmt.Print(skill.Text)
			return
		}
		full := filepath.Join(dir, filepath.FromSlash(skill.Path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err == nil {
			err = os.WriteFile(full, []byte(skill.Text), 0o644)
			if err == nil {
				fmt.Println("wrote", skill.Path)
				// AGENTS.md is the Project's own file once it exists: it is
				// written only when there is none.
				agents := filepath.Join(dir, skill.AgentsPath)
				if _, statErr := os.Stat(agents); statErr != nil {
					if os.WriteFile(agents, []byte(skill.Agents), 0o644) == nil {
						fmt.Println("wrote", skill.AgentsPath)
					}
				} else {
					fmt.Println("kept ", skill.AgentsPath, "(it exists already)")
				}
				return
			}
		}
		failData(compiler.NewProblem("skill-write", "the skill could not be written to `"+skill.Path+"`",
			"check that the folder can be written to, or print the skill and save it yourself.",
			"yamldom skill > SKILL.md"), asJSON)
	case "preview":
		res, err = compiler.Preview(arg(0, "."))
	case "snapshot":
		report, err := snapshot.Run(snapshot.Options{Root: arg(0, "."), Compare: compare})
		if err != nil {
			failData(err, asJSON)
		}
		if asJSON {
			fmt.Println(compiler.JSON(report))
			return
		}
		ok := mark(pretty(os.Stdout), "✅ ")
		if !compare {
			fmt.Printf("%swrote %d pictures to %s/\n", ok, len(report.Written), snapshot.Dir)
			return
		}
		for _, list := range []struct {
			word  string
			files []string
		}{{"changed", report.Changed}, {"new", report.Added}, {"gone", report.Removed}} {
			for _, f := range list.files {
				fmt.Printf("%-8s %s\n", list.word, f)
			}
		}
		fmt.Printf("%s%d changed, %d new, %d gone, %d the same\n", ok, len(report.Changed), len(report.Added), len(report.Removed), report.Unchanged)
		if len(report.Changed) > 0 {
			fmt.Printf("before and after, side by side: %s/changes/\n", snapshot.Dir)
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
	// As data: one object on standard output, and the exit code says whether it worked.
	if asJSON && (cmd == "build" || cmd == "check" || cmd == "preview") {
		var problems compiler.Problems
		var written []string
		if res != nil {
			problems, written = res.Problems, res.Written
		}
		if err != nil && len(problems) == 0 {
			problems = compiler.AsProblems(err)
		}
		fmt.Println(compiler.JSON(compiler.Report(problems, written, err != nil)))
		if err != nil {
			os.Exit(1)
		}
		return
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
	if cmd == "build" || cmd == "preview" {
		done = fmt.Sprintf("built %d files", len(res.Written))
	}
	if tally := compiler.Tally(problems); tally != "" {
		done += ", " + tally
	}
	if cmd == "build" || cmd == "check" || cmd == "preview" {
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

// failData reports a failed command as data when asked for JSON, and as
// Problems otherwise.
func failData(err error, asJSON bool) {
	if !asJSON {
		failWith(err)
	}
	fmt.Println(compiler.JSON(compiler.Report(compiler.AsProblems(err), nil, true)))
	os.Exit(1)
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
