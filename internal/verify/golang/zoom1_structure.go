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

// checkPackage: the build system finds a Go package in the unit's directory,
// with the package name spore.yaml expects, and it loads and type-checks.
// Files a build tag excludes do not count, as they do not for `go build`.
func checkPackage(u *unit) spore.Result {
	r := newResult(1, u, "Go package "+u.goName+", type-checks")
	if u.pkg == nil {
		r.fail("no Go package in %s", u.rel)
		return r.Result
	}
	if u.pkg.Name != "" && u.pkg.Name != u.goName {
		r.fail("package %s, want %s", u.pkg.Name, u.goName)
	}
	for _, e := range errorsOf(u.pkg, 5) {
		r.fail("%s", e)
	}
	return r.Result
}
