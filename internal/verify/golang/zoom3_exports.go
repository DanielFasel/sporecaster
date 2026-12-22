package golang

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"golang.org/x/tools/go/packages"
)

// checkExports: the unit's exported names match its declared exports, in
// both directions and by kind, and each declared export keeps the contract
// spore.yaml gives it — signature, fields, methods, type, implements.
func checkExports(u *unit, ifaces interfaceResolver) spore.Result {
	r := newResult(3, u, fmt.Sprintf("%d exported symbol(s)", len(u.exports)))
	scope := u.pkg.Types.Scope()
	src := sourceOf(u.pkg)

	actual := map[string]string{} // name → kind
	for _, name := range scope.Names() {
		if token.IsExported(name) {
			actual[name] = kindOf(scope.Lookup(name))
		}
	}
	want := map[string]string{}
	for _, e := range u.exports {
		want[e.Name] = e.Kind
	}
	for name, kind := range want {
		switch got, ok := actual[name]; {
		case !ok:
			r.fail("%s: not found (want %s)", name, kind)
		case got != kind:
			r.fail("%s: is %s, want %s", name, got, kind)
		}
	}
	for name := range actual {
		if _, ok := want[name]; !ok {
			r.fail("%s: exported but not declared in spore.yaml", name)
		}
	}

	for _, e := range u.exports {
		if actual[e.Name] != e.Kind {
			continue // reported above
		}
		switch e.Kind {
		case "func":
			if fd, ok := src.funcs[e.Name]; ok && e.Signature != "" {
				checkSignature(r, e.Name, fd.Type, e.Signature)
			}
		case "interface":
			if len(e.Methods) > 0 {
				checkMethods(r, e.Name, src.interfaceMethods(e.Name), e.Methods)
			}
		case "struct", "type":
			if e.Kind == "struct" && len(e.Fields) > 0 {
				checkFields(r, e.Name, src.structFields(e.Name), e.Fields)
			}
			if len(e.Methods) > 0 {
				checkMethods(r, e.Name, src.methods[e.Name], e.Methods)
			}
			for _, iface := range e.Implements {
				checkImplements(r, u, e.Name, iface, ifaces)
			}
		case "var", "const":
			if e.Type != "" {
				if got := valueType(u.pkg, src, e.Name); !sameType(got, e.Type) {
					r.fail("%s: type %s, want %s", e.Name, got, e.Type)
				}
			}
		}
	}
	return r.Result
}

func kindOf(obj types.Object) string {
	switch o := obj.(type) {
	case *types.Func:
		return "func"
	case *types.Var:
		return "var"
	case *types.Const:
		return "const"
	case *types.TypeName:
		if o.IsAlias() {
			return "type"
		}
		switch o.Type().Underlying().(type) {
		case *types.Struct:
			return "struct"
		case *types.Interface:
			return "interface"
		}
	}
	return "type"
}

func checkSignature(r *result, name string, actual *ast.FuncType, declared string) {
	if actual == nil {
		return
	}
	same, ok := sameSignature(actual, declared)
	switch {
	case !ok:
		r.fail("%s: declared signature %q is not valid Go", name, declared)
	case !same:
		r.fail("%s: signature %s, want %s", name, signatureString(actual, false), declared)
	}
}

// checkMethods compares methods both ways: every declared method exists with
// its signature, and every exported method is declared.
func checkMethods(r *result, owner string, actual map[string]*ast.FuncType, declared []spore.Method) {
	want := map[string]bool{}
	for _, m := range declared {
		want[m.Name] = true
		ft, ok := actual[m.Name]
		if !ok {
			r.fail("%s.%s: method not found", owner, m.Name)
			continue
		}
		if m.Signature != "" {
			checkSignature(r, owner+"."+m.Name, ft, m.Signature)
		}
	}
	for name := range actual {
		if !want[name] {
			r.fail("%s.%s: method present but not declared in spore.yaml", owner, name)
		}
	}
}

func checkFields(r *result, owner string, actual map[string]string, declared []spore.Field) {
	want := map[string]bool{}
	for _, f := range declared {
		want[f.Name] = true
		switch got, ok := actual[f.Name]; {
		case !ok:
			r.fail("%s.%s: field not found (want %s)", owner, f.Name, f.Type)
		case !sameType(got, f.Type):
			r.fail("%s.%s: type %s, want %s", owner, f.Name, got, f.Type)
		}
	}
	for name := range actual {
		if !want[name] {
			r.fail("%s.%s: field present but not declared in spore.yaml", owner, name)
		}
	}
}

// checkImplements: the named type, or a pointer to it, implements the
// interface. The type system decides; no assertion line is needed.
func checkImplements(r *result, u *unit, typeName, ifaceName string, ifaces interfaceResolver) {
	iface, err := ifaces.resolve(ifaceName, u)
	if err != nil {
		r.fail("%s: implements %s: %v", typeName, ifaceName, err)
		return
	}
	t := u.pkg.Types.Scope().Lookup(typeName).Type()
	if types.Implements(t, iface) || types.Implements(types.NewPointer(t), iface) {
		return
	}
	m, wrongType := types.MissingMethod(types.NewPointer(t), iface, true)
	switch {
	case m == nil:
		r.fail("%s: does not implement %s", typeName, ifaceName)
	case wrongType:
		r.fail("%s: does not implement %s (wrong type for method %s)", typeName, ifaceName, m.Name())
	default:
		r.fail("%s: does not implement %s (missing method %s)", typeName, ifaceName, m.Name())
	}
}

