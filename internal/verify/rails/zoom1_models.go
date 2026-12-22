package rails

import (
	"fmt"
	"sort"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkModels: the models spore.yaml declares are exactly the Active Record
// models the app itself defines, both ways. Models a gem defines, such as
// Active Storage's, are not declared.
func checkModels(s *spore.Spore, a *app) spore.Result {
	r := spore.Result{Zoom: 1, Label: "models — the app's Active Record models", OK: true}
	fail := func(format string, args ...any) {
		r.OK = false
		r.Issues = append(r.Issues, fmt.Sprintf(format, args...))
	}
	defined := map[string]model{}
	for _, m := range a.Models {
		if m.App {
			defined[m.Name] = m
		}
	}
	declared := map[string]bool{}
	for _, m := range s.Models {
		declared[m.Name] = true
		if _, ok := defined[m.Name]; !ok {
			fail("%s: declared, but the app defines no such model", m.Name)
		}
	}
	for name, m := range defined {
		if !declared[name] {
			fail("%s: defined in %s, but not declared under models", name, m.File)
		}
	}
	sort.Strings(r.Issues)
	return r
}

// checkTables: every table db/schema.rb creates belongs to a declared model,
// to the join table of a has_and_belongs_to_many, or to a gem's model. A
// table nothing accounts for is data the spore does not know about.
func checkTables(s *spore.Spore, a *app, sch *schema, schemaErr error) spore.Result {
	r := spore.Result{Zoom: 1, Label: "tables — every table in db/schema.rb has its model", OK: true}
	if schemaErr != nil {
		r.OK = false
		r.Issues = []string{schemaErr.Error()}
		return r
	}
	declared := map[string]bool{}
	for _, m := range s.Models {
		declared[m.Name] = true
	}
	owner := map[string]string{} // table → why it is accounted for
	for _, m := range a.Models {
		switch {
		case m.App && declared[m.Name]:
			owner[m.Table] = m.Name
		case !m.App:
			owner[m.Table] = "a model of the gem " + m.Gem
		}
		for _, as := range m.Associations {
			if as.JoinTable != "" {
				owner[as.JoinTable] = m.Name + "." + as.Name
			}
		}
	}
	for _, table := range sch.order {
		if owner[table] == "" {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: no declared model has this table", table))
		}
	}
	return r
}

// checkDatabases: verify reads one database's models and schema. An app with
// several in the test environment is told so rather than half-checked.
func checkDatabases(a *app) spore.Result {
	r := spore.Result{Zoom: 1, Label: "databases — one, as verify reads it", OK: true}
	if len(a.Databases) > 1 {
		r.OK = false
		r.Issues = []string{fmt.Sprintf("%d databases in the test environment (%v): only one is read yet", len(a.Databases), a.Databases)}
	}
	return r
}
