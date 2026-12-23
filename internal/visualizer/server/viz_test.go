package server

// feature: inspect-project — the decisions the page makes: which packages it
// marks as allowed to end the process, which packages a channel reaches, one
// node per goroutine, and a summary that counts every check. They run in
// viz.js, so this test runs the real viz.js under node; without node it is
// skipped, and says so.

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

type pageDecisions struct {
	NodeIDs        []string           `json:"nodeIds"`
	Unplaced       []string           `json:"unplaced"`
	Parents        map[string]string  `json:"parents"`
	Xs             map[string]float64 `json:"xs"`
	ExternalEdges  []string           `json:"externalEdges"`
	HandledBy      map[string]string  `json:"handledBy"`
	TerminatesAt   []string           `json:"terminatesAt"`
	Banner         string             `json:"banner"`
	ListsSporeWide bool               `json:"listsSporeWide"`
	ListsOpen      bool               `json:"listsOpen"`
}

type scenario struct {
	Spore   *spore.Spore   `json:"spore"`
	Results []spore.Result `json:"results"`
}

func runPage(t *testing.T, scenarios map[string]scenario) map[string]pageDecisions {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed, so the decisions in viz.js are not tested")
	}
	in, err := json.Marshal(scenarios)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, filepath.Join("testdata", "viz_harness.js"), filepath.Join("assets", "viz.js"))
	cmd.Stdin = bytes.NewReader(in)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	got := map[string]pageDecisions{}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("harness output: %v\n%s", err, out)
	}
	return got
}

