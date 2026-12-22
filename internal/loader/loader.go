// Package loader reads spore.yaml into a *spore.Spore.
package loader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// Load reads the spore.yaml at path. It rejects a file that is not a
// well-formed spore and reports every problem it finds at once: invalid YAML,
// a field the spore model does not define — with directions, for one an
// earlier format had — a missing app or language, a package declared twice,
// an unknown kind, a cli channel with commands and nothing to check them in,
// a name that refers to no declared package, or a section the language's
// checker does not check.
func Load(path string) (*spore.Spore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var s spore.Spore
	var problems []string
	old := readOld(data)
	earlierFormat := false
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
			explained, retired := explainRetired(msg, old)
			problems = append(problems, explained)
			earlierFormat = earlierFormat || retired
		}
	}
	problems = append(problems, validate(&s, old)...)
	problems = append(problems, dialect(&s, topLevelLines(data))...)

	note := ""
	if earlierFormat {
		note = "\nspore.yaml is in an earlier format: `sporecaster init --update` installs the reference for the current one in .sporecaster/reference.md."
	}
	switch len(problems) {
	case 0:
		return &s, nil
	case 1:
		return nil, fmt.Errorf("%s: %s%s", path, problems[0], note)
	default:
		return nil, fmt.Errorf("%s has %d problems:\n  %s%s", path, len(problems), strings.Join(problems, "\n  "), note)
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

// old holds the values of fields an earlier format had, read leniently, so
// the directions for moving them can be specific and the names they gave
// still resolve.
type old struct {
	Core struct {
		Name      string `yaml:"name"`
		GoPackage string `yaml:"go_package"`
	} `yaml:"core"`
	Intent       string `yaml:"intent"`
	Architecture string `yaml:"architecture"`
	Language     string `yaml:"language"`
}

func readOld(data []byte) old {
	var o old
	_ = yaml.Unmarshal(data, &o)
	return o
}

// unknownField matches the decoder's message for a field the model lacks,
// "line 5: field core not found in type spore.Spore". The decoder, yaml.v3,
// is frozen, and the tests of every retired field pin the message.
var unknownField = regexp.MustCompile(`^(line \d+): field (\S+) not found in type (\S+)$`)

// explainRetired rewrites the decoder's message for a field an earlier
// format had into directions to where its fact lives now, keeping the line
// number, and reports whether it did. Other messages pass unchanged.
func explainRetired(msg string, o old) (string, bool) {
	m := unknownField.FindStringSubmatch(msg)
	if m == nil {
		return msg, false
	}
	line, field, typ := m[1], m[2], m[3]
	var hint string
	switch {
	case field == "core" && typ == "spore.Spore" && o.Language == "rails":
		hint = "core: removed — a Rails spore has no packages: say where a request enters under Components in spore.md, then delete this block"
	case field == "core" && typ == "spore.Spore":
		if gp := o.Core.GoPackage; gp != "" && gp != "main" {
			hint = "core: moved — make it an item under packages without kind: entry, and drop go_package: it is package " + gp + ", not a main package, and a package's Go name is the last element of its name"
		} else {
			hint = "core: moved — make it the first item under packages, with kind: entry, and drop go_package: an entry package is package main"
		}
	case field == "go_package" && typ == "spore.Package":
		hint = "go_package: removed — a package with kind: entry is package main; any other package's Go name is the last element of its name"
	case field == "intent" && typ == "spore.Spore":
		if f := o.Intent; f != "" && f != "spore.md" {
			hint = "intent: removed — zoom 0 always checks spore.md in the project root: move " + f + " there, then delete this line"
		} else {
			hint = "intent: removed — zoom 0 always checks spore.md in the project root; delete this line"
		}
	case field == "architecture" && typ == "spore.Spore":
		f := o.Architecture
		if f == "" {
			f = "that file"
		}
		hint = "architecture: removed — the intent half is always spore.md in the project root: rename " + f + " to spore.md, then delete this line"
	default:
		return msg, false
	}
	return line + ": " + hint, true
}

var kinds = map[string]bool{"": true, "entry": true, "internal": true, "shared": true}

// validate returns every problem that would leave a checker unable to trust
// s: required fields, known kinds, and names that must resolve to a declared
// package. What the names mean is each checker's business, not the loader's.
func validate(s *spore.Spore, o old) []string {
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

	// declared resolves names; seen finds packages declared twice. An old
	// core's name resolves, so moving the core is reported once, as moved,
	// and not again at every field that names it.
	declared := map[string]bool{}
	seen := map[string]bool{}
	var entries []string
	for i, p := range s.Packages {
		label := packageLabel(i, p)
		switch {
		case p.Name == "":
			add("%s: name is required", label)
		case seen[p.Name]:
			add("%s: declared more than once", label)
		}
		if p.Name != "" {
			if p.Kind == "entry" && !seen[p.Name] {
				entries = append(entries, p.Name)
			}
			seen[p.Name] = true
			declared[p.Name] = true
		}
		if !kinds[p.Kind] {
			add("%s.kind: %q is not entry, internal or shared", label, p.Kind)
		}
	}
	if c := o.Core.Name; c != "" && !declared[c] {
		declared[c] = true
		if gp := o.Core.GoPackage; gp == "" || gp == "main" {
			entries = append(entries, c) // where the directions put it
		}
	}

	gems := map[string]bool{}
	for _, d := range s.Dependencies {
		if gems[d] {
			add("dependencies: %q declared more than once", d)
		}
		gems[d] = true
	}

	models := map[string]bool{}
	for i, m := range s.Models {
		label := fmt.Sprintf("models[%d]", i)
		if m.Name != "" {
			label = "models[" + m.Name + "]"
		}
		switch {
		case m.Name == "":
			add("%s: name is required", label)
		case models[m.Name]:
			add("%s: declared more than once", label)
		}
		models[m.Name] = true
		fields := map[string]bool{}
		for _, f := range m.Fields {
			if fields[f.Name] {
				add("%s.fields[%s]: declared more than once", label, f.Name)
			}
			fields[f.Name] = true
		}
		relations := map[string]bool{}
		for _, r := range m.Relations {
			if relations[r.Name] {
				add("%s.relations[%s]: declared more than once", label, r.Name)
			}
			relations[r.Name] = true
		}
		for _, r := range m.Relations {
			if r.Through != "" && !relations[r.Through] {
				add("%s.relations[%s].through: %s has no relation %q", label, r.Name, m.Name, r.Through)
			}
		}
	}

	// A route is one method on one path, wherever it is declared.
	routes := map[string]string{}
	for _, ch := range s.ExternalChannels {
		for _, r := range ch.Routes {
			key := r.Method + " " + r.Path
			if first, ok := routes[key]; ok {
				add("external_channels[%s].routes[%s]: declared more than once (also under %s)", ch.Name, key, first)
				continue
			}
			routes[key] = ch.Name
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

	for i, p := range s.Packages {
		refs(packageLabel(i, p)+".imports", p.Imports)
		ref(packageLabel(i, p)+".parent", p.Parent)
	}
	for _, ch := range s.ExternalChannels {
		field := "external_channels[" + ch.Name + "].handled_by"
		cli := strings.EqualFold(ch.Type, "cli")
		switch {
		case ch.HandledBy != "" && !cli:
			add("%s: only a cli channel names the package that handles it", field)
		case ch.HandledBy != "":
			ref(field, ch.HandledBy)
		case cli && len(ch.Commands) > 0 && len(entries) == 0:
			add("%s: required — no package has kind: entry, so nothing says where the commands are handled", field)
		case cli && len(ch.Commands) > 0 && len(entries) > 1:
			add("%s: required — %d packages have kind: entry (%s); name the one that handles these commands", field, len(entries), strings.Join(entries, ", "))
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

// packageLabel names a package in a message: by its name, or by its position
// when it has none.
func packageLabel(i int, p spore.Package) string {
	if p.Name == "" {
		return "packages[" + strconv.Itoa(i) + "]"
	}
	return "packages[" + p.Name + "]"
}
