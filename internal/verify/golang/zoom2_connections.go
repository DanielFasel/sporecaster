package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
)

func checkImports(label, dir string, knownPkgs map[string]string, declared []string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — import graph", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, parser.ImportsOnly)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	actual := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				if name, ok := knownPkgs[path]; ok {
					actual[name] = true
				}
			}
		}
	}

	want := map[string]bool{}
	for _, imp := range declared {
		want[imp] = true
	}

	for imp := range want {
		if !actual[imp] {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("declared but missing in code: %s", imp))
		}
	}
	for imp := range actual {
		if !want[imp] {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("present in code but undeclared: %s", imp))
		}
	}

	return r
}

func checkCLICommands(label, dir string, channels []spore.ExternalChannel) []verify.Result {
	var results []verify.Result
	for _, ch := range channels {
		if ch.Type != "cli" {
			continue
		}
		for _, cmd := range ch.Commands {
			r := verify.Result{Zoom: 2, Label: fmt.Sprintf("%s — cli command: %s", label, cmd.Name), OK: true}
			if !caseHandled(dir, cmd.Name) {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("no case %q found in switch", cmd.Name))
			}
			results = append(results, r)
		}
	}
	return results
}

func caseHandled(dir, cmd string) bool {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		return false
	}
	found := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if found {
					return false
				}
				cc, ok := n.(*ast.CaseClause)
				if !ok {
					return true
				}
				for _, expr := range cc.List {
					lit, ok := expr.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					if s, err := strconv.Unquote(lit.Value); err == nil && s == cmd {
						found = true
					}
				}
				return true
			})
		}
	}
	return found
}

func checkNoOsExit(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — no os.Exit calls", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	for _, pkg := range pkgs {
		for filename, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				id, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				if id.Name == "os" && sel.Sel.Name == "Exit" {
					r.OK = false
					r.Issues = append(r.Issues, fmt.Sprintf("%s: os.Exit called", filepath.Base(filename)))
				}
				return true
			})
		}
	}

	return r
}

func checkExportedSentinels(label, dir string) verify.Result {
	r := verify.Result{Zoom: 2, Label: label + " — sentinel errors exported", OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	for _, pkg := range pkgs {
		for filename, file := range pkg.Files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.VAR {
					continue
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, val := range vs.Values {
						if !isSentinelCall(val) {
							continue
						}
						if i >= len(vs.Names) {
							continue
						}
						name := vs.Names[i].Name
						if !ast.IsExported(name) {
							r.OK = false
							r.Issues = append(r.Issues, fmt.Sprintf("%s: sentinel %s is unexported", filepath.Base(filename), name))
						}
					}
				}
			}
		}
	}

	return r
}

func isSentinelCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return (id.Name == "errors" && sel.Sel.Name == "New") ||
		(id.Name == "fmt" && sel.Sel.Name == "Errorf")
}
