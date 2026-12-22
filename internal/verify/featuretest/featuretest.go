// Package featuretest ties the features in spore.md to the tests that check
// them. A test says which feature it checks with a comment at the start of
// a line — `// feature: verify-project` in Go, `# feature: lend-book` in
// Ruby — naming one feature, or several separated by commas, optionally
// followed by what it checks. The check runs both ways: every feature has
// at least one test that names it, and every name a test gives is a
// feature in spore.md.
//
// A spore states what each feature must do, and the project's own tests
// check it: the spore does not repeat the tests, and the tag is the link
// between them.
package featuretest

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

// Lang says where a language keeps its tests and how it comments.
type Lang struct {
	// Comment is the line comment marker the tag follows: "//" or "#".
	Comment string
	// IsTest reports whether the file at rel, slash-separated and relative
	// to the root, is a test file.
	IsTest func(rel string) bool
}

// Go: every _test.go file in the module.
var Go = Lang{Comment: "//", IsTest: func(rel string) bool { return strings.HasSuffix(rel, "_test.go") }}

// Ruby: Minitest's test/**/*_test.rb and RSpec's spec/**/*_spec.rb.
var Ruby = Lang{Comment: "#", IsTest: func(rel string) bool {
	return (strings.HasPrefix(rel, "test/") && strings.HasSuffix(rel, "_test.rb")) ||
		(strings.HasPrefix(rel, "spec/") && strings.HasSuffix(rel, "_spec.rb"))
}}

// skipped are directories never searched for tests: another project's
// files (testdata holds fixtures, which have tests of their own), what a
// package manager installed, and what tools write.
var skipped = map[string]bool{"testdata": true, "vendor": true, "node_modules": true, "tmp": true, "log": true}

// Label is the result's label, the same for every language.
const Label = "features — each checked by a test that names it, both ways"

// Check reads the tags in the project's test files and compares them with
// the features of doc, reporting the result at zoom.
func Check(doc *intent.Document, docErr error, root string, zoom int, lang Lang) spore.Result {
	r := spore.Result{Zoom: zoom, Label: Label, OK: true}
	fail := func(format string, args ...any) {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf(format, args...))
	}
	if docErr != nil {
		fail("reading spore.md: %v", docErr)
		return r
	}
	tags, err := Find(root, lang)
	if err != nil {
		fail("reading the tests: %v", err)
		return r
	}
	known := map[string]bool{}
	for _, f := range doc.Features {
		known[f.ID] = true
		if len(tags[f.ID]) == 0 {
			fail("%s: no test names this feature — add a `%s feature: %s` comment to the tests that check it", f.ID, lang.Comment, f.ID)
		}
	}
	for id, places := range tags {
		if !known[id] {
			for _, p := range places {
				fail("%s: names feature %q, which spore.md does not have", p, id)
			}
		}
	}
	sort.Strings(r.Issues)
	return r
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*`)

// Find returns, for each feature id the test files name, where they name
// it, as file:line.
func Find(root string, lang Lang) (map[string][]string, error) {
	tags := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if path != root && (skipped[name] || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !lang.IsTest(rel) {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for n := 1; sc.Scan(); n++ {
			line := strings.TrimSpace(sc.Text())
			// "#feature:" and "//  feature:" count too: only the words matter.
			if !strings.HasPrefix(line, lang.Comment) {
				continue
			}
			rest := strings.TrimSpace(strings.TrimPrefix(line, lang.Comment))
			if !strings.HasPrefix(rest, "feature:") {
				continue
			}
			for _, id := range ids(strings.TrimPrefix(rest, "feature:")) {
				tags[id] = append(tags[id], fmt.Sprintf("%s:%d", rel, n))
			}
		}
		return sc.Err()
	})
	return tags, err
}

// ids reads "a, b — what it checks" as [a b]: ids separated by commas, up
// to the first word that is not one.
func ids(s string) []string {
	var out []string
	for {
		s = strings.TrimLeft(s, " \t")
		id := idPattern.FindString(s)
		if id == "" {
			return out
		}
		out = append(out, id)
		s = strings.TrimLeft(s[len(id):], " \t")
		if !strings.HasPrefix(s, ",") {
			return out
		}
		s = s[1:]
	}
}
