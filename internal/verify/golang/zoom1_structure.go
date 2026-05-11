package golang

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
)

func checkDir(label, dir string, files []spore.File) verify.Result {
	suffix := "directory present"
	if len(files) > 0 {
		suffix = fmt.Sprintf("directory present, %d file(s) declared", len(files))
	}
	r := verify.Result{Zoom: 1, Label: fmt.Sprintf("%s — %s", label, suffix), OK: true}

	if !dirExists(dir) {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("directory not found: %s", dir))
		return r
	}

	for _, f := range files {
		if _, err := os.Stat(filepath.Join(dir, f.Name)); os.IsNotExist(err) {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("missing file: %s", f.Name))
		}
	}

	return r
}

func checkPkgDecl(label, dir, want string) verify.Result {
	r := verify.Result{Zoom: 1, Label: fmt.Sprintf("%s — package declaration: %s", label, want), OK: true}

	entries, err := os.ReadDir(dir)
	if err != nil {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf("cannot read directory: %v", err))
		return r
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: cannot open: %v", e.Name(), err))
			continue
		}
		declared, found := readPkgDecl(f)
		f.Close()

		if !found {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: no package declaration", e.Name()))
			continue
		}
		if declared != want {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: package %s, want %s", e.Name(), declared, want))
		}
	}

	return r
}