// valueType is the type of an exported var or const as its source writes it,
// or, where the source leaves it out, as the type checker infers it: an
// untyped constant counts as its default type, so `const N = 3` is an int.
func valueType(p *packages.Package, src source, name string) string {
	if t, ok := src.valueTypes[name]; ok {
		return t
	}
	obj := p.Types.Scope().Lookup(name)
	t := obj.Type()
	if b, ok := t.(*types.Basic); ok && b.Info()&types.IsUntyped != 0 {
		t = types.Default(t)
	}
	return types.TypeString(t, relativeTo(p.Types))
}

// interfaceResolver finds the interface an implements entry names:
// "Name" in the type's own package or the universe (error); "pkg.Name" where
// pkg is a package of the spore, by its name or its Go package name; or
// "import/path.Name" for anything else, loaded for the purpose.
type interfaceResolver struct {
	units []*unit
	mod   *module
}

func (ir interfaceResolver) resolve(name string, from *unit) (*types.Interface, error) {
	var scope *types.Scope
	typeName := name
	if i := strings.LastIndex(name, "."); i > 0 {
		q := name[:i]
		typeName = name[i+1:]
		p := ir.packageNamed(q)
		if p == nil {
			return nil, fmt.Errorf("no package %q", q)
		}
		scope = p.Scope()
	} else {
		scope = from.pkg.Types.Scope()
	}
	obj := scope.Lookup(typeName)
	if obj == nil && scope == from.pkg.Types.Scope() {
		obj = types.Universe.Lookup(typeName)
	}
	tn, ok := obj.(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	iface, ok := tn.Type().Underlying().(*types.Interface)
	if !ok {
		return nil, fmt.Errorf("not an interface")
	}
	return iface, nil
}

func (ir interfaceResolver) packageNamed(q string) *types.Package {
	for _, u := range ir.units {
		if u.name == q && u.pkg != nil {
			return u.pkg.Types
		}
	}
	var byGoName *types.Package
	for _, u := range ir.units {
		if u.goName == q && u.pkg != nil {
			if byGoName != nil {
				return nil // ambiguous: name the package as spore.yaml does
			}
			byGoName = u.pkg.Types
		}
	}
	if byGoName != nil {
		return byGoName
	}
	if p, ok := ir.mod.byPath[q]; ok && p.Types != nil {
		return p.Types
	}
	return nil
}

// source indexes the declarations of a package's files: what zoom 3 compares
// as source text.
type source struct {
	funcs      map[string]*ast.FuncDecl            // package-level functions
	methods    map[string]map[string]*ast.FuncType // receiver type → exported method → type
	typeSpecs  map[string]*ast.TypeSpec
	valueTypes map[string]string // var or const → its type, where the source writes one
}

func sourceOf(p *packages.Package) source {
	s := source{
		funcs:      map[string]*ast.FuncDecl{},
		methods:    map[string]map[string]*ast.FuncType{},
		typeSpecs:  map[string]*ast.TypeSpec{},
		valueTypes: map[string]string{},
	}
	for _, file := range p.Syntax {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					s.funcs[d.Name.Name] = d
					continue
				}
				if !d.Name.IsExported() {
					continue
				}
				recv := receiverName(d.Recv)
				if s.methods[recv] == nil {
					s.methods[recv] = map[string]*ast.FuncType{}
				}
				s.methods[recv][d.Name.Name] = d.Type
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						s.typeSpecs[sp.Name.Name] = sp
					case *ast.ValueSpec:
						if sp.Type == nil {
							continue
						}
						for _, n := range sp.Names {
							s.valueTypes[n.Name] = types.ExprString(sp.Type)
						}
					}
				}
			}
		}
	}
	return s
}

// interfaceMethods are the methods an interface declares itself, by name.
func (s source) interfaceMethods(name string) map[string]*ast.FuncType {
	methods := map[string]*ast.FuncType{}
	if ts, ok := s.typeSpecs[name]; ok {
		if it, ok := ts.Type.(*ast.InterfaceType); ok {
			for _, m := range it.Methods.List {
				ft, ok := m.Type.(*ast.FuncType)
				if !ok {
					continue // an embedded interface or a type constraint
				}
				for _, n := range m.Names {
					methods[n.Name] = ft
				}
			}
		}
	}
	return methods
}

// structFields are a struct's exported fields, embedded ones under their
// type's name, as source.
func (s source) structFields(name string) map[string]string {
	fields := map[string]string{}
	ts, ok := s.typeSpecs[name]
	if !ok {
		return fields
	}
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return fields
	}
	for _, f := range st.Fields.List {
		t := types.ExprString(f.Type)
		if len(f.Names) == 0 {
			if n := embeddedName(f.Type); token.IsExported(n) {
				fields[n] = t
			}
			continue
		}
		for _, n := range f.Names {
			if n.IsExported() {
				fields[n.Name] = t
			}
		}
	}
	return fields
}

// receiverName is the name of a method's receiver type: "T" for
// (t T), (t *T) and (t *T[K]).
func receiverName(recv *ast.FieldList) string {
	if len(recv.List) == 0 {
		return ""
	}
	return embeddedName(recv.List[0].Type)
}

// embeddedName is the type name an embedded field or receiver is known by.
func embeddedName(t ast.Expr) string {
	switch x := t.(type) {
	case *ast.StarExpr:
		return embeddedName(x.X)
	case *ast.IndexExpr:
		return embeddedName(x.X)
	case *ast.IndexListExpr:
		return embeddedName(x.X)
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.Ident:
		return x.Name
	}
	return ""
}
