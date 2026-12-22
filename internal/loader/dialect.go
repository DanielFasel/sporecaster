package loader

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// A language's dialect is the part of spore.yaml its checker checks. A
// section no checker reads would be a fact verify passes over, so the loader
// rejects it, and says where that fact goes instead. The loader knows which
// sections each language has and how names are spelled in it; what the
// sections mean stays each checker's business.

// railsHandler is a route handler as `bin/rails routes` prints it, and
// rackApp the constant of a Rack app a route mounts or points to.
var (
	railsHandler = regexp.MustCompile(`^[a-z0-9_]+(/[a-z0-9_]+)*#[a-z0-9_]+$`)
	rackApp      = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*(::[A-Z][A-Za-z0-9_]*)*$`)
)

// unnamedModel lists the relation kinds whose model Rails fixes.
var unnamedModel = map[string]bool{"has_one_attached": true, "has_many_attached": true, "has_rich_text": true}

// dialect returns the problems s has under the rules of its language.
func dialect(s *spore.Spore, lines map[string]int) []string {
	var problems []string
	add := func(key, format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if line, ok := lines[key]; ok {
			msg = fmt.Sprintf("line %d: %s", line, msg)
		}
		problems = append(problems, msg)
	}

	switch s.Language {
	case "golang":
		if len(s.Dependencies) > 0 {
			add("dependencies", "dependencies: not checked for Go yet — go.mod is their record")
		}
		if len(s.Models) > 0 {
			add("models", "models: not checked for Go yet — describe the data model in spore.md")
		}
		for _, ch := range s.ExternalChannels {
			if len(ch.Routes) > 0 {
				add("external_channels", "external_channels[%s].routes: routes are not checked for Go yet — describe them under their feature in spore.md", ch.Name)
			}
		}

	case "rails":
		if s.GoLayout != "" {
			add("go_layout", "go_layout: a Go field; a Rails app's layout is Rails's own")
		}
		if s.ErrorHandling != (spore.ErrorHandling{}) {
			add("error_handling", "error_handling: not checked for Rails yet — say how errors travel under Decisions in spore.md")
		}
		if len(s.Packages) > 0 {
			add("packages", "packages: not checked for Rails yet — describe controllers, service objects and jobs in spore.md")
		}
		if len(s.Goroutines) > 0 {
			add("goroutines", "goroutines: not a Rails section — describe background work in spore.md")
		}
		if len(s.InternalChannels) > 0 {
			add("internal_channels", "internal_channels: not a Rails section")
		}
		for _, ch := range s.ExternalChannels {
			if strings.EqualFold(ch.Type, "cli") || len(ch.Commands) > 0 || ch.HandledBy != "" {
				add("external_channels", "external_channels[%s]: commands are not checked for Rails yet — describe rake tasks in spore.md", ch.Name)
			}
			for _, r := range ch.Routes {
				field := "external_channels[" + ch.Name + "].routes[" + r.Method + " " + r.Path + "]"
				app := rackApp.MatchString(r.Handler) && !strings.HasSuffix(r.Handler, "Controller")
				if !railsHandler.MatchString(r.Handler) && !app {
					add("external_channels", "%s.handler: %q — write it as controller#action, as `bin/rails routes` prints it, or as the constant of the Rack app it reaches", field, r.Handler)
				}
			}
		}
		for _, m := range s.Models {
			for _, r := range m.Relations {
				if r.Model != "" && unnamedModel[r.Kind] {
					add("models", "models[%s].relations[%s].model: a %s relation's model is Rails's own; leave it out", m.Name, r.Name, r.Kind)
				}
			}
		}
		if len(s.Flows) > 0 {
			add("flows", "flows: not a Rails section — the framework decides the path, so the feature's Flow in spore.md describes it and the app's own integration or system tests check it")
		}
	}
	return problems
}

// topLevelLines maps each top-level key of a spore.yaml to its line, for
// messages about a whole section. A file that does not parse maps nothing.
func topLevelLines(data []byte) map[string]int {
	lines := map[string]int{}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return lines
	}
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		lines[m.Content[i].Value] = m.Content[i].Line
	}
	return lines
}
