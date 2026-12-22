package intent

// feature: verify-project — zoom 0 acceptance criteria in spore.md.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

const goodDoc = `# app

<!--
### commented-out: Must not count as a feature
## Decisions
-->

## Intent

Does a thing.

## Components

` + "`app`" + ` dispatches to ` + "`loader`" + `.

` + "```" + `
### fenced: Must not count either
` + "```" + `

## Features

### load-file: Load a file

Loads it.

### doc-only: Exists only in the document

## Decisions

- None yet.
`

func baseSpore() *spore.Spore {
	return &spore.Spore{
		Packages: []spore.Package{{Name: "app", Kind: "entry"}, {Name: "loader"}},
		ExternalChannels: []spore.ExternalChannel{{
			Name:     "cli",
			Commands: []spore.Command{{Name: "load", Feature: "load-file"}},
		}},
		Flows: []spore.Flow{{Name: "load", Feature: "load-file"}},
	}
}

func run(t *testing.T, doc string, s *spore.Spore) map[string][]string {
	t.Helper()
	root := t.TempDir()
	if doc != "" {
		if err := os.WriteFile(filepath.Join(root, "spore.md"), []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	failed := map[string][]string{}
	for _, r := range (Checker{}).Run(s, root) {
		if r.Zoom != 0 {
			t.Errorf("%q reported at zoom %d, want 0", r.Label, r.Zoom)
		}
		if !r.OK {
			failed[r.Label] = r.Issues
		}
	}
	return failed
}

func TestPassesWhenSporeAndDocumentAgree(t *testing.T) {
	if failed := run(t, goodDoc, baseSpore()); len(failed) > 0 {
		t.Fatalf("unexpected failures: %v", failed)
	}
}

// Describe heads each level in the report, so it must describe exactly the
// levels Run reports at: zoom 0.
func TestDescribesOnlyZoom0(t *testing.T) {
	for zoom := 0; zoom <= 3; zoom++ {
		if described := (Checker{}).Describe(zoom) != ""; described != (zoom == 0) {
			t.Errorf("zoom %d described: %v", zoom, described)
		}
	}
}

// A spore is both halves: without spore.md, zoom 0 fails, with one issue
// that says what is missing, rather than skipping the checks.
func TestMissingDocumentFails(t *testing.T) {
	results := (Checker{}).Run(baseSpore(), t.TempDir())
	if len(results) != 1 || results[0].OK || results[0].Label != "spore.md — document present" {
		t.Fatalf("want one failing presence check, got %v", results)
	}
	if len(results[0].Issues) != 1 || !strings.Contains(results[0].Issues[0], "no spore.md in the project root") {
		t.Errorf("issue does not say what is missing: %v", results[0].Issues)
	}
}

func TestMissingSection(t *testing.T) {
	doc := strings.Replace(goodDoc, "## Intent", "## Purpose", 1)
	assertIssue(t, run(t, doc, baseSpore()), `missing section "## Intent"`)
}

func TestCommentedAndFencedHeadingsAreIgnored(t *testing.T) {
	s := baseSpore()
	s.Flows = append(s.Flows, spore.Flow{Name: "x", Feature: "commented-out"}, spore.Flow{Name: "y", Feature: "fenced"})
	failed := run(t, goodDoc, s)
	assertIssue(t, failed, `flow "x" names feature "commented-out"`)
	assertIssue(t, failed, `flow "y" names feature "fenced"`)
}

func TestBadAndDuplicateFeatureHeadings(t *testing.T) {
	doc := strings.Replace(goodDoc, "### doc-only: Exists only in the document",
		"### Load_File: Bad id\n\n### load-file: Duplicate\n\n### No id here", 1)
	failed := run(t, doc, baseSpore())
	assertIssue(t, failed, `feature id "Load_File" must be lower-case kebab-case`)
	assertIssue(t, failed, `feature id "load-file" declared more than once`)
	assertIssue(t, failed, `feature heading "### No id here"`)
}

func TestUndescribedPackage(t *testing.T) {
	s := baseSpore()
	s.Packages = append(s.Packages, spore.Package{Name: "verify/golang"})
	assertIssue(t, run(t, goodDoc, s), `package "verify/golang" is not named`)
}

func TestEntryPointsNeedDocumentedFeatures(t *testing.T) {
	s := baseSpore()
	s.ExternalChannels[0].Commands = append(s.ExternalChannels[0].Commands, spore.Command{Name: "orphan"})
	failed := run(t, goodDoc, s)
	assertIssue(t, failed, `cli command "orphan" has no feature`)
}

func TestPlaceholdersLeftByTheTemplate(t *testing.T) {
	doc := strings.Replace(goodDoc, "Does a thing.", "{{What this app is for.}}\n\n`{{in code}}` and {{another}}", 1)
	doc = strings.Replace(doc, "### load-file: Load a file", "### load-file: {{Title}}", 1)
	s := baseSpore()
	s.Description = "{{One line.}}"
	failed := run(t, doc, s)
	assertIssue(t, failed, "{{What this app is for.}}")
	assertIssue(t, failed, "{{another}}")
	assertIssue(t, failed, ": {{Title}}")
	assertIssue(t, failed, "spore.yaml description: {{One line.}}")
	for _, issues := range failed {
		for _, issue := range issues {
			if strings.Contains(issue, "in code") {
				t.Errorf("a placeholder inside a code span was reported: %s", issue)
			}
		}
	}
}

func TestPlaceholdersInCommentsAndFencesAreIgnored(t *testing.T) {
	doc := strings.Replace(goodDoc, "### commented-out: Must not count as a feature", "{{in a comment}}", 1)
	doc = strings.Replace(doc, "### fenced: Must not count either", "{{in a fence}}", 1)
	if failed := run(t, doc, baseSpore()); len(failed) > 0 {
		t.Fatalf("unexpected failures: %v", failed)
	}
}

func assertIssue(t *testing.T, failed map[string][]string, want string) {
	t.Helper()
	for _, issues := range failed {
		for _, issue := range issues {
			if strings.Contains(issue, want) {
				return
			}
		}
	}
	t.Errorf("no issue containing %q; failures: %v", want, failed)
}

// feature: verify-project — a language's checker reads the components, what
// each feature serves, and the dependencies; code and comments do not count.
func TestReadServes(t *testing.T) {
	root := t.TempDir()
	doc := `# app

## Intent

x

## Components

` + "`Book` and `Loan`." + `

## Features

### browse: Browse

**Serves.** ` + "`books#index`, `books#show`,\n`GET /old`" + `

Not served: ` + "`authors#index`" + `.

### lend: Lend

<!-- **Serves.** ` + "`hidden#x`" + ` -->

**Flow.** x

## Dependencies

- ` + "`rails`, `pagy`" + ` — why.
`
	if err := os.WriteFile(filepath.Join(root, "spore.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Components["Book"] || !d.Components["Loan"] || len(d.Components) != 2 {
		t.Errorf("components %v", d.Components)
	}
	if !d.Dependencies["rails"] || !d.Dependencies["pagy"] || len(d.Dependencies) != 2 {
		t.Errorf("dependencies %v", d.Dependencies)
	}
	if len(d.Features) != 2 || strings.Join(d.Features[0].Serves, ",") != "books#index,books#show,GET /old" || len(d.Features[1].Serves) != 0 {
		t.Errorf("features %+v", d.Features)
	}
}
