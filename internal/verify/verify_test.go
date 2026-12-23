package verify

// feature: verify-project — the report: every check grouped by zoom level,
// under a heading the checker describes, ending in the overall verdict.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// fake is a Checker with canned results and descriptions.
type fake struct {
	results      []spore.Result
	descriptions map[int]string
}

func (f fake) Run(*spore.Spore, string) []spore.Result { return f.results }
func (f fake) Describe(zoom int) string                { return f.descriptions[zoom] }

func report(t *testing.T, c Checker) (string, bool) {
	t.Helper()
	var out bytes.Buffer
	pass := Run(c, &spore.Spore{}, ".", &out)
	return out.String(), pass
}

func TestReportGroupsByZoomUnderTheCheckersDescription(t *testing.T) {
	c := fake{
		results: []spore.Result{
			{Zoom: 2, Label: "imports", OK: false, Issues: []string{"declared but missing in code: ops"}},
			{Zoom: 0, Label: "sections", OK: true},
		},
		descriptions: map[int]string{0: "Intent things.", 2: "Connection things."},
	}
	out, pass := report(t, c)
	if pass {
		t.Error("a failing check must fail the run")
	}
	for _, want := range []string{
		"Zoom 0 — intent\n  Intent things.\n\n  ok   sections\n",
		"Zoom 2 — connections\n  Connection things.\n\n  FAIL imports\n         declared but missing in code: ops\n",
		"spore verification failed\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "Zoom 0") > strings.Index(out, "Zoom 2") {
		t.Errorf("levels out of order:\n%s", out)
	}
}

func TestReportPassesAndOmitsMissingDescriptions(t *testing.T) {
	out, pass := report(t, fake{results: []spore.Result{{Zoom: 1, Label: "dir", OK: true}}})
	if !pass || !strings.HasSuffix(out, "spore verified: all checks passed\n") {
		t.Errorf("want a pass:\n%s", out)
	}
	if !strings.Contains(out, "Zoom 1 — skeleton\n\n  ok   dir\n") {
		t.Errorf("a level without a description gets no description line:\n%s", out)
	}
}

// What a passing check leaves open is listed under it, fails nothing, and
// is counted in the verdict.
func TestReportListsNotesAndCountsThem(t *testing.T) {
	out, pass := report(t, fake{results: []spore.Result{{Zoom: 0, Label: "placeholders", OK: true, Notes: []string{"open in a seed: line 3: {{x}}"}}}})
	if !pass {
		t.Error("a note must not fail the run")
	}
	for _, want := range []string{
		"  ok   placeholders\n         open in a seed: line 3: {{x}}\n",
		"spore verified: all checks passed, 1 left open (listed above)\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
}

func TestCombineRunsAndDescribesEveryChecker(t *testing.T) {
	a := fake{results: []spore.Result{{Label: "a"}}, descriptions: map[int]string{0: "A."}}
	b := fake{results: []spore.Result{{Label: "b"}}, descriptions: map[int]string{0: "B.", 1: "B one."}}
	c := Combine(a, b)
	if got := c.Run(nil, ""); len(got) != 2 || got[0].Label != "a" || got[1].Label != "b" {
		t.Errorf("results not concatenated in order: %v", got)
	}
	if got := c.Describe(0); got != "A. B." {
		t.Errorf("Describe(0) = %q", got)
	}
	if got := c.Describe(1); got != "B one." {
		t.Errorf("Describe(1) = %q", got)
	}
	if got := c.Describe(3); got != "" {
		t.Errorf("Describe(3) = %q, want empty", got)
	}
}
