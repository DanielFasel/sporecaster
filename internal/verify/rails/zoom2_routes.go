package rails

import (
	"fmt"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// drawnRoute is a route the app draws, as spore.yaml would write it.
type drawnRoute struct {
	method, path, handler, source string
	available                     bool // the controller has the action
}

func (d drawnRoute) key() string { return d.method + " " + d.path + " " + d.handler }

// checkRoutes: the routes the app's own files draw are exactly the routes
// spore.yaml declares, both ways, on method, path and handler, and each
// controller has its action. Routes a gem draws are counted, not compared.
func checkRoutes(s *spore.Spore, a *app) []spore.Result {
	r := spore.Result{Zoom: 2, Label: "routes — the app's own, both ways", OK: true}
	r.Issues = compareRoutes(declaredRoutes(s), a.Routes)
	r.OK = len(r.Issues) == 0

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
	return []spore.Result{r, byGems}
}

func declaredRoutes(s *spore.Spore) []spore.Route {
	var routes []spore.Route
	for _, ch := range s.ExternalChannels {
		routes = append(routes, ch.Routes...)
	}
	return routes
}

// compareRoutes returns every difference between the declared routes and
// the routes the app draws.
func compareRoutes(declared []spore.Route, drawn []route) []string {
	var issues []string
	actual := map[string]drawnRoute{}
	implied := map[string]bool{} // PUT twins of a PATCH
	var puts []drawnRoute
	for _, rt := range drawn {
		if !rt.App {
			continue
		}
		methods := strings.Split(rt.Verb, "|")
		if rt.Verb == "" {
			methods = []string{"ANY"} // via: :all, and every mount unless it names its verbs
		}
		handler, available := rt.Controller+"#"+rt.Action, rt.Available
		switch {
		case rt.Redirect:
			issues = append(issues, fmt.Sprintf("%s %s (%s): a redirect, which spore.yaml cannot declare yet — describe it in spore.md and draw it with a controller, or remove it", strings.Join(methods, "|"), rt.Path, rt.Source))
			continue
		case rt.Inline:
			issues = append(issues, fmt.Sprintf("%s %s (%s): a block or lambda, which spore.yaml cannot declare — route it to a controller action or a named Rack app", strings.Join(methods, "|"), rt.Path, rt.Source))
			continue
		case rt.RackApp != "":
			handler, available = rt.RackApp, true
		}
		for _, verb := range methods {
			d := drawnRoute{method: verb, path: rt.Path, handler: handler, source: rt.Source, available: available}
			if verb == "PUT" {
				puts = append(puts, d)
				continue
			}
			actual[d.key()] = d
		}
	}
	for _, d := range puts {
		patch := d
		patch.method = "PATCH"
		if _, ok := actual[patch.key()]; ok {
			implied[d.key()] = true
			continue
		}
		actual[d.key()] = d
	}

	seen := map[string]bool{}
	for _, rt := range declared {
		key := rt.Method + " " + rt.Path + " " + rt.Handler
		seen[key] = true
		d, ok := actual[key]
		switch {
		case implied[key]:
			issues = append(issues, fmt.Sprintf("%s %s → %s: implied by its PATCH, which resources draws beside it; leave it out", rt.Method, rt.Path, rt.Handler))
		case !ok:
			issues = append(issues, fmt.Sprintf("%s %s → %s: declared, but the app does not draw it", rt.Method, rt.Path, rt.Handler))
		case !d.available:
			issues = append(issues, fmt.Sprintf("%s %s → %s: the controller has no such action", rt.Method, rt.Path, rt.Handler))
		}
	}
	for key, d := range actual {
		if !seen[key] {
			issues = append(issues, fmt.Sprintf("%s %s → %s (%s): drawn, but not declared", d.method, d.path, d.handler, d.source))
		}
	}
	sort.Strings(issues)
	return issues
}
