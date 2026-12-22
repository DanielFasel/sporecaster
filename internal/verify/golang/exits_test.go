package golang

// feature: verify-project — with terminates_at, the standard library's exits
// the reference lists fail outside the package it names; panics do not.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

func TestProcessExitDrift(t *testing.T) {
	cases := []struct {
		name  string
		code  func(t *testing.T, root string)
		spore func(t *testing.T, s *spore.Spore)
		issue string
	}{
		{
			name: "log.Fatalf",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "\"fmt\"", "\"fmt\"\n\t\"log\"")
				edit(t, root, "internal/parse/parse.go", "\tfields := strings.Fields(s)", "\tif s == \"\" {\n\t\tlog.Fatalf(\"empty\")\n\t}\n\tfields := strings.Fields(s)")
			},
			issue: "parse — no process exit: parse.go:20: calls log.Fatalf",
		},
		{
			name: "log under another import name",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "\"fmt\"", "\"fmt\"\n\tlg \"log\"")
				appendTo(t, root, "internal/parse/parse.go", "\nfunc quit() { lg.Fatalln(\"x\") }\n")
			},
			issue: "calls log.Fatalln",
		},
		{
			name: "a Logger's Fatal",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\"bufio\"", "\"bufio\"\n\t\"log\"")
				appendTo(t, root, "internal/history/history.go", "\nfunc die(err error) { log.New(os.Stderr, \"\", 0).Fatal(err) }\n")
			},
			issue: "calls (*log.Logger).Fatal",
		},
		{
			name: "log.Default().Fatalf",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\"bufio\"", "\"bufio\"\n\t\"log\"")
				appendTo(t, root, "internal/history/history.go", "\nfunc die(err error) { log.Default().Fatalf(\"%v\", err) }\n")
			},
			issue: "calls (*log.Logger).Fatalf",
		},
		{
			name: "a promoted Fatalln",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\"bufio\"", "\"bufio\"\n\t\"log\"")
				appendTo(t, root, "internal/history/history.go", "\ntype quitter struct{ *log.Logger }\n\nfunc (q quitter) stop() { q.Fatalln(\"stop\") }\n")
			},
			issue: "calls (*log.Logger).Fatalln",
		},
		{
			name: "log.Fatal as a value",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "\"errors\"", "\"errors\"\n\t\"log\"")
				appendTo(t, root, "internal/eval/eval.go", "\nvar die = log.Fatal\n")
			},
			issue: "calls log.Fatal",
		},
		{
			name: "syscall.Exit",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "\"errors\"", "\"errors\"\n\t\"syscall\"")
				appendTo(t, root, "internal/eval/eval.go", "\nfunc quit() { syscall.Exit(1) }\n")
			},
			issue: "calls syscall.Exit",
		},
		{
			name: "flag.Parse",
			code: func(t *testing.T, root string) {
				edit(t, root, "web/web.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"")
				appendTo(t, root, "web/web.go", "\nfunc Flags() { flag.Parse() }\n")
			},
			issue: "calls flag.Parse, which ends the process on a bad flag",
		},
		{
			name: "the default flag set's Parse",
			code: func(t *testing.T, root string) {
				edit(t, root, "web/web.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"")
				appendTo(t, root, "web/web.go", "\nfunc Flags(args []string) error { return flag.CommandLine.Parse(args) }\n")
			},
			issue: "calls flag.CommandLine.Parse, which ends the process on a bad flag",
		},
		{
			name: "a package named after main, not declared as an entry",
			code: func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool/main", Kind: "internal", GoPath: "cmd/calctool"})
			},
			issue: "calctool/main — no process exit: main.go:11: calls os.Exit",
		},
		{
			name: "a flag set that exits",
			code: func(t *testing.T, root string) {
				edit(t, root, "web/web.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"")
				appendTo(t, root, "web/web.go", "\nfunc flags(args []string) error {\n\tfs := flag.NewFlagSet(\"web\", flag.ExitOnError)\n\treturn fs.Parse(args)\n}\n")
			},
			issue: "uses flag.ExitOnError",
		},
		{
			name: "ExitOnError through a variable",
			code: func(t *testing.T, root string) {
				edit(t, root, "web/web.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"")
				appendTo(t, root, "web/web.go", "\nvar mode = flag.ExitOnError\n\nfunc flags(args []string) error {\n\treturn flag.NewFlagSet(\"web\", mode).Parse(args)\n}\n")
			},
			issue: "uses flag.ExitOnError",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, s := fixture(t)
			tc.code(t, root)
			if tc.spore != nil {
				tc.spore(t, s)
			}
			wantIssue(t, (Checker{}).Run(s, root), 2, tc.issue)
		})
	}
}

