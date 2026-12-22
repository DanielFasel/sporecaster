package verify

import (
	"fmt"
	"sort"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

type Checker interface {
	Run(s *spore.Spore, root string) []spore.Result
}

// Combine returns a Checker that runs each of checkers in order and
// concatenates their results. main uses it to run the language checker
// alongside the language-independent intent checker.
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

func Run(checker Checker, s *spore.Spore, root string) bool {
	results := checker.Run(s, root)

	// collect zoom levels in the order they appear, then sort
	seen := map[int]bool{}
	var zoomOrder []int
	for _, r := range results {
		if !seen[r.Zoom] {
			seen[r.Zoom] = true
			zoomOrder = append(zoomOrder, r.Zoom)
		}
	}
	sort.Ints(zoomOrder)

	pass := true
	for _, z := range zoomOrder {
		fmt.Printf("Zoom %d — %s\n", z, zoomLabel(z))
		fmt.Printf("  %s\n\n", zoomDescription(z))
		for _, r := range results {
			if r.Zoom != z {
				continue
			}
			if r.OK {
				fmt.Printf("  ok   %s\n", r.Label)
			} else {
				pass = false
				fmt.Printf("  FAIL %s\n", r.Label)
				for _, issue := range r.Issues {
					fmt.Printf("         %s\n", issue)
				}
			}
		}
		fmt.Println()
	}

	if pass {
		fmt.Println("spore verified: all checks passed")
	} else {
		fmt.Println("spore verification failed")
	}
	return pass
}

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

func zoomDescription(z int) string {
	switch z {
	case 0:
		return "Checking that spore.md has its required sections, names every package in spore.yaml as a component, that every entry point and flow belongs to a documented feature, and that no template placeholder is left."
	case 1:
		return "Checking that every declared package directory exists with its declared files and holds a Go package with the declared name that type-checks, and that the module has no Go package spore.yaml does not declare. Files a build tag excludes do not count."
	case 2:
		return "Checking that the import graph matches spore.yaml, with no imports of undeclared packages, CLI commands are handled, os.Exit is used only where terminates_at allows, sentinel errors are exported, each goroutine is started by name and can be stopped where declared, and each internal channel is made, sent on, received from and closed, with its declared element type, where spore.yaml says."
	case 3:
		return "Checking the public contracts: exported symbols and their kinds, signatures (parameter names aside), struct fields, the methods of interfaces and of types that declare them, var/const types, and implements."
	default:
		return ""
	}
}
