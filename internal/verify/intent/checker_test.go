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

// notesOf runs the checks and returns every note a passing check left.
func notesOf(t *testing.T, root string, s *spore.Spore) []string {
	t.Helper()
	var notes []string
	for _, r := range (Checker{}).Run(s, root) {
		notes = append(notes, r.Notes...)
	}
	return notes
}

func writeDoc(t *testing.T, doc string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "spore.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// A seed keeps its placeholders as open questions: zoom 0 passes and lists
// them, the app's description included when the root is the seed.
func TestSeedKeepsItsPlaceholdersAsNotes(t *testing.T) {
	doc := strings.Replace(goodDoc, "# app\n", "# app\n\nStatus: **seed** — drafted from the code.\n", 1)
	doc = strings.Replace(doc, "Does a thing.", "{{Who uses it, and why.}}", 1)
	s := baseSpore()
	s.Description = "{{One line.}}"
	if failed := run(t, doc, s); len(failed) > 0 {
		t.Fatalf("a seed's placeholders must not fail: %v", failed)
	}
	notes := strings.Join(notesOf(t, writeDoc(t, doc), s), "\n")
	for _, want := range []string{"open in a seed: line 12: {{Who uses it, and why.}}", "open in a seed: spore.yaml description: {{One line.}}"} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q:\n%s", want, notes)
		}
	}
}

// The status is decided by the placeholders: a seed with none left is
// complete, and a status sporecaster does not know is a mistake.
func TestSeedStatusMatchesThePlaceholders(t *testing.T) {
	doc := strings.Replace(goodDoc, "# app\n", "# app\n\nStatus: **seed**\n", 1)
	assertIssue(t, run(t, doc, baseSpore()), "line 3: Status says seed, but no placeholder is left")
	doc = strings.Replace(goodDoc, "# app\n", "# app\n\nStatus: **current**\n", 1)
	assertIssue(t, run(t, doc, baseSpore()), `line 3: Status "current" is not one sporecaster knows`)
	// A Status line inside a section is prose, not the file's status.
	doc = strings.Replace(goodDoc, "Does a thing.", "Status: **whatever** in passing.", 1)
	if failed := run(t, doc, baseSpore()); len(failed) > 0 {
		t.Fatalf("a Status line under a section must not count: %v", failed)
	}
}

// A feature on its way out names the feature replacing it: declared, not
// itself, and not on its way out too.
func TestSupersededNamesItsReplacement(t *testing.T) {
	ok := strings.Replace(goodDoc, "### doc-only: Exists only in the document",
		"### doc-only: Exists only in the document\n\n**Superseded by** `load-file` — loading covers it.", 1)
	if failed := run(t, ok, baseSpore()); len(failed) > 0 {
		t.Fatalf("a feature superseded by a declared one must pass: %v", failed)
	}
	for by, want := range map[string]string{
		"**Superseded by** `nowhere`.":  `feature "doc-only" is superseded by "nowhere", which is not declared`,
		"**Superseded by** `doc-only`.": `feature "doc-only" is superseded by itself`,
		"**Superseded by** the loader.": `feature "doc-only": its **Superseded by** line names no feature in backticks`,
	} {
		doc := strings.Replace(goodDoc, "### doc-only: Exists only in the document", "### doc-only: Exists only in the document\n\n"+by, 1)
		assertIssue(t, run(t, doc, baseSpore()), want)
	}
	chain := strings.Replace(goodDoc, "### load-file: Load a file\n", "### load-file: Load a file\n\n**Superseded by** `doc-only`.\n", 1)
	chain = strings.Replace(chain, "### doc-only: Exists only in the document", "### doc-only: Exists only in the document\n\n**Superseded by** `load-file`.", 1)
	assertIssue(t, run(t, chain, baseSpore()), `superseded by "load-file", which is superseded too`)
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

const splitRoot = `# calc

## Intent

Evaluates arithmetic.

## Components

` + "`calc` dispatches." + `

## Areas

- ` + "`parsing`" + ` — turning text into values, as ` + "`parse`" + ` reads it.

## Features

### version: Print the version

## Dependencies

- ` + "`yaml`" + ` — reads the spore.
`

const parsingArea = `# parsing

## Intent

Turns typed text into a value.

## Components

` + "`parse` reads expressions." + `

## Features

### evaluate: Evaluate an expression
`

func splitSpore() *spore.Spore {
	return &spore.Spore{
		Packages: []spore.Package{{Name: "calc", Kind: "entry"}, {Name: "parse", Area: "parsing"}},
		ExternalChannels: []spore.ExternalChannel{{Name: "cli", Commands: []spore.Command{
			{Name: "version", Feature: "version"},
			{Name: "eval", Feature: "evaluate", Area: "parsing"},
			{Name: "about", Feature: "version", Area: "parsing"}, // a root feature, from an area
		}}},
		Flows: []spore.Flow{{Name: "evaluate", Feature: "evaluate", Area: "parsing"}},
	}
}

// runSplit writes the root spore.md and the files under spore/, and runs
// the checker.
func runSplit(t *testing.T, rootDoc string, files map[string]string, s *spore.Spore) map[string][]string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "spore.md"), []byte(rootDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "spore"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, "spore", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	failed := map[string][]string{}
	for _, r := range (Checker{}).Run(s, root) {
		if !r.OK {
			failed[r.Label] = r.Issues
		}
	}
	return failed
}

