package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/DanielFasel/sporecaster/internal/verify"
)

func checkSpawnsGoroutines(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — spawns goroutines", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				if _, ok := n.(*ast.GoStmt); ok {
					found = true
				}
				return true
			})
		}
	}

	if !found {
		r.OK = false
		r.Issues = append(r.Issues, "no go statement found")
	}
	return r
}

func checkMakesChannel(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — creates channel", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := call.Fun.(*ast.Ident)
				if !ok || id.Name != "make" || len(call.Args) == 0 {
					return true
				}
				if _, ok := call.Args[0].(*ast.ChanType); ok {
					found = true
				}
				return true
			})
		}
	}

	if !found {
		r.OK = false
		r.Issues = append(r.Issues, "no make(chan ...) found")
	}
	return r
}

func checkSendsToChannel(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — sends to channel", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				if _, ok := n.(*ast.SendStmt); ok {
					found = true
				}
				return true
			})
		}
	}

	if !found {
		r.OK = false
		r.Issues = append(r.Issues, "no channel send (ch <- val) found")
	}
	return r
}

func checkReceivesFromChannel(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — receives from channel", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				ue, ok := n.(*ast.UnaryExpr)
				if ok && ue.Op == token.ARROW {
					found = true
				}
				return true
			})
		}
	}

	if !found {
		r.OK = false
		r.Issues = append(r.Issues, "no channel receive (<-ch) found")
	}
	return r
}

func checkClosesChannel(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — closes channel", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "close" {
					found = true
				}
				return true
			})
		}
	}

	if !found {
		r.OK = false
		r.Issues = append(r.Issues, "no close(ch) found")
	}
	return r
}
