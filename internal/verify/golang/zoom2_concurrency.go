package golang

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkStartsGoroutine: the unit has a go statement that starts the function
// or method the goroutine is named after: `go writeLoop(…)`, `go w.writeLoop()`.
func checkStartsGoroutine(u *unit, name string) spore.Result {
	r := newResult(2, u, "starts goroutine "+name)
	others := map[string]bool{}
	found := false
	inspect(u.pkg, func(n ast.Node) bool {
		gs, ok := n.(*ast.GoStmt)
		if !ok {
			return true
		}
		switch started := calleeName(gs.Call.Fun); started {
		case name:
			found = true
		case "":
			others["an anonymous function"] = true
		default:
			others[started] = true
		}
		return true
	})
	if !found {
		if len(others) == 0 {
			r.fail("no go statement starts %s", name)
		} else {
			r.fail("no go statement starts %s; go statements here start %s", name, joinOr(sorted(others)))
		}
	}
	return r.Result
}

// checkStopsGoroutine: the unit can signal a goroutine to stop — it closes a
// channel or cancels a context. Which goroutine a signal reaches is not
// visible to a static check; that it can send one at all is.
func checkStopsGoroutine(u *unit, name string) spore.Result {
	r := newResult(2, u, "stops goroutine "+name)
	found := false
	inspect(u.pkg, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		found = isBuiltin(u.pkg.TypesInfo, call, "close") || isCancelCall(u.pkg.TypesInfo, call)
		return !found
	})
	if !found {
		r.fail("no close of a channel and no context cancel call")
	}
	return r.Result
}

func isCancelCall(info *types.Info, call *ast.CallExpr) bool {
	named, ok := types.Unalias(info.TypeOf(call.Fun)).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "context" {
		return false
	}
	return named.Obj().Name() == "CancelFunc" || named.Obj().Name() == "CancelCauseFunc"
}

// calleeName is the name of the function or method fun calls, or "" for a
// function literal.
func calleeName(fun ast.Expr) string {
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	case *ast.IndexExpr:
		return calleeName(f.X)
	case *ast.IndexListExpr:
		return calleeName(f.X)
	}
	return ""
}

// chanMatcher recognises the channels of one internal channel declaration by
// their element type, written as the owning package's source writes it.
type chanMatcher struct {
	name  string
	elem  string         // canonical element type, as declared
	owner *types.Package // the owner's package, or nil if not loaded
}

func newChanMatcher(ch spore.InternalChannel, owner *unit) chanMatcher {
	m := chanMatcher{name: ch.Name, elem: chanElemDecl(ch.Type)}
	if owner != nil {
		m.owner = owner.pkg.Types
	}
	return m
}

// chanElemDecl returns the element type of a declared channel type, such as
// "Entry" for "chan Entry", "chan<- Entry" or "<-chan Entry".
func chanElemDecl(t string) string {
	t = strings.TrimSpace(t)
	for _, prefix := range []string{"chan<-", "<-chan", "chan"} {
		if rest, ok := strings.CutPrefix(t, prefix); ok {
			t = strings.TrimSpace(rest)
			break
		}
	}
	if c, ok := canonicalType(t); ok {
		return c
	}
	return t
}

// matches reports whether t, as seen from the package here, is a channel of
// the declared element type, in any direction.
func (m chanMatcher) matches(t types.Type, here *types.Package) bool {
	if t == nil {
		return false
	}
	c, ok := t.Underlying().(*types.Chan)
	if !ok {
		return false
	}
	rel := m.owner
	if rel == nil {
		rel = here
	}
	for _, q := range []types.Qualifier{relativeTo(rel), (*types.Package).Name} {
		if s, ok := canonicalType(types.TypeString(c.Elem(), q)); ok && s == m.elem {
			return true
		}
	}
	return false
}

func (m chanMatcher) chanType() string { return "chan " + m.elem }

// checkMakesChannel: the owner makes a channel of the declared type.
func checkMakesChannel(u *unit, m chanMatcher) spore.Result {
	r := newResult(2, u, "owns channel "+m.name)
	if !find(u, func(n ast.Node, info *types.Info) bool {
		call, ok := n.(*ast.CallExpr)
		return ok && isBuiltin(info, call, "make") && m.matches(info.TypeOf(call), u.pkg.Types)
	}) {
		r.fail("no make(%s) found", m.chanType())
	}
	return r.Result
}

// checkSendsOnChannel: a sender sends on a channel of the declared type.
func checkSendsOnChannel(u *unit, m chanMatcher) spore.Result {
	r := newResult(2, u, "sends on channel "+m.name)
	if !find(u, func(n ast.Node, info *types.Info) bool {
		s, ok := n.(*ast.SendStmt)
		return ok && m.matches(info.TypeOf(s.Chan), u.pkg.Types)
	}) {
		r.fail("no send on a %s", m.chanType())
	}
	return r.Result
}

// checkReceivesFromChannel: a receiver receives from a channel of the
// declared type — with <-, in a select, or with range.
func checkReceivesFromChannel(u *unit, m chanMatcher) spore.Result {
	r := newResult(2, u, "receives from channel "+m.name)
	if !find(u, func(n ast.Node, info *types.Info) bool {
		switch n := n.(type) {
		case *ast.UnaryExpr:
			return n.Op == token.ARROW && m.matches(info.TypeOf(n.X), u.pkg.Types)
		case *ast.RangeStmt:
			return m.matches(info.TypeOf(n.X), u.pkg.Types)
		}
		return false
	}) {
		r.fail("no receive from a %s", m.chanType())
	}
	return r.Result
}

// checkClosesChannel: the closer closes a channel of the declared type.
func checkClosesChannel(u *unit, m chanMatcher) spore.Result {
	r := newResult(2, u, "closes channel "+m.name)
	if !find(u, func(n ast.Node, info *types.Info) bool {
		call, ok := n.(*ast.CallExpr)
		return ok && isBuiltin(info, call, "close") && len(call.Args) == 1 &&
			m.matches(info.TypeOf(call.Args[0]), u.pkg.Types)
	}) {
		r.fail("no close of a %s", m.chanType())
	}
	return r.Result
}

// find reports whether any node in the unit satisfies match.
func find(u *unit, match func(ast.Node, *types.Info) bool) bool {
	found := false
	inspect(u.pkg, func(n ast.Node) bool {
		if !found && n != nil && match(n, u.pkg.TypesInfo) {
			found = true
		}
		return !found
	})
	return found
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
