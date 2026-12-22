package loader

import (
	"fmt"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// A language's dialect is the part of spore.yaml its checker checks. A
// section no checker reads would be a fact verify passes over, so the loader
// rejects it, and says where that fact goes instead. What the sections mean
// stays each checker's business.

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

	// A Rails app records its own shape — config/routes.rb, its models,
	// db/schema.rb, the Gemfile — and verify reads those and links them to
	// spore.md, so a Rails spore.yaml holds only app, description and
	// language.
	if s.Language == "rails" {
		if s.GoLayout != "" {
			add("go_layout", "go_layout: a Go field; a Rails app's layout is Rails's own")
		}
		if s.ErrorHandling != (spore.ErrorHandling{}) {
			add("error_handling", "error_handling: not a Rails section — say how errors travel under Decisions in spore.md")
		}
		if len(s.Packages) > 0 {
			add("packages", "packages: not a Rails section — name the models under Components in spore.md, and describe controllers, service objects and jobs there")
		}
		if len(s.Goroutines) > 0 {
			add("goroutines", "goroutines: not a Rails section — describe background work in spore.md")
		}
		if len(s.InternalChannels) > 0 {
			add("internal_channels", "internal_channels: not a Rails section")
		}
		if len(s.ExternalChannels) > 0 {
			add("external_channels", "external_channels: not a Rails section — Rails draws the routes, and each feature's **Serves.** line in spore.md links them to it; describe rake tasks in spore.md")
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
