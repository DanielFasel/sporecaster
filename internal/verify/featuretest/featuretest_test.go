package featuretest

// feature: verify-project — every feature is checked by a test that names
// it, and every feature a test names is in spore.md, in Go and in Ruby.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func doc(ids ...string) *intent.Document {
	d := &intent.Document{}
	for _, id := range ids {
		d.Features = append(d.Features, intent.Feature{ID: id})
	}
	return d
}

func TestEveryFeatureHasATestBothWays(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"calc/calc_test.go":    "package calc\n\n// feature: evaluate — sums and products\n",
		"calc/parse_test.go":   "package calc\n\n//feature: evaluate, parse-input\n// feature: ghost\n",
		"calc/calc.go":         "package calc\n\n// feature: not-a-test-file\n",
		"testdata/x/x_test.go": "package x\n\n// feature: fixture-feature\n",
		"vendor/y/y_test.go":   "package y\n\n// feature: vendored\n",
	})
	r := Check(doc("evaluate", "parse-input", "history"), nil, root, 2, Go)
	if r.OK {
		t.Fatal("passed with a feature no test names and a tag naming no feature")
	}
	want := []string{
		"calc/parse_test.go:4: names feature \"ghost\", which spore.md does not have",
		"history: no test names this feature — add a `// feature: history` comment to the tests that check it",
	}
	if !slices.Equal(r.Issues, want) {
		t.Errorf("issues:\n%s\nwant:\n%s", strings.Join(r.Issues, "\n"), strings.Join(want, "\n"))
	}
	if r.Zoom != 2 || r.Label != Label {
		t.Errorf("zoom %d, label %q", r.Zoom, r.Label)
	}
}

func TestRubyTestsAndSpecs(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"test/system/loans_test.rb":      "# feature: lend-book\nclass LoansTest; end\n",
		"spec/requests/books_spec.rb":    "  # feature: browse-catalogue — the list\n",
		"app/models/book.rb":             "# feature: browse-catalogue\n",
		"test/test_helper.rb":            "# feature: helper-is-not-a-test\n",
		"test/javascript/picker.test.js": "// feature: lend-book\n",
	})
	tags, err := Find(root, Ruby)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || !slices.Equal(tags["lend-book"], []string{"test/system/loans_test.rb:1"}) ||
		!slices.Equal(tags["browse-catalogue"], []string{"spec/requests/books_spec.rb:1"}) {
		t.Errorf("tags %v", tags)
	}
	if r := Check(doc("lend-book", "browse-catalogue"), nil, root, 2, Ruby); !r.OK {
		t.Errorf("issues: %v", r.Issues)
	}
}

func TestIDs(t *testing.T) {
	for in, want := range map[string][]string{
		" a":                     {"a"},
		" a, b-2 — what it does": {"a", "b-2"},
		" a , b":                 {"a", "b"},
		" A":                     nil,
		" a b":                   {"a"},
	} {
		if got := ids(in); !slices.Equal(got, want) {
			t.Errorf("ids(%q) = %v, want %v", in, got, want)
		}
	}
}
