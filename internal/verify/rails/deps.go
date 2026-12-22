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
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

// checkDependencies: the gems the Gemfile names are exactly the gems listed
// under Dependencies in spore.md, both ways, so none arrives without a
// stated reason and none is listed after it has gone. Gemfile.lock's
// DEPENDENCIES section lists them, so this needs no boot, and runs even when
// the app does not start.
func checkDependencies(doc *intent.Document, docErr error, root string) spore.Result {
	r := spore.Result{Zoom: 2, Label: "dependencies — the Gemfile's gems, listed under Dependencies", OK: true}
	fail := func(format string, args ...any) {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf(format, args...))
	}
	if docErr != nil {
		fail("reading spore.md: %v", docErr)
		return r
	}
	locked, err := lockedDependencies(filepath.Join(root, "Gemfile.lock"))
	if err != nil {
		fail("%v", err)
		return r
	}
	for name := range doc.Dependencies {
		if !locked[name] {
			fail("%s: listed under \"## Dependencies\" in spore.md, but the Gemfile does not name it", name)
		}
	}
	for name := range locked {
		if !doc.Dependencies[name] {
			fail("%s: in the Gemfile, but not listed under \"## Dependencies\" in spore.md, with why it is there", name)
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
