// Package rails checks a Rails app against spore.yaml.
//
// It reads Gemfile.lock as a file. Routes and models, which need the app
// booted, are being built; until they are checked, the checker reports a
// failing result for them rather than let verify pass over them.
package rails

import (
	"github.com/DanielFasel/sporecaster/internal/spore"
)

// Checker implements verify.Checker for Rails apps.
type Checker struct{}

// Describe says what each zoom level checks for Rails.
func (c Checker) Describe(zoom int) string {
	switch zoom {
	case 1:
		return "Rails checks are being built: routes, models, relations and fields are not checked yet."
	case 2:
		return "Checking that the gems the Gemfile names, as Gemfile.lock lists them, are the dependencies spore.yaml declares."
	}
	return ""
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	return []spore.Result{
		{
			Zoom:   1,
			Label:  "rails — routes and models not checked yet",
			Issues: []string{"verify/rails checks the gems so far: routes, models, relations and fields are not compared with the app yet"},
		},
		checkDependencies(s, root),
	}
}
