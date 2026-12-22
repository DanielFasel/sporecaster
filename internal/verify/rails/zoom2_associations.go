package rails

import (
	"fmt"
	"sort"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// checkAssociations: every association of the app's own models is one Rails
// can resolve, and each belongs_to's foreign key is a column of its table.
// Rails itself checks neither until the association is used.
func checkAssociations(a *app, sch *schema) spore.Result {
	r := spore.Result{Zoom: 2, Label: "associations — valid, each belongs_to's foreign key a column", OK: true}
	r.Issues = associationIssues(a.Models, sch)
	r.OK = len(r.Issues) == 0
	return r
}

func associationIssues(models []model, sch *schema) []string {
	var issues []string
	for _, m := range models {
		if !m.App {
			continue
		}
		var columns map[string]bool
		if sch != nil {
			if cols, ok := sch.tables[m.Table]; ok {
				columns = map[string]bool{}
				for _, c := range cols {
					columns[c] = true
				}
			}
		}
		for _, as := range m.Associations {
			switch {
			case as.Invalid != "":
				issues = append(issues, fmt.Sprintf("%s.%s: Rails rejects it: %s", m.Name, as.Name, as.Invalid))
			case as.Macro == "belongs_to" && columns != nil && !columns[as.ForeignKey]:
				issues = append(issues, fmt.Sprintf("%s.%s: its foreign key %s is not a column of %s", m.Name, as.Name, as.ForeignKey, m.Table))
			}
		}
	}
	sort.Strings(issues)
	return issues
}
