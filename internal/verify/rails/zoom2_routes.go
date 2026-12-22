package rails

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
)

// An entry on a feature's **Serves.** line names routes in one of three
// ways: by the action they reach, as `bin/rails routes` prints it; by the
// Rack app they reach; or by method and path, for a route with neither —
// a redirect, or a block.
var (
	actionEntry = regexp.MustCompile(`^[a-z0-9_]+(/[a-z0-9_]+)*#[a-z0-9_]+$`)
	rackEntry   = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*(::[A-Z][A-Za-z0-9_]*)*$`)
	pathEntry   = regexp.MustCompile(`^([A-Z]+(?:\|[A-Z]+)*) (/\S*)$`)
)

// checkRoutes: every route the app's own files draw is served by exactly
// one feature, and every entry on a Serves line names a route the app
// draws; each controller has its action; routes gems draw are counted.
func checkRoutes(doc *intent.Document, docErr error, a *app) []spore.Result {
	served := spore.Result{Zoom: 2, Label: "routes — each of the app's own is served by one feature", OK: true}
	if docErr != nil {
		served.Issues = []string{"reading spore.md: " + docErr.Error()}
	} else {
		served.Issues = servesIssues(doc.Features, a.Routes)
	}
	served.OK = len(served.Issues) == 0

	actions := spore.Result{Zoom: 2, Label: "routes — each controller has its action", OK: true}
	actions.Issues = missingActions(a.Routes)
	actions.OK = len(actions.Issues) == 0

	gems := map[string]int{}
	for _, rt := range a.Routes {
		if !rt.App {
			gem := rt.Gem
			if gem == "" {
				gem = "outside the app"
			}
			gems[gem]++
		}
	}
	counted := "none"
	if len(gems) > 0 {
		var parts []string
		for gem, n := range gems {
			parts = append(parts, fmt.Sprintf("%s %d", gem, n))
		}
		sort.Strings(parts)
		counted = strings.Join(parts, ", ")
	}
	byGems := spore.Result{Zoom: 2, Label: "routes drawn by gems, counted and not compared: " + counted, OK: true}
	return []spore.Result{served, actions, byGems}
}

// verbs returns the methods a route answers; a route that answers every
// method — via: :all, and a mount that names no verbs — answers ANY.
func (rt route) verbs() []string {
	if rt.Verb == "" {
		return []string{"ANY"}
	}
	return strings.Split(rt.Verb, "|")
}

// handler is what a route reaches, as a message names it.
func (rt route) handler() string {
	switch {
	case rt.Redirect:
		return "a redirect"
	case rt.Inline:
		return "a block"
	case rt.RackApp != "":
		return rt.RackApp
	}
	return rt.Controller + "#" + rt.Action
}

func (rt route) String() string {
	s := strings.Join(rt.verbs(), "|") + " " + rt.Path + " → " + rt.handler()
	switch {
	case rt.Engine != "":
		s += " (registered inside " + rt.Engine + ", " + rt.Source + ")"
	case rt.Source != "":
		s += " (" + rt.Source + ")"
	}
	return s
}

// matches reports whether a Serves entry names rt.
func matches(entry string, rt route) bool {
	switch {
	case actionEntry.MatchString(entry):
		return !rt.Redirect && !rt.Inline && rt.RackApp == "" && rt.Controller+"#"+rt.Action == entry
	case pathEntry.MatchString(entry):
		m := pathEntry.FindStringSubmatch(entry)
		if m[2] != rt.Path {
			return false
		}
		for _, v := range strings.Split(m[1], "|") {
			if slices.Contains(rt.verbs(), v) {
				return true
			}
		}
		return false
	default:
		return rt.RackApp == entry
	}
}

// servesIssues returns every route the app draws that no feature, or more
// than one, serves, and every Serves entry that names no route.
func servesIssues(features []intent.Feature, drawn []route) []string {
	var issues []string
	by := make([][]string, len(drawn)) // the features serving each route
	for _, f := range features {
		for _, entry := range f.Serves {
			if !actionEntry.MatchString(entry) && !pathEntry.MatchString(entry) &&
				(!rackEntry.MatchString(entry) || strings.HasSuffix(entry, "Controller")) {
				issues = append(issues, fmt.Sprintf("%s serves `%s`: write controller#action, a Rack app's constant, or METHOD /path", f.ID, entry))
				continue
			}
			found := false
			for i, rt := range drawn {
				if matches(entry, rt) {
					found = true
					if !slices.Contains(by[i], f.ID) {
						by[i] = append(by[i], f.ID)
					}
				}
			}
			if !found {
				issues = append(issues, fmt.Sprintf("%s serves `%s`, which the app does not draw", f.ID, entry))
			}
		}
	}
	// resources draws a PUT beside every PATCH, with the same path and
	// action: serving the PATCH serves its PUT.
	for i, rt := range drawn {
		if len(by[i]) > 0 || rt.Verb != "PUT" {
			continue
		}
		for j, twin := range drawn {
			if twin.Verb == "PATCH" && twin.Path == rt.Path && twin.handler() == rt.handler() {
				by[i] = by[j]
			}
		}
	}
	for i, rt := range drawn {
		switch {
		case !rt.App:
		case len(by[i]) == 0:
			name := "`" + rt.handler() + "`"
			if rt.Redirect || rt.Inline {
				name = "`" + strings.Join(rt.verbs(), "|") + " " + rt.Path + "`"
			}
			issues = append(issues, fmt.Sprintf("%s: no feature serves it — add %s to a feature's **Serves.** line in spore.md", rt, name))
		case len(by[i]) > 1:
			issues = append(issues, fmt.Sprintf("%s: served by %s — one feature serves each route", rt, strings.Join(by[i], " and ")))
		}
	}
	sort.Strings(issues)
	return issues
}

// missingActions returns each route of the app's own whose controller does
// not have its action: Rails draws it, and fails only when it is requested.
func missingActions(drawn []route) []string {
	var issues []string
	for _, rt := range drawn {
		if rt.App && rt.Controller != "" && !rt.Available {
			issues = append(issues, fmt.Sprintf("%s: the controller has no such action", rt))
		}
	}
	sort.Strings(issues)
	return issues
}
