package golang

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkDir: the unit's directory exists and holds every file spore.yaml
// declares for it.
func checkDir(u *unit, root string) spore.Result {
	label := "directory present"
	if len(u.files) > 0 {
		label = fmt.Sprintf("directory present, %d file(s) declared", len(u.files))
	}
	r := newResult(1, u, label)
	dir := filepath.Join(root, filepath.FromSlash(u.rel))
	if !dirExists(dir) {
		r.fail("directory not found: %s", u.rel)
		return r.Result
	}
	for _, f := range u.files {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f.Name))); err != nil {
			r.fail("missing file: %s", f.Name)
		}
	}
	return r.Result
}

// checkAllDeclared: every Go package in the module is a package of the
// spore. A package only the code knows about is how a codebase most often
// outgrows its spore: added and imported without anyone deciding it.
func checkAllDeclared(mod *module, byImportPath map[string]*unit) spore.Result {
	r := spore.Result{Zoom: 1, Label: "every Go package in the module is declared in spore.yaml", OK: true}
	for _, p := range mod.own() {
		if _, ok := byImportPath[p.PkgPath]; !ok {
			hint := ""
			if p.Name == "main" {
				hint = " — a main package is declared with kind: entry"
			}
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s (package %s) is not declared%s", mod.rel(p.PkgPath), p.Name, hint))
		}
	}
	return r
}

// checkPackage: the build system finds a Go package in the unit's directory,
// with the package name spore.yaml expects, and it loads and type-checks.
// Files a build tag excludes do not count, as they do not for `go build`.
func checkPackage(u *unit) spore.Result {
	r := newResult(1, u, "Go package "+u.goName+", type-checks")
	if u.pkg == nil {
		r.fail("no Go package in %s", u.rel)
		return r.Result
	}
	// kind: entry and package main go together, both ways; any other package
	// has the Go name its spore name ends in.
	switch name := u.pkg.Name; {
	case name == "":
	case u.entry && name != "main":
		r.fail("package %s, want main — kind: entry is a main package", name)
	case !u.entry && name == "main":
		r.fail("package main — a main package is declared with kind: entry")
	case !u.entry && u.goName == "main":
		r.fail("package %s — a name ending in main is for a main package, declared with kind: entry; name this one after its package clause", name)
	case name != u.goName:
		r.fail("package %s, want %s", name, u.goName)
	}
	for _, e := range errorsOf(u.pkg, 5) {
		r.fail("%s", e)
	}
	return r.Result
}
