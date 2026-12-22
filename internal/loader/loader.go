// Package loader reads spore.yaml into a *spore.Spore.
package loader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// Load reads the spore.yaml at path. It rejects a file that is not a
// well-formed spore and reports every problem it finds at once: invalid YAML,
// a field the spore model does not define, a missing app or language, a
// package declared twice, or a name that refers to no declared package.
func Load(path string) (*spore.Spore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var s spore.Spore
	var problems []string
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // a misspelt key must not switch a check off silently
	if err := dec.Decode(&s); err != nil && !errors.Is(err, io.EOF) {
		// A TypeError still decodes everything it does not list, so the
		// names can be checked too; anything else leaves nothing to check.
		var typeErr *yaml.TypeError
		if !errors.As(err, &typeErr) {
			return nil, fmt.Errorf("parsing %s: %w", path, err)
		}
		problems = append(problems, typeErr.Errors...)
	}
	problems = append(problems, validate(&s)...)

	switch len(problems) {
	case 0:
		return &s, nil
	case 1:
		return nil, fmt.Errorf("%s: %s", path, problems[0])
	default:
		return nil, fmt.Errorf("%s has %d problems:\n  %s", path, len(problems), strings.Join(problems, "\n  "))
	}
}

// Language reads only the language of the spore.yaml at path, and leniently:
// init --update needs nothing else, and must work on a spore that no longer
// loads, to install the guidance for the format it has to move to.
func Language(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	var head struct {
		Language string `yaml:"language"`
	}
	if err := yaml.Unmarshal(data, &head); err != nil {
		return "", fmt.Errorf("parsing %s: %w", path, err)
	}
	if head.Language == "" {
		return "", fmt.Errorf("%s: language is required", path)
	}
	return head.Language, nil
}

// validate returns every problem that would leave a checker unable to trust
// s: required fields, and names that must resolve to a declared package. What
// the names mean is each checker's business, not the loader's.
func validate(s *spore.Spore) []string {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	if s.App == "" {
		add("app is required")
	}
	if s.Language == "" {
		add("language is required")
	}

	declared := map[string]bool{}
	if s.Core.Name != "" {
		declared[s.Core.Name] = true
	}
	for i, p := range s.Packages {
		switch {
		case p.Name == "":
			add("packages[%d]: name is required", i)
		case declared[p.Name]:
			add("packages[%s]: declared more than once", p.Name)
		}
		declared[p.Name] = true
	}

	ref := func(field, name string) {
		if name != "" && !declared[name] {
			add("%s: no package %q in spore.yaml", field, name)
		}
	}
	refs := func(field string, names []string) {
		for _, name := range names {
			ref(field, name)
		}
	}

	refs("core.imports", s.Core.Imports)
	for _, p := range s.Packages {
		refs("packages["+p.Name+"].imports", p.Imports)
		ref("packages["+p.Name+"].parent", p.Parent)
	}
	for _, ch := range s.ExternalChannels {
		for _, r := range ch.Routes {
			ref("external_channels["+ch.Name+"].routes["+r.Method+" "+r.Path+"].handler", r.Handler)
		}
	}
	for _, g := range s.Goroutines {
		ref("goroutines["+g.Name+"].started_by", g.StartedBy)
		ref("goroutines["+g.Name+"].stopped_by", g.StoppedBy)
	}
	for _, ch := range s.InternalChannels {
		ref("internal_channels["+ch.Name+"].owned_by", ch.OwnedBy)
		refs("internal_channels["+ch.Name+"].senders", ch.Senders)
		refs("internal_channels["+ch.Name+"].receivers", ch.Receivers)
		ref("internal_channels["+ch.Name+"].closed_by", ch.ClosedBy)
	}
	for _, f := range s.Flows {
		for i, step := range f.Steps {
			ref(fmt.Sprintf("flows[%s].steps[%d].package", f.Name, i), step.Package)
		}
	}
	return problems
}
