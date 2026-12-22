// Package rails checks a Rails app against spore.yaml.
//
// It reads Gemfile.lock as a file, and boots the app through bin/rails
// runner to ask Rails what it draws and defines. Routes, models, relations
// and fields are being built; until they are checked, the checker reports a
// failing result for them rather than let verify pass over them.
package rails

import (
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// Checker implements verify.Checker for Rails apps.
type Checker struct{}

// Describe says what each zoom level checks for Rails.
func (c Checker) Describe(zoom int) string {
	switch zoom {
	case 1:
		return "Checking that the app boots in the test environment, with its bundle frozen; that the models spore.yaml declares are the Active Record models the app defines; and that every table in db/schema.rb has its model. Rails checks are being built: fields are not checked yet."
	case 2:
		return "Checking that the routes the app's own files draw are the routes spore.yaml declares, both ways, each with its action, counting the routes gems draw; that each model's relations are its associations, both ways, valid, with each belongs_to's foreign key in its table; and that the gems the Gemfile names, as Gemfile.lock lists them, are the dependencies spore.yaml declares."
	}
	return ""
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	booted := spore.Result{Zoom: 1, Label: "Rails app — boots", OK: true}
	a, err := boot(root)
	if err != nil {
		booted.OK = false
		booted.Issues = strings.Split(err.Error(), "\n")
	}
	results := []spore.Result{booted}
	if a != nil {
		sch, schemaErr := readSchema(root)
		results = append(results, checkDatabases(a), checkModels(s, a), checkTables(s, a, sch, schemaErr))
		results = append(results, checkRoutes(s, a)...)
		results = append(results, checkRelations(s, a, sch)...)
	}
	return append(results,
		spore.Result{
			Zoom:   1,
			Label:  "rails — fields not checked yet",
			Issues: []string{"verify/rails checks gems, models, routes and relations so far: fields are not compared with the schema yet"},
		},
		checkDependencies(s, root),
	)
}
