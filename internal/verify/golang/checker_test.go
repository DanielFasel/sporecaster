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
			name: "package declaration differs",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/parse/parse.go", "package parse", "package parser")
			},
			zoom:  1,
			issue: "package parser, want parse",
		},
		{
			name:  "core package declaration differs",
			spore: func(t *testing.T, s *spore.Spore) { s.Core.GoPackage = "calc" },
			zoom:  1,
			issue: "package main, want calc",
		},
		{
			name:  "parent not declared",
			spore: func(t *testing.T, s *spore.Spore) { pkg(t, s, "ops/add").Parent = "operations" },
			zoom:  1,
			issue: `declared parent "operations" not found`,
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
			issue: "parse.go: os.Exit called",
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
			issue: "no close(ch) found",
		},
		{
			name:  "channel not made by its owner",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].OwnedBy = "eval" },
			zoom:  2,
			issue: "no make(chan ...) found",
		},
		{
			name:  "channel sender does not send",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].Senders = []string{"eval"} },
			zoom:  2,
			issue: "no channel send",
		},
		{
			name:  "channel receiver does not receive",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].Receivers = []string{"eval"} },
			zoom:  2,
			issue: "no channel receive",
		},
		{
			name:  "channel not closed where declared",
			spore: func(t *testing.T, s *spore.Spore) { s.InternalChannels[0].ClosedBy = "eval" },
			zoom:  2,
			issue: "no close(ch) found",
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
			name: "implements without its assertion",
			code: func(t *testing.T, root string) {
				edit(t, root, "internal/ops/add/add.go", "var _ ops.Operation = Add{}\n", "")
			},
			zoom:  3,
			issue: "Add: no compile-time assertion for ops.Operation",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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
			if r.Zoom == zoom && strings.Contains(issue, want) {
				return
			}
			failures = append(failures, r.Label+": "+issue)
		}
	}
	t.Errorf("no zoom %d issue containing %q; failures:\n  %s", zoom, want, strings.Join(failures, "\n  "))
}
