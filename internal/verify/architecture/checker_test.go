package architecture

// feature: verify-project — zoom 0 acceptance criteria in architecture.md.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

const goodDoc = `# app — architecture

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
		Architecture: "architecture.md",
		Core:         spore.Core{Name: "app"},
		Packages:     []spore.Package{{Name: "loader"}},
		ExternalChannels: []spore.ExternalChannel{{
			Name:     "cli",
			Commands: []spore.Command{{Name: "load", Feature: "load-file"}},
			Routes:   []spore.Route{{Method: "GET", Path: "/", Feature: "load-file"}},
		}},
		Flows: []spore.Flow{{Name: "load", Feature: "load-file"}},
	}
}

func run(t *testing.T, doc string, s *spore.Spore) map[string][]string {
	t.Helper()
	root := t.TempDir()
	if doc != "" {
		if err := os.WriteFile(filepath.Join(root, "architecture.md"), []byte(doc), 0o644); err != nil {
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

func TestSkippedWithoutArchitectureField(t *testing.T) {
	s := baseSpore()
	s.Architecture = ""
	if got := (Checker{}).Run(s, t.TempDir()); got != nil {
		t.Fatalf("want no results, got %v", got)
	}
}

func TestMissingDocument(t *testing.T) {
	failed := run(t, "", baseSpore())
	if len(failed) != 1 {
		t.Fatalf("want only the presence check to fail, got %v", failed)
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
	s.ExternalChannels[0].Routes[0].Feature = "missing"
	failed := run(t, goodDoc, s)
	assertIssue(t, failed, `cli command "orphan" has no feature`)
	assertIssue(t, failed, `cli route GET / names feature "missing"`)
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
