package golang

import (
	"go/ast"
	"strings"
)

func exprString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.BasicLit:
		return t.Value
	case *ast.ArrayType:
		if t.Len == nil {
			return "[]" + exprString(t.Elt)
		}
		return "[" + exprString(t.Len) + "]" + exprString(t.Elt)
	case *ast.StarExpr:
		return "*" + exprString(t.X)
	case *ast.SelectorExpr:
		return exprString(t.X) + "." + t.Sel.Name
	case *ast.MapType:
		return "map[" + exprString(t.Key) + "]" + exprString(t.Value)
	case *ast.Ellipsis:
		return "..." + exprString(t.Elt)
	case *ast.ChanType:
		switch t.Dir {
		case ast.SEND:
			return "chan<- " + exprString(t.Value)
		case ast.RECV:
			return "<-chan " + exprString(t.Value)
		default:
			return "chan " + exprString(t.Value)
		}
	case *ast.FuncType:
		return "func" + funcTypeString(t)
	case *ast.InterfaceType:
		if t.Methods == nil || len(t.Methods.List) == 0 {
			return "interface{}"
		}
		return "interface{...}"
	case *ast.ParenExpr:
		return "(" + exprString(t.X) + ")"
	default:
		return "?"
	}
}

func funcTypeString(ft *ast.FuncType) string {
	params := fieldListString(ft.Params)
	ret := returnString(ft.Results)
	if ret == "" {
		return "(" + params + ")"
	}
	return "(" + params + ") " + ret
}

func fieldListString(fl *ast.FieldList) string {
	if fl == nil {
		return ""
	}
	var parts []string
	for _, field := range fl.List {
		t := exprString(field.Type)
		if len(field.Names) == 0 {
			parts = append(parts, t)
		} else {
			var names []string
			for _, n := range field.Names {
				names = append(names, n.Name)
			}
			parts = append(parts, strings.Join(names, ", ")+" "+t)
		}
	}
	return strings.Join(parts, ", ")
}

func returnString(fl *ast.FieldList) string {
	if fl == nil || len(fl.List) == 0 {
		return ""
	}
	s := fieldListString(fl)
	if len(fl.List) > 1 {
		return "(" + s + ")"
	}
	return s
}