// The reference says which calls end the process; it must list every one
// the check knows.
func TestReferenceNamesEveryProcessExit(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "reference", "golang.md"))
	if err != nil {
		t.Fatal(err)
	}
	ref := string(data)
	for name := range processExits {
		short := strings.TrimPrefix(strings.TrimPrefix(name, "(*log.Logger)."), "log.")
		if !strings.Contains(ref, "`"+name+"`") && !strings.Contains(ref, "`"+short+"`") && !strings.Contains(ref, "`log."+short+"`") {
			t.Errorf("assets/reference/golang.md does not name %s", name)
		}
	}
	for _, want := range []string{"`flag.ExitOnError`", "`*log.Logger`"} {
		if !strings.Contains(ref, want) {
			t.Errorf("assets/reference/golang.md does not name %s", want)
		}
	}
}

// A library has no entry package. terminates_at: main then means that no
// package may end the process: every package is checked, and naming no
// package is not itself a failure.
func TestLibraryWithTerminatesAtMain(t *testing.T) {
	library := func(t *testing.T, subBody string) (string, *spore.Spore) {
		root := t.TempDir()
		write(t, root, "go.mod", "module example.com/lib\n\ngo 1.22\n")
		write(t, root, "spore.md", "# lib\n\n## Features\n")
		write(t, root, "lib.go", "// Package lib is a library.\npackage lib\n\n// Answer is the answer.\nfunc Answer() int { return 42 }\n")
		write(t, root, "sub/sub.go", "// Package sub helps lib.\npackage sub\n\n"+subBody)
		return root, &spore.Spore{
			App: "lib", Language: "golang",
			ErrorHandling: spore.ErrorHandling{TerminatesAt: "main"},
			Packages: []spore.Package{
				{Name: "lib", Kind: "internal", GoPath: "."},
				{Name: "sub", Kind: "internal"},
			},
		}
	}

	root, s := library(t, "// Help helps.\nfunc Help() {}\n")
	for _, r := range (Checker{}).Run(s, root) {
		if !r.OK {
			t.Errorf("clean library: zoom %d %s: %v", r.Zoom, r.Label, r.Issues)
		}
	}

	root, s = library(t, "import \"log\"\n\n// Help gives up.\nfunc Help() { log.Fatal(\"no\") }\n")
	wantIssue(t, (Checker{}).Run(s, root), 2, "sub — no process exit: sub.go:7: calls log.Fatal")
}

func TestProcessExitAccepts(t *testing.T) {
	cases := []struct {
		name  string
		code  func(t *testing.T, root string)
		spore func(t *testing.T, s *spore.Spore)
	}{
		{
			name: "every exit inside terminates_at",
			code: func(t *testing.T, root string) {
				edit(t, root, "cmd/calc/main.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"\n\t\"log\"\n\t\"syscall\"")
				appendTo(t, root, "cmd/calc/main.go", "\nfunc fail(err error) {\n\tflag.NewFlagSet(\"calc\", flag.ExitOnError)\n\tflag.Parse()\n\tlog.New(os.Stderr, \"\", 0).Fatal(err)\n\tsyscall.Exit(1)\n\tlog.Fatal(err)\n}\n")
			},
		},
		{
			name: "a flag set that returns its errors",
			code: func(t *testing.T, root string) {
				edit(t, root, "web/web.go", "\"fmt\"", "\"flag\"\n\t\"fmt\"")
				appendTo(t, root, "web/web.go", "\nfunc flags(args []string) error {\n\tfs := flag.NewFlagSet(\"web\", flag.ContinueOnError)\n\treturn fs.Parse(args)\n}\n")
			},
		},
		{
			name: "panics, log.Panic and Must functions",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "\"errors\"", "\"errors\"\n\t\"log\"\n\t\"regexp\"")
				appendTo(t, root, "internal/eval/eval.go", "\nvar digits = regexp.MustCompile(`[0-9]+`)\n\nfunc mustNot(err error) {\n\tif err != nil {\n\t\tlog.Panicf(\"%v\", err)\n\t}\n\tpanic(\"unreachable\")\n}\n")
			},
		},
		{
			name: "other log and os functions",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\"bufio\"", "\"bufio\"\n\t\"log\"")
				appendTo(t, root, "internal/history/history.go", "\nfunc note(err error) {\n\tlog.Printf(\"%v\", err)\n\tlog.New(os.Stderr, \"\", 0).Println(err)\n\t_ = os.Getenv(\"HOME\")\n}\n")
			},
		},
		{
			name: "no terminates_at, no exit check",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "\"errors\"", "\"errors\"\n\t\"log\"")
				appendTo(t, root, "internal/eval/eval.go", "\nfunc die(err error) { log.Fatal(err) }\n")
			},
			spore: func(t *testing.T, s *spore.Spore) { s.ErrorHandling.TerminatesAt = "" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, s := fixture(t)
			if tc.code != nil {
				tc.code(t, root)
			}
			if tc.spore != nil {
				tc.spore(t, s)
			}
			for _, r := range (Checker{}).Run(s, root) {
				if !r.OK {
					t.Errorf("zoom %d %s: %v", r.Zoom, r.Label, r.Issues)
				}
			}
		})
	}
}
