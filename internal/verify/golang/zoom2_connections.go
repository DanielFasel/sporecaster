package golang

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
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

// checkCLIChannels checks the commands of every cli channel in the package
// that handles them: the one its handled_by names, or else the only entry
// package. The loader rejects a channel with neither; one built without the
// loader fails here instead, so commands are never left unchecked.
func checkCLIChannels(channels []spore.ExternalChannel, units []*unit, loaded func(string) *unit) []spore.Result {
	var entries []string
	for _, u := range units {
		if u.entry {
			entries = append(entries, u.name)
		}
	}
	var results []spore.Result
	for _, ch := range channels {
		if ch.Type != "cli" || len(ch.Commands) == 0 {
			continue
		}
		handler := ch.HandledBy
		if handler == "" && len(entries) == 1 {
			handler = entries[0]
		}
		if handler == "" {
			results = append(results, spore.Result{
				Zoom:   2,
				Label:  "cli channel " + ch.Name + " — names the package that handles its commands",
				Issues: []string{fmt.Sprintf("%d entry packages and no handled_by", len(entries))},
			})
			continue
		}
		if u := loaded(handler); u != nil {
			results = append(results, checkCLICommands(u, ch)...)
		}
	}
	return results
}

// checkCLICommands: every command of ch has a case in a switch in u. A case
// may be a string literal or a string constant.
func checkCLICommands(u *unit, ch spore.ExternalChannel) []spore.Result {
	cases := map[string]bool{}
	inspect(u.pkg, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok {
			return true
		}
		for _, e := range cc.List {
			if tv, ok := u.pkg.TypesInfo.Types[e]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
				cases[constant.StringVal(tv.Value)] = true
			}
		}
		return true
	})

	var results []spore.Result
	for _, cmd := range ch.Commands {
		r := newResult(2, u, "cli command: "+cmd.Name)
		if !cases[cmd.Name] {
			r.fail("no case %q found in a switch", cmd.Name)
		}
		results = append(results, r.Result)
	}
	return results
}

// processExits are the standard library's ways to end the process, by their
// full name — a method's includes its receiver, so a FlagSet's Parse is not
// flag.Parse — with what a finding adds to explain it.
var processExits = map[string]string{
	"os.Exit":               "",
	"syscall.Exit":          "",
	"log.Fatal":             "",
	"log.Fatalf":            "",
	"log.Fatalln":           "",
	"(*log.Logger).Fatal":   "",
	"(*log.Logger).Fatalf":  "",
	"(*log.Logger).Fatalln": "",
	"flag.Parse":            ", which ends the process on a bad flag",
}

// checkNoProcessExit: the unit never ends the process, by any of the
// standard library's ways and under any import name. Only the package
// error_handling.terminates_at names may. A panic does not count: a caller
// can recover it, and it reports a bug rather than ending on an error.
func checkNoProcessExit(u *unit) spore.Result {
	r := newResult(2, u, "no process exit")
	for id, obj := range u.pkg.TypesInfo.Uses {
		switch obj := obj.(type) {
		case *types.Func:
			if why, ok := processExits[obj.FullName()]; ok {
				r.fail("%s: calls %s%s", position(u.pkg, id), obj.FullName(), why)
			}
		case *types.Const:
			if obj.Pkg() != nil && obj.Pkg().Path() == "flag" && obj.Name() == "ExitOnError" {
				r.fail("%s: uses flag.ExitOnError, which makes a flag set end the process on a bad flag", position(u.pkg, id))
			}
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
