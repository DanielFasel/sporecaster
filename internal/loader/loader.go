// Package loader reads spore.yaml into a *spore.Spore.
package loader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"gopkg.in/yaml.v3"
)

// Load reads the spore.yaml at path, and each spore/<area>.yaml beside it,
// into one spore. It rejects a file that is not a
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
	old := readOld(data)
	problems, earlierFormat, err := decode(data, &s, old, "")
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	areaProblems, areaEarlier, err := loadAreas(&s, filepath.Join(filepath.Dir(path), spore.AreaDir), old)
	if err != nil {
		return nil, err
	}
	problems = append(problems, areaProblems...)
	earlierFormat = earlierFormat || areaEarlier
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

// decode reads one spore.yaml file into s, strictly, and returns the
// problems it found, each prefixed with prefix, and whether one was a field
// an earlier format had. It returns an error only for a file it cannot read
// at all.
func decode(data []byte, s *spore.Spore, o old, prefix string) ([]string, bool, error) {
	var problems []string
	earlier := false
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // a misspelt key must not switch a check off silently
	if err := dec.Decode(s); err != nil && !errors.Is(err, io.EOF) {
		// A TypeError still decodes everything it does not list, so the
		// names can be checked too; anything else leaves nothing to check.
		var typeErr *yaml.TypeError
		if !errors.As(err, &typeErr) {
			return nil, false, err
		}
		for _, msg := range typeErr.Errors {
			explained, retired := explainRetired(msg, o)
			problems = append(problems, prefix+explained)
			earlier = earlier || retired
		}
	}
	return problems, earlier, nil
}

// loadAreas merges each spore/<area>.yaml under dir into s: its packages,
// goroutines, internal channels and flows are added, marked with their
// area, and its channels are added — or, for a channel another file
// declares, only its commands, so one command line can span areas. Only the
// root names the app and its app-wide settings. A Rails area has no
// spore.yaml: Rails records its shape itself.
func loadAreas(s *spore.Spore, dir string, o old) ([]string, bool, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var problems []string
	earlier := false
	var extensions []spore.ExternalChannel
	extendedIn := map[int]string{} // extensions index → its file
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		area := strings.TrimSuffix(e.Name(), ".yaml")
		file := spore.AreaFile(area, ".yaml")
		if s.Language == "rails" {
			problems = append(problems, file+": a Rails area has no spore.yaml — Rails records its own shape; keep "+spore.AreaFile(area, ".md")+" only")
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, false, err
		}
		var a spore.Spore
		found, retired, err := decode(data, &a, o, file+": ")
		if err != nil {
			return nil, false, fmt.Errorf("parsing %s: %w", file, err)
		}
		problems = append(problems, found...)
		earlier = earlier || retired
		for field, set := range map[string]bool{
			"app": a.App != "", "description": a.Description != "", "language": a.Language != "",
			"go_layout": a.GoLayout != "", "error_handling": a.ErrorHandling != (spore.ErrorHandling{}),
		} {
			if set {
				problems = append(problems, fmt.Sprintf("%s: %s: only the root spore.yaml sets it", file, field))
			}
		}
		for _, p := range a.Packages {
			p.Area = area
			s.Packages = append(s.Packages, p)
		}
		s.Goroutines = append(s.Goroutines, a.Goroutines...)
		s.InternalChannels = append(s.InternalChannels, a.InternalChannels...)
		for _, f := range a.Flows {
			f.Area = area
			s.Flows = append(s.Flows, f)
		}
		for _, ch := range a.ExternalChannels {
			for i := range ch.Commands {
				ch.Commands[i].Area = area
			}
			if ch.Type == "" && ch.Description == "" && ch.HandledBy == "" {
				extendedIn[len(extensions)] = file
				extensions = append(extensions, ch)
				continue
			}
			s.ExternalChannels = append(s.ExternalChannels, ch)
		}
	}
	for i, ext := range extensions {
		j := slices.IndexFunc(s.ExternalChannels, func(ch spore.ExternalChannel) bool { return ch.Name == ext.Name })
		if j < 0 {
			problems = append(problems, fmt.Sprintf("%s: external_channels[%s]: no spore file declares this channel — give it a type to declare it here, or add its commands where it is declared", extendedIn[i], ext.Name))
			continue
		}
		s.ExternalChannels[j].Commands = append(s.ExternalChannels[j].Commands, ext.Commands...)
	}
	return problems, earlier, nil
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
	case field == "models" && typ == "spore.Spore" && o.Language == "rails":
		hint = "models: removed — the model classes and db/schema.rb are the record: name each model under Components in spore.md, then delete this block"
	case field == "dependencies" && typ == "spore.Spore" && o.Language == "rails":
		hint = "dependencies: moved — list each gem under ## Dependencies in spore.md, with why it is there, then delete this block"
	case field == "routes" && typ == "spore.ExternalChannel" && o.Language == "rails":
		hint = "routes: removed — config/routes.rb is the record: list the actions each feature serves on its **Serves.** line in spore.md, then delete this channel"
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

	channels := map[string]bool{}
	for _, ch := range s.ExternalChannels {
		if channels[ch.Name] {
			add("external_channels[%s]: declared more than once — declare a channel once, and add commands to it from other areas by its name alone", ch.Name)
		}
		channels[ch.Name] = true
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
	where := ""
	if p.Area != "" {
		where = spore.AreaFile(p.Area, ".yaml") + ": "
	}
	if p.Name == "" {
		return where + "packages[" + strconv.Itoa(i) + "]"
	}
	return where + "packages[" + p.Name + "]"
}