// feature: verify-project — a spore split into areas passes when the root
// lists its areas, each area describes its own parts and features, and its
// entry points serve its own features or the root's.
func TestSplitPasses(t *testing.T) {
	if failed := runSplit(t, splitRoot, map[string]string{"parsing.md": parsingArea, "parsing.yaml": ""}, splitSpore()); len(failed) > 0 {
		t.Errorf("unexpected failures: %v", failed)
	}
}

func TestAreasListedAreTheAreaFiles(t *testing.T) {
	root := strings.Replace(splitRoot, "- `parsing`", "- `ghost` — nowhere.\n- `parsing`", 1)
	failed := runSplit(t, root, map[string]string{"parsing.md": parsingArea, "extra.md": parsingArea, "Bad_Name.md": parsingArea, "orphan.yaml": ""}, splitSpore())
	assertIssue(t, failed, `area "ghost" is listed under "## Areas", but there is no spore/ghost.md`)
	assertIssue(t, failed, `spore/extra.md is not listed under "## Areas" in spore.md`)
	assertIssue(t, failed, `spore/Bad_Name.md: an area's name is lower-case kebab-case`)
	assertIssue(t, failed, `spore/orphan.yaml has no spore/orphan.md`)
}

func TestAreaDescribesItsOwnParts(t *testing.T) {
	root := strings.Replace(splitRoot, "`calc` dispatches.", "`calc` dispatches to `parse`.", 1)
	area := strings.Replace(parsingArea, "`parse` reads expressions.", "Reads expressions.", 1)
	failed := runSplit(t, root, map[string]string{"parsing.md": area}, splitSpore())
	assertIssue(t, failed, `package "parse" is not named in "## Components" of spore/parsing.md`)
}

func TestEntryPointServesAFeatureOfItsOwnArea(t *testing.T) {
	s := splitSpore()
	s.ExternalChannels[0].Commands[0].Feature = "evaluate" // a root command, an area's feature
	failed := runSplit(t, splitRoot, map[string]string{"parsing.md": parsingArea}, s)
	assertIssue(t, failed, `cli command "version" names feature "evaluate", which is in spore/parsing.md: an entry point lives in its feature's area`)
	for _, issues := range failed {
		for _, i := range issues {
			if strings.Contains(i, `"about"`) {
				t.Errorf("an area's entry point may serve a root feature: %s", i)
			}
		}
	}
}

func TestAreaSectionsIDsAndPlaceholders(t *testing.T) {
	area := strings.Replace(parsingArea, "### evaluate: Evaluate an expression", "### version: Again\n\n{{left over}}", 1)
	area = strings.Replace(area, "## Intent", "## Purpose", 1)
	failed := runSplit(t, strings.Replace(splitRoot, "## Areas", "## Map", 1), map[string]string{"parsing.md": area}, &spore.Spore{})
	assertIssue(t, failed, `missing section "## Areas"`)
	assertIssue(t, failed, `spore/parsing.md: missing section "## Intent"`)
	assertIssue(t, failed, `spore/parsing.md: feature id "version" declared more than once (also in spore.md)`)
	assertIssue(t, failed, `spore/parsing.md: line 15: {{left over}}`)
}

// Seeds are per file: an area may be a seed while the root and the other
// areas are complete, and its placeholders do not excuse anyone else's.
func TestSeedIsPerFile(t *testing.T) {
	seed := strings.Replace(parsingArea, "## Intent", "Status: **seed**\n\n## Intent", 1)
	seed = strings.Replace(seed, "## Components", "{{Why it is an area.}}\n\n## Components", 1)
	if failed := runSplit(t, splitRoot, map[string]string{"parsing.md": seed}, splitSpore()); len(failed) > 0 {
		t.Fatalf("a seed area must pass: %v", failed)
	}
	root := strings.Replace(splitRoot, "## Areas", "{{Not a seed.}}\n\n## Areas", 1)
	failed := runSplit(t, root, map[string]string{"parsing.md": seed}, splitSpore())
	assertIssue(t, failed, "{{Not a seed.}}")
	for _, issues := range failed {
		for _, issue := range issues {
			if strings.Contains(issue, "Why it is an area") {
				t.Errorf("a seed area's placeholder was reported as an issue: %s", issue)
			}
		}
	}
}

func TestDependencyListedOnce(t *testing.T) {
	area := parsingArea + "\n## Dependencies\n\n- `yaml` — again.\n"
	failed := runSplit(t, splitRoot, map[string]string{"parsing.md": area}, splitSpore())
	assertIssue(t, failed, `yaml: listed under "## Dependencies" in spore.md and spore/parsing.md`)
}

// A language's checker reads every file of a split spore as one.
func TestReadJoinsTheAreas(t *testing.T) {
	root := t.TempDir()
	area := parsingArea + "\n**Serves.** `parse#show`\n\n## Dependencies\n\n- `pagy` — pages.\n"
	for path, content := range map[string]string{"spore.md": splitRoot, "spore/parsing.md": area} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Components["calc"] || !d.Components["parse"] || !d.Dependencies["yaml"] || !d.Dependencies["pagy"] {
		t.Errorf("components %v, dependencies %v", d.Components, d.Dependencies)
	}
	if len(d.Features) != 2 || d.Features[1].ID != "evaluate" || strings.Join(d.Features[1].Serves, ",") != "parse#show" {
		t.Errorf("features %+v", d.Features)
	}
}
