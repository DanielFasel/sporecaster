package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
)

// Signatures and types are compared as Go source — the form spore.yaml
// writes them in — after removing what is not part of a contract: the names
// of parameters and results, and how parameters of one type are grouped.
// "(a, b float64) error" and "(x float64, y float64) error" are the same
// signature; "(a float64) error" and "(a float32) error" are not.

// canonicalSignature returns sig — "(params) results", optionally preceded by
// type parameters "[T any]" — without parameter names. ok is false if sig is
// not a valid Go signature.
func canonicalSignature(sig string) (string, bool) {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _"+sig, parser.SkipObjectResolution)
	if err != nil || len(f.Decls) != 1 {
		return "", false
	}
	fd, ok := f.Decls[0].(*ast.FuncDecl)
	if !ok || fd.Body != nil {
		return "", false
	}
	stripNames(fd.Type)
	return signatureString(fd.Type, true), true
}

// canonicalType returns the type expression t without parameter names in any
// function type inside it. ok is false if t is not a valid Go type.
func canonicalType(t string) (string, bool) {
	e, err := parser.ParseExpr(t)
	if err != nil {
		return "", false
	}
	stripNames(e)
	return types.ExprString(e), true
}

// signatureString renders a function type the way spore.yaml writes a
// signature: type parameters, if any, then "(params) results", without the
// func keyword. With expand, grouped type parameters are written one by one.
func signatureString(ft *ast.FuncType, expand bool) string {
	var b strings.Builder
	if ft.TypeParams != nil && len(ft.TypeParams.List) > 0 {
		var params []string
		for _, f := range ft.TypeParams.List {
			constraint := types.ExprString(f.Type)
			if !expand {
				params = append(params, identList(f.Names)+" "+constraint)
				continue
			}
			for _, n := range f.Names {
				params = append(params, n.Name+" "+constraint)
			}
		}
		b.WriteString("[" + strings.Join(params, ", ") + "]")
	}
	b.WriteString(strings.TrimPrefix(types.ExprString(&ast.FuncType{Params: ft.Params, Results: ft.Results}), "func"))
	return b.String()
}

// sameSignature reports whether the source signature of a declaration matches
// a declared one. declaredOK is false if the declared one is not valid Go.
func sameSignature(actual *ast.FuncType, declared string) (same, declaredOK bool) {
	want, ok := canonicalSignature(declared)
	if !ok {
		return false, false
	}
	got, ok := canonicalSignature(signatureString(actual, false))
	return ok && got == want, true
}

// sameType reports whether two type expressions, as source, are the same.
func sameType(actual, declared string) bool {
	a, okA := canonicalType(actual)
	d, okD := canonicalType(declared)
	return okA && okD && a == d
}

// stripNames removes parameter and result names from every function type in
// n, writing grouped parameters out one by one.
func stripNames(n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		if ft, ok := n.(*ast.FuncType); ok {
			ft.Params = unnamed(ft.Params)
			ft.Results = unnamed(ft.Results)
		}
		return true
	})
}

func unnamed(fl *ast.FieldList) *ast.FieldList {
	if fl == nil {
		return nil
	}
	out := &ast.FieldList{}
	for _, f := range fl.List {
		for range max(len(f.Names), 1) {
			out.List = append(out.List, &ast.Field{Type: f.Type})
		}
	}
	return out
}

func identList(ids []*ast.Ident) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = id.Name
	}
	return strings.Join(names, ", ")
}
