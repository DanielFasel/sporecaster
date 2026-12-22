package golang

import (
	"go/ast"
	"go/constant"
	"go/token"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkImports: the unit imports exactly the spore packages it declares
// under imports, no more and no fewer, and no package of the module that
// spore.yaml does not declare at all.
func checkImports(u *unit, byImportPath map[string]*unit, mod *module) spore.Result {
	r := newResult(2, u, "import graph")
	actual := map[string]bool{}
	for p := range u.pkg.Imports {
		if v, ok := byImportPath[p]; ok {
			actual[v.name] = true
		} else if mod.contains(p) {
			r.fail("imports %s, a package spore.yaml does not declare", mod.rel(p))
		}
	}
	want := map[string]bool{}
	for _, name := range u.imports {
		want[name] = true
	}
	for name := range want {
		if !actual[name] {
			r.fail("declared but missing in code: %s", name)
		}
	}
	for name := range actual {
		if !want[name] {
			r.fail("present in code but undeclared: %s", name)
		}
	}
	return r.Result
}

// checkCLICommands: every CLI command spore.yaml declares has a case in a
// switch in the core. A case may be a string literal or a string constant.
func checkCLICommands(core *unit, channels []spore.ExternalChannel) []spore.Result {
	cases := map[string]bool{}
	inspect(core.pkg, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok {
			return true
		}
		for _, e := range cc.List {
			if tv, ok := core.pkg.TypesInfo.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
				cases[constant.StringVal(tv.Value)] = true
			}
		}
		return true
	})

	var results []spore.Result
	for _, ch := range channels {
		if ch.Type != "cli" {
			continue
		}
		for _, cmd := range ch.Commands {
			r := newResult(2, core, "cli command: "+cmd.Name)
			if !cases[cmd.Name] {
				r.fail("no case %q found in a switch", cmd.Name)
			}
			results = append(results, r.Result)
		}
	}
	return results
}

// checkNoOsExit: the unit never refers to os.Exit, under any import name.
// Only the package error_handling.terminates_at names may.
func checkNoOsExit(u *unit) spore.Result {
	r := newResult(2, u, "no os.Exit calls")
	for id, obj := range u.pkg.TypesInfo.Uses {
		if isFunc(obj, "os", "Exit") {
			r.fail("%s: calls os.Exit", position(u.pkg, id))
		}
	}
	return r.Result
}

// checkExportedSentinels: every package-level var initialised by errors.New
// or fmt.Errorf is exported, so callers can compare against it.
func checkExportedSentinels(u *unit) spore.Result {
	r := newResult(2, u, "sentinel errors exported")
	for _, file := range u.pkg.Syntax {
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, val := range vs.Values {
					if i >= len(vs.Names) || vs.Names[i].Name == "_" || vs.Names[i].IsExported() {
						continue
					}
					call, ok := ast.Unparen(val).(*ast.CallExpr)
					if !ok {
						continue
					}
					fn := callee(u.pkg.TypesInfo, call)
					if isFunc(fn, "errors", "New") || isFunc(fn, "fmt", "Errorf") {
						name := filepath.Base(u.pkg.Fset.Position(vs.Names[i].Pos()).Filename)
						r.fail("%s: sentinel %s is unexported", name, vs.Names[i].Name)
					}
				}
			}
		}
	}
	return r.Result
}
