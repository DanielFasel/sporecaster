package golang

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
)

func checkExports(label, dir string, declared []spore.Export) verify.Result {
	r := verify.Result{Zoom: 3, Label: fmt.Sprintf("%s — %d exported symbol(s)", label, len(declared)), OK: true}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, noTestFiles, 0)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("parse error: %v", err))
		return r
	}

	// collect exported top-level symbols from code
	actual := map[string]string{} // name → kind
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Recv == nil && d.Name.IsExported() {
						actual[d.Name.Name] = "func"
					}
				case *ast.GenDecl:
					if d.Tok == token.VAR || d.Tok == token.CONST {
						kind := "var"
						if d.Tok == token.CONST {
							kind = "const"
						}
						for _, spec := range d.Specs {
							vs, ok := spec.(*ast.ValueSpec)
							if !ok {
								continue
							}
							for _, name := range vs.Names {
								if name.IsExported() {
									actual[name.Name] = kind
								}
							}
						}
					}
					if d.Tok != token.TYPE {
						continue
					}
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok || !ts.Name.IsExported() {
							continue
						}
						switch ts.Type.(type) {
						case *ast.StructType:
							actual[ts.Name.Name] = "struct"
						case *ast.InterfaceType:
							actual[ts.Name.Name] = "interface"
						default:
							actual[ts.Name.Name] = "type"
						}
					}
				}
			}
		}
	}

	want := map[string]string{}
	for _, e := range declared {
		want[e.Name] = e.Kind
	}

	for name, wantKind := range want {
		gotKind, exists := actual[name]
		if !exists {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: not found (want %s)", name, wantKind))
		} else if gotKind != wantKind {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: is %s, want %s", name, gotKind, wantKind))
		}
	}

	for name := range actual {
		if _, declared := want[name]; !declared {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: exported but not declared in spec", name))
		}
	}

	// check func signatures
	for _, exp := range declared {
		if exp.Kind != "func" || exp.Signature == "" {
			continue
		}
		var actualSig string
		for _, pkg := range pkgs {
			for _, file := range pkg.Files {
				for _, decl := range file.Decls {
					fd, ok := decl.(*ast.FuncDecl)
					if !ok || fd.Recv != nil || fd.Name.Name != exp.Name {
						continue
					}
					actualSig = funcTypeString(fd.Type)
				}
			}
		}
		if actualSig == "" {
			continue // already reported as missing above
		}
		if actualSig != exp.Signature {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: signature %s, want %s", exp.Name, actualSig, exp.Signature))
		}
	}

	// check interface methods
	for _, exp := range declared {
		if exp.Kind != "interface" || len(exp.Methods) == 0 {
			continue
		}
		actualMethods := collectInterfaceMethods(pkgs, exp.Name)
		wantMethods := map[string]string{}
		for _, m := range exp.Methods {
			wantMethods[m.Name] = m.Signature
		}
		for mname, msig := range wantMethods {
			got, exists := actualMethods[mname]
			if !exists {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: method not found", exp.Name, mname))
			} else if got != msig {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: signature %s, want %s", exp.Name, mname, got, msig))
			}
		}
		for mname := range actualMethods {
			if _, ok := wantMethods[mname]; !ok {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: method present but not declared in spec", exp.Name, mname))
			}
		}
	}

	// check struct fields
	for _, exp := range declared {
		if exp.Kind != "struct" || len(exp.Fields) == 0 {
			continue
		}
		actualFields := collectStructFields(pkgs, exp.Name)
		wantFields := map[string]string{}
		for _, f := range exp.Fields {
			wantFields[f.Name] = f.Type
		}
		for fname, ftype := range wantFields {
			got, exists := actualFields[fname]
			if !exists {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: field not found (want %s)", exp.Name, fname, ftype))
			} else if got != ftype {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: type %s, want %s", exp.Name, fname, got, ftype))
			}
		}
		for fname := range actualFields {
			if _, ok := wantFields[fname]; !ok {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s.%s: field present but not declared in spec", exp.Name, fname))
			}
		}
	}

	// check var/const types
	varConstTypes := collectVarConstTypes(pkgs)
	for _, exp := range declared {
		if (exp.Kind != "var" && exp.Kind != "const") || exp.Type == "" {
			continue
		}
		got, exists := varConstTypes[exp.Name]
		if !exists {
			continue // already reported as missing above
		}
		if got != exp.Type {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: type %s, want %s", exp.Name, got, exp.Type))
		}
	}

	// check implements assertions
	for _, exp := range declared {
		if exp.Kind != "struct" || len(exp.Implements) == 0 {
			continue
		}
		for _, iface := range exp.Implements {
			if !hasImplementsAssertion(pkgs, exp.Name, iface) {
				r.OK = false
				r.Issues = append(r.Issues, fmt.Sprintf("%s: no compile-time assertion for %s (want: var _ %s = %s{})", exp.Name, iface, iface, exp.Name))
			}
		}
	}

	return r
}

func collectInterfaceMethods(pkgs map[string]*ast.Package, ifaceName string) map[string]string {
	methods := map[string]string{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name.Name != ifaceName {
						continue
					}
					iface, ok := ts.Type.(*ast.InterfaceType)
					if !ok {
						continue
					}
					for _, m := range iface.Methods.List {
						ft, ok := m.Type.(*ast.FuncType)
						if !ok {
							continue
						}
						sig := funcTypeString(ft)
						for _, n := range m.Names {
							methods[n.Name] = sig
						}
					}
				}
			}
		}
	}
	return methods
}

func collectStructFields(pkgs map[string]*ast.Package, structName string) map[string]string {
	fields := map[string]string{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name.Name != structName {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, field := range st.Fields.List {
						t := exprString(field.Type)
						for _, n := range field.Names {
							if ast.IsExported(n.Name) {
								fields[n.Name] = t
							}
						}
					}
				}
			}
		}
	}
	return fields
}

func collectVarConstTypes(pkgs map[string]*ast.Package) map[string]string {
	types := map[string]string{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
					continue
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok || vs.Type == nil {
						continue
					}
					t := exprString(vs.Type)
					for _, name := range vs.Names {
						if ast.IsExported(name.Name) {
							types[name.Name] = t
						}
					}
				}
			}
		}
	}
	return types
}

func hasImplementsAssertion(pkgs map[string]*ast.Package, structName, ifaceName string) bool {
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.VAR {
					continue
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok || vs.Type == nil {
						continue
					}
					isBlank := false
					for _, name := range vs.Names {
						if name.Name == "_" {
							isBlank = true
						}
					}
					if !isBlank || exprString(vs.Type) != ifaceName {
						continue
					}
					for _, val := range vs.Values {
						if exprMentionsIdent(val, structName) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func exprMentionsIdent(expr ast.Expr, name string) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}
