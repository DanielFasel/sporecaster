package rails

// feature: verify-project — given language: rails, verify fails with
// "structural checks not implemented" rather than passing.

import (
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

func TestFailsAndDescribesOnlyTheLevelItReports(t *testing.T) {
	results := (Checker{}).Run(&spore.Spore{}, t.TempDir())
	if len(results) != 1 || results[0].OK {
		t.Fatalf("want one failing result, got %v", results)
	}
	for zoom := 0; zoom <= 3; zoom++ {
		if described := (Checker{}).Describe(zoom) != ""; described != (zoom == results[0].Zoom) {
			t.Errorf("zoom %d described: %v, but the checker reports at zoom %d", zoom, described, results[0].Zoom)
		}
	}
}
