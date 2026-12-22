package golang

// feature: verify-project — the zoom 1–3 acceptance criteria in spore.md.
//
// testdata/calc is a small project whose code matches its spore.yaml. Each
// case copies it, breaks one thing in the code or in the spore, and expects
// verify to report it at the right zoom level.

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/loader"
	"github.com/DanielFasel/sporecaster/internal/spore"
)

func TestFixturePasses(t *testing.T) {
	root, s := fixture(t)
	for _, r := range (Checker{}).Run(s, root) {
		if !r.OK {
			t.Errorf("zoom %d %s: %v", r.Zoom, r.Label, r.Issues)
		}
	}
}

// A feature no test names, and a test naming a feature spore.md does not
// have, both fail zoom 2.
func TestFeaturesNeedTheirTests(t *testing.T) {
	root, s := fixture(t)
	edit(t, root, "cmd/calc/main_test.go", "// feature: evaluate, serve", "// feature: evaluate, history")
	results := (Checker{}).Run(s, root)
	wantIssue(t, results, 2, "serve: no test names this feature — add a `// feature: serve` comment to the tests that check it")
	wantIssue(t, results, 2, "cmd/calc/main_test.go:3: names feature \"history\", which spore.md does not have")
}

// Describe heads each level in the report, so it must describe exactly the
// levels Run reports at.
func TestDescribesTheLevelsItReports(t *testing.T) {
	root, s := fixture(t)
	reported := map[int]bool{}
	for _, r := range (Checker{}).Run(s, root) {
		reported[r.Zoom] = true
	}
	for zoom := 0; zoom <= 4; zoom++ {
		if described := (Checker{}).Describe(zoom) != ""; described != reported[zoom] {
			t.Errorf("zoom %d: described %v, reported %v", zoom, described, reported[zoom])
		}
	}
}

