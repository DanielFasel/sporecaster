// Package rails is the placeholder for Rails support.
package rails

import (
	"github.com/DanielFasel/sporecaster/internal/spore"
)

// zoomLevel is where the placeholder reports: the skeleton, the first level a
// language checker owns.
const zoomLevel = 1

// Checker is the placeholder for Rails support. It checks nothing yet, so it
// reports one failing result rather than letting verify claim success.
type Checker struct{}

// Describe says what the placeholder reports: that nothing is checked.
func (c Checker) Describe(zoom int) string {
	if zoom != zoomLevel {
		return ""
	}
	return "Rails checks are not implemented yet: nothing about the code is checked."
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	return []spore.Result{{
		Zoom:   zoomLevel,
		Label:  "rails — structural checks not implemented",
		OK:     false,
		Issues: []string{"verify/rails has no checks yet: nothing about the code was verified"},
	}}
}
