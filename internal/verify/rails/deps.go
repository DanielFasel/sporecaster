package rails

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkDependencies: the gems the Gemfile names are exactly the dependencies
// spore.yaml declares, both ways. Gemfile.lock's DEPENDENCIES section lists
// them, so this needs no boot, and runs even when the app does not start.
func checkDependencies(s *spore.Spore, root string) spore.Result {
	r := spore.Result{Zoom: 2, Label: "dependencies — the Gemfile's gems", OK: true}
	fail := func(format string, args ...any) {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf(format, args...))
	}
	locked, err := lockedDependencies(filepath.Join(root, "Gemfile.lock"))
	if err != nil {
		fail("%v", err)
		return r
	}
	declared := map[string]bool{}
	for _, d := range s.Dependencies {
		declared[d] = true
		if !locked[d] {
			fail("%s: declared, but the Gemfile does not name it", d)
		}
	}
	for name := range locked {
		if !declared[name] {
			fail("%s: in the Gemfile, but not declared under dependencies", name)
		}
	}
	sort.Strings(r.Issues)
	return r
}

// lockedDependencies reads the DEPENDENCIES section of a Gemfile.lock: one
// gem per line, indented two spaces, with its version constraints in
// parentheses and a "!" for a gem from a git or path source.
func lockedDependencies(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading Gemfile.lock: %w", err)
	}
	gems := map[string]bool{}
	in, found := false, false
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "DEPENDENCIES":
			in, found = true, true
		case in && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
			name, _, _ := strings.Cut(strings.TrimSpace(line), " ")
			gems[strings.TrimSuffix(name, "!")] = true
		case in:
			in = false
		}
	}
	if !found {
		return nil, fmt.Errorf("Gemfile.lock has no DEPENDENCIES section")
	}
	return gems, nil
}