func TestReportsDrift(t *testing.T) {
	cases := []struct {
		name  string
		code  func(t *testing.T, root string)
		spore func(t *testing.T, s *spore.Spore)
		zoom  int
		issue string
	}{
		// Zoom 1 — skeleton
		{
			name:  "package directory missing",
			code:  func(t *testing.T, root string) { remove(t, root, "internal/eval") },
			zoom:  1,
			issue: "directory not found",
		},
		{
			name:  "declared file missing",
			spore: func(t *testing.T, s *spore.Spore) { pkg(t, s, "parse").Files[0].Name = "parser.go" },
			zoom:  1,
			issue: "missing file: parser.go",
		},
		{
			name: "package not in the spore",
			code: func(t *testing.T, root string) {
				write(t, root, "internal/sneaky/sneaky.go", "package sneaky\n\nfunc Do() {}\n")
			},
			zoom:  1,
			issue: "internal/sneaky (package sneaky) is not declared",
		},
		{
			name: "import of a package not in the spore",
			code: func(t *testing.T, root string) {
				write(t, root, "internal/sneaky/sneaky.go", "package sneaky\n\nfunc Do() {}\n")
				edit(t, root, "internal/eval/eval.go", "\"fmt\"\n", "\"fmt\"\n\n\t\"example.com/calc/internal/sneaky\"\n")
				edit(t, root, "internal/eval/eval.go", "\treturn eval(e, 0)\n", "\tsneaky.Do()\n\treturn eval(e, 0)\n")
			},
			zoom:  2,
			issue: "eval — import graph: imports internal/sneaky, a package spore.yaml does not declare",
		},
		{
			name: "package declaration differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "package parse", "package parser")
			},
			zoom:  1,
			issue: "package parser, want parse",
		},
		{
			name:  "entry package that is not main",
			code:  func(t *testing.T, root string) { edit(t, root, "cmd/calc/main.go", "package main", "package calc") },
			zoom:  1,
			issue: "package calc, want main — kind: entry is a main package",
		},
		{
			name: "main package declared without kind: entry",
			code: func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool", Kind: "internal", GoPath: "cmd/calctool"})
			},
			zoom:  1,
			issue: "calctool — Go package calctool, type-checks: package main — a main package is declared with kind: entry",
		},
		{
			name:  "second binary not in the spore",
			code:  func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			zoom:  1,
			issue: "cmd/calctool (package main) is not declared — a main package is declared with kind: entry",
		},

		// Zoom 2 — connections
		{
			name:  "declared import missing in code",
			spore: func(t *testing.T, s *spore.Spore) { p := pkg(t, s, "parse"); p.Imports = append(p.Imports, "ops") },
			zoom:  2,
			issue: "declared but missing in code: ops",
		},
		{
			name:  "import in code not declared",
			spore: func(t *testing.T, s *spore.Spore) { pkg(t, s, "eval").Imports = []string{"expr"} },
			zoom:  2,
			issue: "present in code but undeclared: ops",
		},
		{
			name:  "commands looked for in the handled_by package",
			spore: func(t *testing.T, s *spore.Spore) { s.ExternalChannels[0].HandledBy = "eval" },
			zoom:  2,
			issue: `eval — cli command: eval: no case "eval"`,
		},
		{
			name: "a second binary's command without a case",
			code: func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool", Kind: "entry"})
				s.ExternalChannels = append(s.ExternalChannels, spore.ExternalChannel{
					Name: "tool", Type: "cli", HandledBy: "calctool",
					Commands: []spore.Command{{Name: "history"}, {Name: "bogus"}},
				})
				s.ExternalChannels[0].HandledBy = "calc"
			},
			zoom:  2,
			issue: `calctool — cli command: bogus: no case "bogus"`,
		},
		{
			name: "cli commands with no package to check them in",
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool", Kind: "entry"})
			},
			code:  func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			zoom:  2,
			issue: "cli channel cli — names the package that handles its commands: 2 entry packages and no handled_by",
		},
		{
			name:  "handled_by naming no package, past the loader",
			spore: func(t *testing.T, s *spore.Spore) { s.ExternalChannels[0].HandledBy = "nosuch" },
			zoom:  2,
			issue: `handled_by names "nosuch", which spore.yaml does not declare`,
		},
		{
			name: "a cli channel whose type is capitalised",
			spore: func(t *testing.T, s *spore.Spore) {
				s.ExternalChannels[0].Type = "CLI"
				s.ExternalChannels[0].Commands[0].Name = "bogus"
			},
			zoom:  2,
			issue: `no case "bogus"`,
		},
		{
			name: "a package named after main, not declared as an entry",
			code: func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool/main", Kind: "internal", GoPath: "cmd/calctool"})
			},
			zoom:  1,
			issue: "calctool/main — Go package main, type-checks: package main — a main package is declared with kind: entry",
		},
		{
			name: "cli command without a case",
			spore: func(t *testing.T, s *spore.Spore) {
				ch := &s.ExternalChannels[0]
				ch.Commands = append(ch.Commands, spore.Command{Name: "history"})
			},
			zoom:  2,
			issue: `no case "history"`,
		},
		{
			name: "os.Exit outside terminates_at",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", `	fields := strings.Fields(s)`, `	if s == "" {
		os.Exit(1)
	}
	fields := strings.Fields(s)`)
				edit(t, root, "internal/parse/parse.go", `"fmt"`, `"fmt"
	"os"`)
			},
			zoom:  2,
			issue: "parse.go:20: calls os.Exit",
		},
		{
			name: "unexported sentinel",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "var ErrTooDeep", "var errTooDeep")
			},
			zoom:  2,
			issue: "sentinel errTooDeep is unexported",
		},
		{
			name:  "goroutine not started where declared",
			spore: func(t *testing.T, s *spore.Spore) { s.Goroutines[0].StartedBy = "eval" },
			zoom:  2,
			issue: "no go statement",
		},
		{
			name:  "goroutine not stopped where declared",
			spore: func(t *testing.T, s *spore.Spore) { s.Goroutines[0].StoppedBy = "eval" },
			zoom:  2,
			issue: "no close of a channel and no context cancel call",
		},
		{
			name:  "channel not made by its owner",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].OwnedBy = "eval" },
			zoom:  2,
			issue: "no make(chan Entry) found",
		},
		{
			name:  "channel sender does not send",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].Senders = []string{"eval"} },
			zoom:  2,
			issue: "no send on a chan Entry",
		},
		{
			name:  "channel receiver does not receive",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].Receivers = []string{"eval"} },
			zoom:  2,
			issue: "no receive from a chan Entry",
		},
		{
			name:  "channel not closed where declared",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].ClosedBy = "eval" },
			zoom:  2,
			issue: "no close of a chan Entry",
		},

		// Zoom 3 — contracts
		{
			name: "declared export missing",
			spore: func(t *testing.T, s *spore.Spore) {
				p := pkg(t, s, "eval")
				p.Exports = append(p.Exports, spore.Export{Name: "Simplify", Kind: "func"})
			},
			zoom:  3,
			issue: "Simplify: not found (want func)",
		},
		{
			name: "export not declared",
			code: func(t *testing.T, root string) {
				appendTo(t, root, "internal/eval/eval.go", "\nfunc Simplify(e expr.Expr) expr.Expr { return e }\n")
			},
			zoom:  3,
			issue: "Simplify: exported but not declared",
		},
		{
			name:  "export of another kind",
			spore: func(t *testing.T, s *spore.Spore) { export(t, s, "eval", "MaxDepth").Kind = "var" },
			zoom:  3,
			issue: "MaxDepth: is const, want var",
		},
		{
			name: "func signature differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "func Parse(s string)", "func Parse(s []byte)")
			},
			zoom:  3,
			issue: "Parse: signature (s []byte) (expr.Expr, error), want (s string) (expr.Expr, error)",
		},
		{
			name: "struct field missing",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\tResult float64\n", "")
			},
			zoom:  3,
			issue: "Entry.Result: field not found",
		},
		{
			name: "struct field not declared",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\tResult float64\n", "\tResult float64\n\tError  string\n")
			},
			zoom:  3,
			issue: "Entry.Error: field present but not declared",
		},
		{
			name: "struct field type differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\tResult float64\n", "\tResult float32\n")
			},
			zoom:  3,
			issue: "Entry.Result: type float32, want float64",
		},
		{
			name:  "interface method missing",
			code:  func(t *testing.T, root string) { edit(t, root, "internal/ops/ops.go", "\tSymbol() string\n", "") },
			zoom:  3,
			issue: "Operation.Symbol: method not found",
		},
		{
			name: "interface method not declared",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/ops.go", "\tSymbol() string\n", "\tSymbol() string\n\tPrecedence() int\n")
			},
			zoom:  3,
			issue: "Operation.Precedence: method present but not declared",
		},
		{
			name: "interface method signature differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/ops.go", "\tSymbol() string\n", "\tSymbol() rune\n")
			},
			zoom:  3,
			issue: "Operation.Symbol: signature () rune, want () string",
		},
		{
			name: "const type differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "const MaxDepth int = 32", "const MaxDepth int64 = 32")
			},
			zoom:  3,
			issue: "MaxDepth: type int64, want int",
		},
		{
			name: "type does not implement a declared interface",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/add/add.go", "func (Add) Symbol() string { return \"+\" }\n", "")
			},
			zoom:  3,
			issue: "Add: does not implement ops.Operation (missing method Symbol)",
		},
		{
			name:  "type does not implement an interface from outside the spore",
			spore: func(t *testing.T, s *spore.Spore) { export(t, s, "expr", "Number").Implements = []string{"io.Reader"} },
			zoom:  3,
			issue: "Number: does not implement io.Reader (missing method Read)",
		},
		{
			name: "implements names an unknown package",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "expr", "Number").Implements = []string{"nosuch.Thing"}
			},
			zoom:  3,
			issue: "Number: implements nosuch.Thing",
		},
		{
			name: "struct method missing",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/add/add.go", "func (Add) Symbol() string { return \"+\" }\n", "")
			},
			zoom:  3,
			issue: "Add.Symbol: method not found",
		},
		{
			name: "struct method not declared",
			code: func(t *testing.T, root string) {
				appendTo(t, root, "internal/ops/add/add.go", "\nfunc (Add) Precedence() int { return 1 }\n")
			},
			zoom:  3,
			issue: "Add.Precedence: method present but not declared",
		},
		{
			name: "struct method signature differs",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "ops/add", "Add").Methods[1].Signature = "(a, b float64) float64"
			},
			zoom:  3,
			issue: "Add.Apply: signature (a, b float64) (float64, error), want (a, b float64) float64",
		},
		{
			name: "embedded struct field not declared",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "\tResult float64\n", "\tResult float64\n\ttime.Time\n")
			},
			zoom:  3,
			issue: "Entry.Time: field present but not declared",
		},
		{
			name: "generic signature differs",
			code: func(t *testing.T, root string) { appendTo(t, root, "internal/eval/eval.go", memo) },
			spore: func(t *testing.T, s *spore.Spore) {
				p := pkg(t, s, "eval")
				p.Exports = append(p.Exports,
					spore.Export{Name: "Memo", Kind: "struct", Fields: []spore.Field{{Name: "Values", Type: "map[K]float64"}}},
					spore.Export{Name: "Fresh", Kind: "func", Signature: "[K comparable]() Memo[string]"})
			},
			zoom:  3,
			issue: "Fresh: signature [K comparable]() Memo[K], want [K comparable]() Memo[string]",
		},
		{
			name: "declared signature that is not Go",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "parse", "Parse").Signature = "(s string) -> expr.Expr"
			},
			zoom:  3,
			issue: `Parse: declared signature "(s string) -> expr.Expr" is not valid Go`,
		},

		// Loading and cross-cutting rules
		{
			name: "code that does not type-check",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "return e.Value, nil", "return e.Valu, nil")
			},
			zoom:  1,
			issue: "e.Valu undefined",
		},
		{
			name:  "terminates_at names no package",
			spore: func(t *testing.T, s *spore.Spore) { s.ErrorHandling.TerminatesAt = "cmd" },
			zoom:  2,
			issue: `no package in spore.yaml is named or declared "cmd"`,
		},
		{
			name: "os.Exit under another import name",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "\"fmt\"", "\"fmt\"\n\tsys \"os\"")
				appendTo(t, root, "internal/parse/parse.go", "\nfunc quit() { sys.Exit(1) }\n")
			},
			zoom:  2,
			issue: "calls os.Exit",
		},
		{
			name:  "goroutine started under another name",
			spore: func(t *testing.T, s *spore.Spore) { s.Goroutines[0].Name = "flushLoop" },
			zoom:  2,
			issue: "no go statement starts flushLoop; go statements here start writeLoop",
		},
		{
			name:  "receiving from a channel of another type does not count",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].Receivers = []string{"calc"} },
			zoom:  2,
			issue: "calc — receives from channel entries: no receive from a chan Entry",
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
			wantIssue(t, (Checker{}).Run(s, root), tc.zoom, tc.issue)
		})
	}
}

// TestAccepts covers changes that keep the contract, which verify must not
// report.
func TestAccepts(t *testing.T) {
	cases := []struct {
		name  string
		code  func(t *testing.T, root string)
		spore func(t *testing.T, s *spore.Spore)
	}{
		{
			name: "parameters renamed",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/history/history.go", "func Start(path string)", "func Start(file string)")
				edit(t, root, "internal/history/history.go", "os.OpenFile(path,", "os.OpenFile(file,")
			},
		},
		{
			name: "parameters grouped differently",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "ops", "Operation").Methods[1].Signature = "(x float64, y float64) (float64, error)"
			},
		},
		{
			name: "parameter names left out",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "parse", "Parse").Signature = "(string) (expr.Expr, error)"
			},
		},
		{
			name: "implements without an assertion line",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/add/add.go", "import \"example.com/calc/internal/ops\"\n", "")
				edit(t, root, "internal/ops/add/add.go", "var _ ops.Operation = Add{}\n", "")
			},
			spore: func(t *testing.T, s *spore.Spore) { pkg(t, s, "ops/add").Imports = nil },
		},
		{
			name: "implements an interface from outside the spore",
			spore: func(t *testing.T, s *spore.Spore) {
				export(t, s, "expr", "Number").Implements = []string{"fmt.Stringer"}
			},
		},
		{
			name: "receive via range",
			code: func(t *testing.T, root string) { write(t, root, "internal/history/history.go", rangeHistory) },
		},
		{
			name: "cli case written as a constant",
			code: func(t *testing.T, root string) {
				edit(t, root, "cmd/calc/main.go", `case "eval":`, `case cmdEval:`)
				appendTo(t, root, "cmd/calc/main.go", "\nconst cmdEval = \"eval\"\n")
			},
		},
		{
			name: "const whose type the source leaves out",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/eval/eval.go", "const MaxDepth int = 32", "const MaxDepth = 32")
			},
		},
		{
			name: "a second binary, declared as another entry package",
			code: func(t *testing.T, root string) { write(t, root, "cmd/calctool/main.go", calctool) },
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "calctool", Kind: "entry"})
				s.ExternalChannels = append(s.ExternalChannels, spore.ExternalChannel{
					Name: "tool", Type: "cli", HandledBy: "calctool", Commands: []spore.Command{{Name: "history"}},
				})
				s.ExternalChannels[0].HandledBy = "calc"
			},
		},
		{
			name: "commands dispatched outside the main package",
			code: func(t *testing.T, root string) {
				write(t, root, "internal/cli/cli.go", "// Package cli knows the commands.\npackage cli\n\n// Known reports whether cmd is a command.\nfunc Known(cmd string) bool {\n\tswitch cmd {\n\tcase \"eval\", \"serve\":\n\t\treturn true\n\t}\n\treturn false\n}\n")
			},
			spore: func(t *testing.T, s *spore.Spore) {
				s.Packages = append(s.Packages, spore.Package{Name: "cli", Kind: "internal"})
				s.ExternalChannels[0].HandledBy = "cli"
			},
		},
		{
			name: "directories with only tests",
			code: func(t *testing.T, root string) {
				write(t, root, "e2e_test.go", "package calc_test\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")
				write(t, root, "internal/e2e/e2e_test.go", "package e2e\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n")
			},
		},
		{
			name: "file excluded by a build tag",
			code: func(t *testing.T, root string) {
				write(t, root, "internal/parse/gen.go", "//go:build ignore\n\npackage main\n\nfunc main() {}\n")
			},
		},
		{
			name: "generic types and signatures",
			code: func(t *testing.T, root string) { appendTo(t, root, "internal/eval/eval.go", memo) },
			spore: func(t *testing.T, s *spore.Spore) {
				p := pkg(t, s, "eval")
				p.Exports = append(p.Exports,
					spore.Export{Name: "Memo", Kind: "struct", Fields: []spore.Field{{Name: "Values", Type: "map[K]float64"}}},
					spore.Export{Name: "Fresh", Kind: "func", Signature: "[K comparable]() Memo[K]"})
			},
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

// calctool is a second binary: its own main package, with its own command
// and its own exit, which terminates_at: main allows in every entry package.
const calctool = `// Command calctool lists the calculator's history.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	switch os.Args[1] {
	case "history":
		fmt.Println("no history yet")
	default:
		os.Exit(2)
	}
}
`

// memo is a generic type and function, appended to eval.go.
const memo = `
// Memo caches values by key.
type Memo[K comparable] struct {
	Values map[K]float64
}

