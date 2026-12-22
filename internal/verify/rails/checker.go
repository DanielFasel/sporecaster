// Package rails checks a Rails app against its spore.
//
// A Rails app records its own shape — config/routes.rb, its models,
// db/schema.rb — so a Rails spore.yaml copies none of it. Verify boots the
// app through bin/rails runner, asks Rails what it draws and defines, and
// links that to spore.md: every model is named under Components, every
// route is served by a feature, and every gem the Gemfile names is listed
// under Dependencies. It also checks what the app's own files
// leave unchecked until a request fails: tables without a model, invalid
// associations, routes to missing actions.
package rails

import (
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

// Checker implements verify.Checker for Rails apps.
type Checker struct{}

// Describe says what each zoom level checks for Rails.
func (c Checker) Describe(zoom int) string {
	switch zoom {
	case 1:
		return "Checking that the app boots in the test environment, with its bundle frozen; that every model it defines is named under Components in spore.md; and that every table in db/schema.rb has its model."
	case 2:
		return "Checking that every route the app's own files draw is served by exactly one feature in spore.md, on its **Serves.** line, and that every entry there names a route the app draws, counting the routes gems draw; that each route's controller has its action; that every association is valid, with each belongs_to's foreign key a column of its table; and that the gems the Gemfile names, as Gemfile.lock lists them, are the gems listed under Dependencies in spore.md, both ways."
	}
	return ""
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	doc, docErr := intent.Read(root)
	gems := checkDependencies(doc, docErr, root)
	booted := spore.Result{Zoom: 1, Label: "Rails app — boots", OK: true}
	a, err := boot(root)
	if err != nil {
		booted.OK = false
		if strings.Contains(err.Error(), "Bundler::GemNotFound") {
			booted.Issues = []string{"the app's bundle is not installed: run bundle install"}
		}
		booted.Issues = append(booted.Issues, strings.Split(err.Error(), "\n")...)
		booted.Issues = append(booted.Issues, "not checked until the app boots: its models, tables, routes and associations; its gems are checked below")
		return []spore.Result{booted, gems}
	}
	sch, schemaErr := readSchema(root)
	results := []spore.Result{booted, checkDatabases(a), checkModels(doc, docErr, a), checkTables(a, sch, schemaErr)}
	results = append(results, checkRoutes(doc, docErr, a)...)
	return append(results, checkAssociations(a, sch), gems)
}
