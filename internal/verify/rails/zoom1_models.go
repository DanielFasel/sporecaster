package rails

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

// checkModels: every Active Record model the app itself defines is named
// in backticks under Components in spore.md. Models a gem defines, such as
// Active Storage's, are not.
func checkModels(doc *intent.Document, docErr error, a *app) spore.Result {
	r := spore.Result{Zoom: 1, Label: "models — every one the app defines is named under Components", OK: true}
	if docErr != nil {
		r.OK = false
		r.Issues = []string{"reading spore.md: " + docErr.Error()}
		return r
	}
	for _, m := range a.Models {
		if m.App && !doc.Components[m.Name] {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s (%s): not named under \"## Components\" in spore.md", m.Name, m.File))
		}
	}
	sort.Strings(r.Issues)
	return r
}

// checkClasses: every class in a directory under app/ that the app added
// itself — app/services and the like — is named in backticks under
// Components, or one of the namespaces it sits in is: `Shopping` names
// Shopping::Purchase, for classes that serve one purpose together.
func checkClasses(doc *intent.Document, docErr error, a *app) spore.Result {
	var dirs []string
	for _, c := range a.Classes {
		if !slices.Contains(dirs, c.Dir) {
			dirs = append(dirs, c.Dir)
		}
	}
	where := "none besides Rails' own"
	if len(dirs) > 0 {
		where = strings.Join(dirs, ", ")
	}
	r := spore.Result{Zoom: 1, Label: "classes in the app's own directories (" + where + ") — each named under Components, or its namespace", OK: true}
	if docErr != nil {
		r.OK = false
		r.Issues = []string{"reading spore.md: " + docErr.Error()}
		return r
	}
	for _, c := range a.Classes {
		if !namedOrNamespace(doc.Components, c.Name) {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s (%s): not named under \"## Components\" in spore.md, nor is a namespace it is in", c.Name, c.File))
		}
	}
	sort.Strings(r.Issues)
	return r
}

// namedOrNamespace reports whether name, or a namespace it sits in, is one
// of the names given.
func namedOrNamespace(names map[string]bool, name string) bool {
	for {
		if names[name] {
			return true
		}
		i := strings.LastIndex(name, "::")
		if i < 0 {
			return false
		}
		name = name[:i]
	}
}

// checkTables: every table db/schema.rb creates belongs to a model, to the
// join table of a has_and_belongs_to_many, or to a gem's model. A table
// nothing accounts for is data no model reaches.
func checkTables(a *app, sch *schema, schemaErr error) spore.Result {
	r := spore.Result{Zoom: 1, Label: "tables — every table in db/schema.rb has its model", OK: true}
	if schemaErr != nil {
		r.OK = false
		r.Issues = []string{schemaErr.Error()}
		return r
	}
	owned := map[string]bool{}
	for _, m := range a.Models {
		owned[m.Table] = true
		for _, as := range m.Associations {
			if as.JoinTable != "" {
				owned[as.JoinTable] = true
			}
		}
	}
	for _, table := range sch.order {
		if !owned[table] {
			r.OK = false
			r.Issues = append(r.Issues, fmt.Sprintf("%s: no model has this table", table))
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
