// Package verify owns the Checker interface — the extension point for new
// languages — and the report verify prints. It knows nothing about any
// language: each checker runs its own checks and describes its own levels.
package verify

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// Checker checks a project against its spore. Each language has one, and so
// do the intent checks.
type Checker interface {
	// Run checks the project rooted at root against s.
	Run(s *spore.Spore, root string) []spore.Result
	// Describe says what the checker checks at zoom, for the heading of
	// that level in the report, or "" if it reports nothing there.
	Describe(zoom int) string
}

// Combine returns a Checker that runs each of checkers in order and
// concatenates their results and their descriptions. main uses it to run
// the language checker alongside the language-independent intent checker.
func Combine(checkers ...Checker) Checker {
	return combined(checkers)
}

type combined []Checker

func (c combined) Run(s *spore.Spore, root string) []spore.Result {
	var results []spore.Result
	for _, checker := range c {
		results = append(results, checker.Run(s, root)...)
	}
	return results
}

func (c combined) Describe(zoom int) string {
	var parts []string
	for _, checker := range c {
		if d := checker.Describe(zoom); d != "" {
			parts = append(parts, d)
		}
	}
	return strings.Join(parts, " ")
}

// Run runs checker against s rooted at root, writes the results to out
// grouped by zoom level, shallowest first, and reports whether every check
// passed.
func Run(checker Checker, s *spore.Spore, root string, out io.Writer) bool {
	results := checker.Run(s, root)

	seen := map[int]bool{}
	var zooms []int
	for _, r := range results {
		if !seen[r.Zoom] {
			seen[r.Zoom] = true
			zooms = append(zooms, r.Zoom)
		}
	}
	sort.Ints(zooms)

	pass := true
	open := 0
	for _, z := range zooms {
		fmt.Fprintf(out, "Zoom %d — %s\n", z, zoomLabel(z))
		if d := checker.Describe(z); d != "" {
			fmt.Fprintf(out, "  %s\n", d)
		}
		fmt.Fprintln(out)
		for _, r := range results {
			if r.Zoom != z {
				continue
			}
			if r.OK {
				fmt.Fprintf(out, "  ok   %s\n", r.Label)
				for _, note := range r.Notes {
					fmt.Fprintf(out, "         %s\n", note)
				}
				open += len(r.Notes)
				continue
			}
			pass = false
			fmt.Fprintf(out, "  FAIL %s\n", r.Label)
			for _, issue := range r.Issues {
				fmt.Fprintf(out, "         %s\n", issue)
			}
		}
		fmt.Fprintln(out)
	}

	switch {
	case pass && open > 0:
		fmt.Fprintf(out, "spore verified: all checks passed, %d left open (listed above)\n", open)
	case pass:
		fmt.Fprintln(out, "spore verified: all checks passed")
	default:
		fmt.Fprintln(out, "spore verification failed")
	}
	return pass
}

// zoomLabel names a level. The names are the method's own words, the same in
// every language.
func zoomLabel(z int) string {
	switch z {
	case 0:
		return "intent"
	case 1:
		return "skeleton"
	case 2:
		return "connections"
	case 3:
		return "contracts"
	default:
		return fmt.Sprintf("zoom %d", z)
	}
}
