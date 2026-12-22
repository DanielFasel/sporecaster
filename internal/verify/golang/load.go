package golang

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// module is the Go module at the root, loaded once with syntax and types.
type module struct {
	path   string                       // the module path in go.mod
	byPath map[string]*packages.Package // every loaded package, by import path
}

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedImports |
	packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo

// loadModule loads every package of the module rooted at root, and the extra
// packages named, through the build system: the same packages `go build`
// would see, with the same build tags.
func loadModule(root string, extra []string) (*module, error) {
	modPath, err := readModulePath(root)
	if err != nil {
		return nil, err
	}
	cfg := &packages.Config{Mode: loadMode, Dir: root}
	pkgs, err := packages.Load(cfg, append([]string{"./..."}, extra...)...)
	if err != nil {
		return nil, fmt.Errorf("loading packages: %w", err)
	}
	m := &module{path: modPath, byPath: map[string]*packages.Package{}}
	for _, p := range pkgs {
		m.byPath[p.PkgPath] = p
	}
	return m, nil
}

// importPath returns the import path of the directory rel, relative to the
// module root.
func (m *module) importPath(rel string) string {
	if rel == "." {
		return m.path
	}
	return m.path + "/" + rel
}

// contains reports whether the import path p belongs to the module.
func (m *module) contains(p string) bool {
	return p == m.path || strings.HasPrefix(p, m.path+"/")
}

// rel returns the directory of the module's import path p, relative to the
// module root.
func (m *module) rel(p string) string {
	if p == m.path {
		return "."
	}
	return strings.TrimPrefix(p, m.path+"/")
}

// own returns the module's packages that have non-test Go files, sorted by
// import path: the packages spore.yaml must declare. Directories holding only
// tests do not count; testdata, vendor and nested modules are never loaded.
func (m *module) own() []*packages.Package {
	var out []*packages.Package
	for p, pkg := range m.byPath {
		if m.contains(p) && len(pkg.GoFiles) > 0 {
			out = append(out, pkg)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PkgPath < out[j].PkgPath })
	return out
}

// errorsOf formats the errors the build system and the type checker reported
// for p, at most max of them. When the type checker found errors, the build
// system's compiler output repeats them, and is left out.
func errorsOf(p *packages.Package, max int) []string {
	errs := p.Errors
	typed := false
	for _, e := range errs {
		if e.Kind == packages.TypeError || e.Kind == packages.ParseError {
			typed = true
		}
	}
	if typed {
		errs = nil
		for _, e := range p.Errors {
			if e.Kind != packages.ListError {
				errs = append(errs, e)
			}
		}
	}
	var out []string
	for i, e := range errs {
		if i == max {
			out = append(out, fmt.Sprintf("… and %d more", len(errs)-max))
			break
		}
		msg := e.Msg
		if e.Pos != "" && e.Pos != "-" {
			msg = filepath.Base(e.Pos) + ": " + msg
		}
		out = append(out, msg)
	}
	return out
}

// position returns "file.go:line" for a node of p.
func position(p *packages.Package, n ast.Node) string {
	pos := p.Fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(pos.Filename), pos.Line)
}

// callee returns the object a call refers to, or nil for a call through a
// value: a func literal, a field, an element.
func callee(info *types.Info, call *ast.CallExpr) types.Object {
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return info.Uses[f]
	case *ast.SelectorExpr:
		return info.Uses[f.Sel]
	case *ast.IndexExpr: // a generic function, instantiated
		return callee(info, &ast.CallExpr{Fun: f.X})
	case *ast.IndexListExpr:
		return callee(info, &ast.CallExpr{Fun: f.X})
	}
	return nil
}

// isFunc reports whether obj is the function pkgPath.name.
func isFunc(obj types.Object, pkgPath, name string) bool {
	fn, ok := obj.(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == pkgPath && fn.Name() == name
}

// isBuiltin reports whether call calls the built-in function name.
func isBuiltin(info *types.Info, call *ast.CallExpr, name string) bool {
	b, ok := callee(info, call).(*types.Builtin)
	return ok && b.Name() == name
}

// relativeTo returns a types.Qualifier that writes a type the way source in
// pkg would: pkg's own names bare, everything else by package name.
func relativeTo(pkg *types.Package) types.Qualifier {
	return func(p *types.Package) string {
		if p == pkg {
			return ""
		}
		return p.Name()
	}
}

// inspect walks every file of p.
func inspect(p *packages.Package, f func(ast.Node) bool) {
	for _, file := range p.Syntax {
		ast.Inspect(file, f)
	}
}

func joinOr(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}