// Fresh returns an empty memo.
func Fresh[K comparable]() Memo[K] { return Memo[K]{Values: map[K]float64{}} }
`

// rangeHistory is history.go with writeLoop receiving entries by range.
const rangeHistory = `package history

import (
	"bufio"
	"fmt"
	"os"
)

// Entry is one evaluated expression.
type Entry struct {
	Input  string
	Result float64
}

// Start opens the history file and starts writeLoop.
func Start(path string) (chan<- Entry, <-chan error, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("opening history: %w", err)
	}
	entries := make(chan Entry)
	done := make(chan error, 1)
	go writeLoop(f, entries, done)
	return entries, done, nil
}

func writeLoop(f *os.File, entries <-chan Entry, done chan<- error) {
	w := bufio.NewWriter(f)
	var first error
	for e := range entries {
		if _, err := fmt.Fprintf(w, "%s = %g\n", e.Input, e.Result); err != nil && first == nil {
			first = err
		}
	}
	if err := w.Flush(); err != nil && first == nil {
		first = err
	}
	if err := f.Close(); err != nil && first == nil {
		first = err
	}
	done <- first
	close(done)
}
`

// fixture copies testdata/calc into a temporary directory and loads its spore.
func fixture(t *testing.T) (string, *spore.Spore) {
	t.Helper()
	src := filepath.Join("testdata", "calc")
	root := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(root, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := loader.Load(filepath.Join(root, "spore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return root, s
}

// edit replaces old, which must occur exactly once, with new in file.
func edit(t *testing.T, root, file, old, new string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(file))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), old); n != 1 {
		t.Fatalf("%s: %q occurs %d times, want 1", file, old, n)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendTo(t *testing.T, root, file, text string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(root, filepath.FromSlash(file)), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, root, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(root, filepath.FromSlash(file))), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(file)), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, root, dir string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(root, filepath.FromSlash(dir))); err != nil {
		t.Fatal(err)
	}
}

// pkg returns the named package of s, for editing in place.
func pkg(t *testing.T, s *spore.Spore, name string) *spore.Package {
	t.Helper()
	for i := range s.Packages {
		if s.Packages[i].Name == name {
			return &s.Packages[i]
		}
	}
	t.Fatalf("no package %q in the fixture spore", name)
	return nil
}

// export returns the named export of the named package, for editing in place.
func export(t *testing.T, s *spore.Spore, pkgName, name string) *spore.Export {
	t.Helper()
	p := pkg(t, s, pkgName)
	for i := range p.Exports {
		if p.Exports[i].Name == name {
			return &p.Exports[i]
		}
	}
	t.Fatalf("no export %q in package %q", name, pkgName)
	return nil
}

// wantIssue fails unless a failing result at zoom has an issue containing want.
func wantIssue(t *testing.T, results []spore.Result, zoom int, want string) {
	t.Helper()
	var failures []string
	for _, r := range results {
		if r.OK {
			continue
		}
		for _, issue := range r.Issues {
			if r.Zoom == zoom && strings.Contains(r.Label+": "+issue, want) {
				return
			}
			failures = append(failures, r.Label+": "+issue)
		}
	}
	t.Errorf("no zoom %d issue containing %q; failures:\n  %s", zoom, want, strings.Join(failures, "\n  "))
}
