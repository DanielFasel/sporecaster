package rails

import (
	"fmt"
	"sort"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkFields: each declared model's fields are exactly the columns of its
// table in db/schema.rb, both ways, by name and type — leaving out the
// columns Rails implies: id, created_at, updated_at, and each belongs_to's
// foreign key (and, for a polymorphic one, its type column).
func checkFields(s *spore.Spore, a *app, sch *schema) []spore.Result {
	defined := map[string]model{}
	for _, m := range a.Models {
		if m.App {
			defined[m.Name] = m
		}
	}
	var results []spore.Result
	for _, m := range s.Models {
		code, ok := defined[m.Name]
		if !ok {
			continue // zoom 1 reports the model missing
		}
		r := spore.Result{Zoom: 3, Label: m.Name + " — fields", OK: true}
		r.Issues = compareFields(m, code, sch)
		r.OK = len(r.Issues) == 0
		results = append(results, r)
	}
	return results
}

func compareFields(declared spore.Model, code model, sch *schema) []string {
	cols, ok := sch.tables[code.Table]
	if !ok {
		return []string{fmt.Sprintf("%s: its table %s is not in db/schema.rb", declared.Name, code.Table)}
	}
	implied := map[string]bool{"id": true, "created_at": true, "updated_at": true}
	for _, as := range code.Associations {
		if as.Macro == "belongs_to" {
			fk := as.ForeignKey
			if fk == "" { // Rails rejects the association, and zoom 2 says so
				fk = as.Name + "_id"
			}
			implied[fk] = true
			if as.Polymorphic {
				implied[as.Name+"_type"] = true
			}
		}
	}
	actual := map[string]string{}
	for _, c := range cols {
		if !implied[c.name] {
			actual[c.name] = c.typ
		}
	}

	var issues []string
	add := func(format string, args ...any) {
		issues = append(issues, declared.Name+"."+fmt.Sprintf(format, args...))
	}
	seen := map[string]bool{}
	for _, f := range declared.Fields {
		seen[f.Name] = true
		typ, ok := actual[f.Name]
		switch {
		case implied[f.Name]:
			add("%s: implied by Rails; leave it out", f.Name)
		case !ok:
			add("%s: declared, but %s has no such column", f.Name, code.Table)
		case typ != f.Type:
			add("%s: %s in db/schema.rb, %s declared", f.Name, typ, f.Type)
		}
	}
	for name, typ := range actual {
		if !seen[name] {
			add("%s: a %s column of %s, but not declared", name, typ, code.Table)
		}
	}
	sort.Strings(issues)
	return issues
}
