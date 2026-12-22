package rails

import (
	"github.com/DanielFasel/sporecaster/internal/spore"
)

// Checker is the placeholder for Rails support. It checks nothing yet, so it
// reports one failing result rather than letting verify claim success.
type Checker struct{}

// Describe says what the placeholder checks: nothing yet.
func (c Checker) Describe(zoom int) string {
	if zoom != 1 {
		return ""
	}
	return "Rails checks are not implemented yet: nothing about the code is checked."
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	return []spore.Result{{
		Zoom:   1,
		Label:  "rails — structural checks not implemented",
		OK:     false,
		Issues: []string{"verify/rails has no checks yet: nothing about the code was verified"},
	}}
}
