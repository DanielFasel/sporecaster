// Package loader reads spore.yaml into a *spore.Spore.
package loader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// Load reads the spore.yaml at path. It rejects a file that is not a
// well-formed spore and reports every problem it finds at once: invalid YAML,
// a field the spore model does not define — with directions, for one an
// earlier format had — a missing app or language, a package declared twice,
// an unknown kind, or a name that refers to no declared package.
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
		for _, msg := range typeErr.Errors {
			problems = append(problems, explainRetired(msg))
		}
	}
	problems = append(problems, validate(&s, oldCoreName(data))...)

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

// retired maps a field an earlier format had, keyed "field in type", to
// where its fact lives now. A spore written for that format then fails with
// directions, not only with "field not found".
var retired = map[string]string{
	"core in spore.Spore": "core: moved — make it the first item under packages, " +
		"with kind: entry, and drop go_package: an entry package is package main " +
		"(.sporecaster/reference.md)",
	"go_package in spore.Package": "go_package: removed — a package with kind: entry " +
		"is package main; any other package's Go name is the last element of its name",
	"intent in spore.Spore": "intent: removed — zoom 0 always checks spore.md in the " +
		"project root; delete this line",
	"architecture in spore.Spore": "architecture: removed — the intent half is always " +
		"spore.md in the project root; rename the file to spore.md and delete this line",
}

// unknownField matches the decoder's message for a field the model lacks,
// "line 5: field core not found in type spore.Spore". The decoder, yaml.v3,
// is frozen, and a test pins the message.
var unknownField = regexp.MustCompile(`^(line \d+): field (\S+) not found in type (\S+)$`)

// explainRetired rewrites the decoder's message for a retired field into
// directions, keeping its line number. Other messages pass unchanged.
func explainRetired(msg string) string {
	m := unknownField.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	if hint, ok := retired[m[2]+" in "+m[3]]; ok {
		return m[1] + ": " + hint
	}
	return msg
}

// oldCoreName is the name an old core section gives, read leniently, so that
// the fields naming it still resolve: moving the core is then the one
// problem an old spore reports.
func oldCoreName(data []byte) string {
	var old struct {
		Core struct {
			Name string `yaml:"name"`
		} `yaml:"core"`
	}
	_ = yaml.Unmarshal(data, &old)
	return old.Core.Name
}

var kinds = map[string]bool{"": true, "entry": true, "internal": true, "shared": true}

// validate returns every problem that would leave a checker unable to trust
// s: required fields, known kinds, and names that must resolve to a declared
// package. What the names mean is each checker's business, not the loader's.
func validate(s *spore.Spore, oldCore string) []string {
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
	if oldCore != "" {
		declared[oldCore] = true // reported once, as moved, not at every reference
	}
	var entries []string
	for i, p := range s.Packages {
		switch {
		case p.Name == "":
			add("packages[%d]: name is required", i)
		case declared[p.Name]:
			add("packages[%s]: declared more than once", p.Name)
		}
		declared[p.Name] = true
		if !kinds[p.Kind] {
			add("packages[%s].kind: %q is not entry, internal or shared", p.Name, p.Kind)
		}
		if p.Kind == "entry" {
			entries = append(entries, p.Name)
		}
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

	for _, p := range s.Packages {
		refs("packages["+p.Name+"].imports", p.Imports)
		ref("packages["+p.Name+"].parent", p.Parent)
	}
	for _, ch := range s.ExternalChannels {
		field := "external_channels[" + ch.Name + "].handled_by"
		switch {
		case ch.HandledBy != "" && ch.Type != "cli":
			add("%s: only a cli channel names the package that handles it; each route names its own handler", field)
		case ch.HandledBy != "":
			ref(field, ch.HandledBy)
		case ch.Type == "cli" && len(ch.Commands) > 0 && len(entries) != 1 && oldCore == "":
			if len(entries) == 0 {
				add("%s: required — no package has kind: entry, so nothing says where the commands are handled", field)
			} else {
				add("%s: required — %d packages have kind: entry (%s); name the one that handles these commands", field, len(entries), strings.Join(entries, ", "))
			}
		}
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