func TestPageDecisions(t *testing.T) {
	cmds := []spore.Command{{Name: "run"}}
	got := runPage(t, map[string]scenario{
		"two entries": {Spore: &spore.Spore{
			App: "suite", Language: "golang",
			ErrorHandling: spore.ErrorHandling{TerminatesAt: "main"},
			Packages: []spore.Package{
				{Name: "app", Kind: "entry"}, {Name: "tool", Kind: "entry"},
				{Name: "lib"}, {Name: "helpers/main"},
			},
			ExternalChannels: []spore.ExternalChannel{
				{Name: "appcli", Type: "cli", HandledBy: "app", Commands: cmds},
				{Name: "bare", Type: "cli"},
				{Name: "metrics", Type: "http"},
			},
			Goroutines: []spore.Goroutine{
				{Name: "handleSignals", StartedBy: "app"},
				{Name: "handleSignals", StartedBy: "tool"},
			},
		}},
		"one entry": {Spore: &spore.Spore{
			App: "calc", Language: "golang",
			Packages:         []spore.Package{{Name: "calc", Kind: "entry"}, {Name: "parse"}},
			ExternalChannels: []spore.ExternalChannel{{Name: "cli", Type: "cli", Commands: cmds}},
		}},
		"go name": {Spore: &spore.Spore{
			App: "sc", Language: "golang",
			ErrorHandling: spore.ErrorHandling{TerminatesAt: "golang"},
			Packages:      []spore.Package{{Name: "sc", Kind: "entry"}, {Name: "verify/golang"}},
		}},
		"areas": {Spore: &spore.Spore{
			App: "calc", Language: "golang",
			Packages: []spore.Package{
				{Name: "calc", Kind: "entry", Imports: []string{"parser", "render"}},
				{Name: "lexer", Area: "parsing"},
				{Name: "render", Area: "output", Imports: []string{"types"}},
				{Name: "parser", Area: "parsing", Imports: []string{"lexer", "types"}},
				{Name: "types", Kind: "shared"},
			},
			Goroutines: []spore.Goroutine{{Name: "scan", StartedBy: "lexer"}},
		}},
		"library": {Spore: &spore.Spore{
			App: "lib", Language: "golang",
			ErrorHandling: spore.ErrorHandling{TerminatesAt: "main"},
			Packages:      []spore.Package{{Name: "a", Imports: []string{"b"}}, {Name: "b"}},
		}},
		"spore-wide failure": {
			Spore: &spore.Spore{App: "calc", Language: "golang", Packages: []spore.Package{{Name: "calc", Kind: "entry"}}},
			Results: []spore.Result{
				{Zoom: 1, Label: "calc — directory present", PackageName: "calc", OK: true},
				{Zoom: 0, Label: "spore.md — document present", OK: false, Issues: []string{"no spore.md"}},
			},
		},
		"all passing": {
			Spore:   &spore.Spore{App: "calc", Language: "golang", Packages: []spore.Package{{Name: "calc", Kind: "entry"}}},
			Results: []spore.Result{{Zoom: 1, Label: "calc — directory present", PackageName: "calc", OK: true}},
		},
		"seed": {
			Spore:   &spore.Spore{App: "calc", Language: "golang", Packages: []spore.Package{{Name: "calc", Kind: "entry"}}},
			Results: []spore.Result{{Zoom: 0, Label: "spore.md — no template placeholders left", OK: true, Notes: []string{"open in a seed: line 3: {{x}}"}}},
		},
	})

	two := got["two entries"]
	if !slices.Equal(two.TerminatesAt, []string{"pkg-app", "pkg-tool"}) {
		t.Errorf("terminates_at: main marks %v; want the two entry packages, not helpers/main", two.TerminatesAt)
	}
	if !slices.Equal(two.ExternalEdges, []string{"ech-appcli->pkg-app"}) {
		t.Errorf("channel edges %v; want only the declared ones", two.ExternalEdges)
	}
	if two.HandledBy["ech-appcli"] != "app" {
		t.Errorf("the cli channel's panel shows handled by %q", two.HandledBy["ech-appcli"])
	}
	for _, id := range []string{"gr-app/handleSignals", "gr-tool/handleSignals"} {
		if !slices.Contains(two.NodeIDs, id) {
			t.Errorf("no goroutine node %s in %v", id, two.NodeIDs)
		}
	}
	if one := got["one entry"]; !slices.Equal(one.ExternalEdges, []string{"ech-cli->pkg-calc"}) || one.HandledBy["ech-cli"] != "calc" {
		t.Errorf("one entry: edges %v, handled by %q; want the entry package", one.ExternalEdges, one.HandledBy["ech-cli"])
	}
	if goName := got["go name"]; !slices.Equal(goName.TerminatesAt, []string{"pkg-verify/golang"}) {
		t.Errorf("terminates_at: golang marks %v", goName.TerminatesAt)
	}
	areas := got["areas"]
	wantParents := map[string]string{
		"area-parsing": "app", "area-output": "app",
		"pkg-calc": "app", "pkg-types": "app",
		"pkg-lexer": "area-parsing", "pkg-parser": "area-parsing", "pkg-render": "area-output",
		"gr-lexer/scan": "area-parsing",
	}
	for id, want := range wantParents {
		if areas.Parents[id] != want {
			t.Errorf("areas: %s is drawn inside %q; want %q", id, areas.Parents[id], want)
		}
	}
	// The boxes must not overlap: every node of one block lies a full
	// column away from every node of another, whatever order the packages
	// were declared in
	block := func(id string) string {
		if p := areas.Parents[id]; p != "app" {
			return p
		}
		return "root"
	}
	for a, xa := range areas.Xs {
		for b, xb := range areas.Xs {
			if block(a) != block(b) && block(a) < block(b) && xa-xb < 200 && xb-xa < 200 {
				t.Errorf("areas: %s (x %v, in %s) and %s (x %v, in %s) are less than a column apart", a, xa, block(a), b, xb, block(b))
			}
		}
	}
	lib := got["library"]
	if len(lib.TerminatesAt) != 0 || slices.Contains(lib.NodeIDs, "core") {
		t.Errorf("library: marks %v, nodes %v", lib.TerminatesAt, lib.NodeIDs)
	}
	for name, d := range got {
		if len(d.Unplaced) > 0 {
			t.Errorf("%s: nodes without a position: %v", name, d.Unplaced)
		}
	}
	if f := got["spore-wide failure"]; !strings.Contains(f.Banner, "1 spore-wide check(s) failing") || !f.ListsSporeWide {
		t.Errorf("spore-wide failure: banner %q, listed %v", f.Banner, f.ListsSporeWide)
	}
	if p := got["all passing"]; !strings.Contains(p.Banner, "all checks passing") || p.ListsSporeWide {
		t.Errorf("all passing: banner %q, listed %v", p.Banner, p.ListsSporeWide)
	}
	if p := got["all passing"]; p.ListsOpen {
		t.Error("all passing: lists open notes it does not have")
	}
	if s := got["seed"]; !strings.Contains(s.Banner, "all checks passing") || !s.ListsOpen {
		t.Errorf("seed: banner %q, lists open %v; want a pass that lists what is open", s.Banner, s.ListsOpen)
	}
}
