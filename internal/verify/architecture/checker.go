// Package architecture verifies the architecture document against the spore.
//
// The document's prose cannot be checked by a script, but its edges can: the
// sections it must have, the feature IDs it declares, the components it names,
// and whether every entry point and flow in the spore belongs to a documented
// feature. These checks keep the two artifacts linked so neither can drift far
// without verify failing.
package architecture

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// zoom is the level reported for architecture checks: intent sits above the
// skeleton (zoom 1), because it is what the skeleton is derived from.
const zoom = 0

var requiredSections = []string{"intent", "components", "features"}

// Checker implements verify.Checker for the architecture document named in
// spore.architecture. When that field is empty it reports nothing, so projects
// without an architecture document are unaffected.
type Checker struct{}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	if s.Architecture == "" {
		return nil
	}
	name := s.Architecture
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		return []spore.Result{result(name+" — document present", []string{err.Error()})}
	}
	doc := parse(string(data))
	return []spore.Result{
		result(name+" — document present", nil),
		checkSections(name, doc),
		checkFeatureIDs(name, doc),
		checkComponents(name, s, doc),
		checkEntryPoints(name, s, doc),
		checkFlows(name, s, doc),
	}
}

func checkSections(name string, doc document) spore.Result {
	var issues []string
	for _, sec := range requiredSections {
		if _, ok := doc.sections[sec]; !ok {
			issues = append(issues, fmt.Sprintf("missing section \"## %s\"", titleCase(sec)))
		}
	}
	return result(name+" — required sections (intent, components, features)", issues)
}

func checkFeatureIDs(name string, doc document) spore.Result {
	var issues []string
	for _, h := range doc.badHeadings {
		issues = append(issues, fmt.Sprintf("feature heading %q must read \"### <id>: <title>\"", h))
	}
	seen := map[string]bool{}
	for _, f := range doc.features {
		if !featureID.MatchString(f.ID) {
			issues = append(issues, fmt.Sprintf("feature id %q must be lower-case kebab-case", f.ID))
		}
		if seen[f.ID] {
			issues = append(issues, fmt.Sprintf("feature id %q declared more than once", f.ID))
		}
		seen[f.ID] = true
	}
	if len(doc.features) == 0 && len(doc.badHeadings) == 0 {
		issues = append(issues, "no features declared under \"## Features\"")
	}
	return result(name+" — feature ids are unique and well-formed", issues)
}

// checkComponents requires every package in the spore, and the core, to be
// named in `backticks` in the components section. The reverse is not checked:
// the document may describe components the spore does not cover, which is
// how doc-only parts of a mixed project are recorded.
func checkComponents(name string, s *spore.Spore, doc document) spore.Result {
	spans := doc.codeSpans("components")
	var issues []string
	if s.Core.Name != "" && !spans[s.Core.Name] {
		issues = append(issues, fmt.Sprintf("core %q is not named in \"## Components\"", s.Core.Name))
	}
	for _, pkg := range s.Packages {
		if !spans[pkg.Name] {
			issues = append(issues, fmt.Sprintf("package %q is not named in \"## Components\"", pkg.Name))
		}
	}
	return result(name+" — every spore package is described as a component", issues)
}

// checkEntryPoints requires every command and route to name a feature the
// document declares, so no way into the system exists without its intent
// being written down and reviewed.
func checkEntryPoints(name string, s *spore.Spore, doc document) spore.Result {
	var issues []string
	for _, ch := range s.ExternalChannels {
		for _, cmd := range ch.Commands {
			issues = appendFeatureIssue(issues, doc, fmt.Sprintf("%s command %q", ch.Name, cmd.Name), cmd.Feature)
		}
		for _, r := range ch.Routes {
			issues = appendFeatureIssue(issues, doc, fmt.Sprintf("%s route %s %s", ch.Name, r.Method, r.Path), r.Feature)
		}
	}
	return result(name+" — every entry point belongs to a documented feature", issues)
}

func checkFlows(name string, s *spore.Spore, doc document) spore.Result {
	var issues []string
	for _, f := range s.Flows {
		issues = appendFeatureIssue(issues, doc, fmt.Sprintf("flow %q", f.Name), f.Feature)
	}
	return result(name+" — every flow belongs to a documented feature", issues)
}

func appendFeatureIssue(issues []string, doc document, what, id string) []string {
	switch {
	case id == "":
		return append(issues, what+" has no feature")
	case !doc.hasFeature(id):
		return append(issues, fmt.Sprintf("%s names feature %q, which is not declared under \"## Features\"", what, id))
	}
	return issues
}

func result(label string, issues []string) spore.Result {
	return spore.Result{Zoom: zoom, Label: label, OK: len(issues) == 0, Issues: issues}
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}
