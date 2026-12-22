package rails

import (
	"fmt"
	"sort"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkRelations: each declared model's relations are exactly its
// associations, both ways, on name, kind, target and through; Rails finds
// each valid; and a belongs_to's foreign key is a column of the table.
func checkRelations(s *spore.Spore, a *app, sch *schema) []spore.Result {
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
		r := spore.Result{Zoom: 2, Label: m.Name + " — relations", OK: true}
		r.Issues = compareRelations(m, code, sch)
		r.OK = len(r.Issues) == 0
		results = append(results, r)
	}
	return results
}

func compareRelations(declared spore.Model, code model, sch *schema) []string {
	var issues []string
	add := func(format string, args ...any) {
		issues = append(issues, declared.Name+"."+fmt.Sprintf(format, args...))
	}
	actual := map[string]association{}
	for _, as := range code.Associations {
		actual[as.Name] = as
	}
	var columns map[string]bool
	if sch != nil {
		if cols, ok := sch.tables[code.Table]; ok {
			columns = map[string]bool{}
			for _, c := range cols {
				columns[c.name] = true
			}
		}
	}

	seen := map[string]bool{}
	for _, rel := range declared.Relations {
		seen[rel.Name] = true
		as, ok := actual[rel.Name]
		if !ok {
			add("%s: declared, but %s has no such association", rel.Name, declared.Name)
			continue
		}
		if as.Polymorphic || as.As != "" {
			add("%s: a polymorphic association, which spore.yaml cannot declare yet — describe it in spore.md", rel.Name)
			continue
		}
		if as.Macro != rel.Kind {
			add("%s: %s in the code, %s declared", rel.Name, as.Macro, rel.Kind)
		}
		if as.Through != rel.Through {
			add("%s: through %q in the code, %q declared", rel.Name, as.Through, rel.Through)
		}
		if as.Invalid != "" {
			// Rails could not resolve it, so its model and foreign key are unknown.
			add("%s: Rails rejects it: %s", rel.Name, as.Invalid)
			continue
		}
		if as.ClassName != "" {
			switch {
			case rel.Model == "" && as.ClassName != as.ImpliedClassName:
				add("%s: its model is %s, which the name does not imply — declare model: %s", rel.Name, as.ClassName, as.ClassName)
			case rel.Model != "" && rel.Model == as.ImpliedClassName && rel.Model == as.ClassName:
				add("%s: model %s is implied by the name; leave it out", rel.Name, rel.Model)
			case rel.Model != "" && rel.Model != as.ClassName:
				add("%s: model %s in the code, %s declared", rel.Name, as.ClassName, rel.Model)
			}
		}
		if as.Macro == "belongs_to" && columns != nil && !columns[as.ForeignKey] {
			add("%s: its foreign key %s is not a column of %s", rel.Name, as.ForeignKey, code.Table)
		}
	}
	for name, as := range actual {
		if !seen[name] {
			add("%s: in the code (%s), but not declared", name, as.Macro)
		}
	}
	sort.Strings(issues)
	return issues
}
