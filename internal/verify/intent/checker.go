// Package intent verifies the intent half of the spore (spore.md) against
// the shape half (spore.yaml).
//
// The prose cannot be checked by a script, but its edges can: the sections it
// must have, the feature IDs it declares, the components it names, and whether
// every entry point and flow in spore.yaml belongs to a documented feature.
// These checks keep the two halves linked so neither can drift far without
// verify failing.
//
// A spore may be split into areas: the root spore.md lists them under
// "## Areas", and each is spore/<area>.md, with spore/<area>.yaml where the
// language declares shape in spore.yaml. Each area's parts are described
// in its own file, and its entry points serve its own features or the
// root's, which holds the features that span areas.
package intent

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// zoomLevel is the level reported for these checks: intent sits above the
// skeleton (zoom 1), because it is what the skeleton is derived from.
const zoomLevel = 0

// fileName is the intent half of every spore. It has no other name, and no
// setting turns these checks off.
const fileName = "spore.md"

var areaName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Checker implements verify.Checker for spore.md. It always runs: a project
// without spore.md fails zoom 0, since a spore is both halves.
type Checker struct{}

// part is one file of the intent half: the root spore.md, or an area's.
type part struct {
	area string // "" for the root
	file string // as messages name it
	doc  document
}

// prefix leads an issue found in p: nothing for the root, which every
// message has always meant, and the file for an area.
func (p part) prefix() string {
	if p.area == "" {
		return ""
	}
	return p.file + ": "
}

// spec is every file of the intent half, and the area spore.yaml files
// that have no spore.md.
type spec struct {
	parts   []part // the root first, then the areas by name
	orphans []string
}

func (sp spec) root() part    { return sp.parts[0] }
func (sp spec) split() bool   { return len(sp.parts) > 1 || len(sp.orphans) > 0 || sp.hasAreasSection() }
func (sp spec) areas() []part { return sp.parts[1:] }

func (sp spec) hasAreasSection() bool {
	_, ok := sp.parts[0].doc.sections["areas"]
	return ok
}

// part returns the file of area, if it has one.
func (sp spec) part(area string) (part, bool) {
	for _, p := range sp.parts {
		if p.area == area {
			return p, true
		}
	}
	return part{}, false
}

// featureArea returns the area whose file declares the feature id.
func (sp spec) featureArea(id string) (string, bool) {
	for _, p := range sp.parts {
		if p.doc.hasFeature(id) {
			return p.area, true
		}
	}
	return "", false
}

// readSpec reads the root spore.md in root and every spore/<area>.md. It
// fails only when the root file cannot be read.
func readSpec(root string) (spec, error) {
	data, err := os.ReadFile(filepath.Join(root, fileName))
	if err != nil {
		return spec{}, err
	}
	sp := spec{parts: []part{{file: fileName, doc: parse(string(data))}}}
	entries, err := os.ReadDir(filepath.Join(root, spore.AreaDir))
	if errors.Is(err, fs.ErrNotExist) {
		return sp, nil
	}
	if err != nil {
		return spec{}, err
	}
	described := map[string]bool{}
	var yamls []string
	for _, e := range entries {
		name := e.Name()
		switch {
		case e.IsDir():
		case strings.HasSuffix(name, ".md"):
			area := strings.TrimSuffix(name, ".md")
			data, err := os.ReadFile(filepath.Join(root, spore.AreaDir, name))
			if err != nil {
				return spec{}, err
			}
			sp.parts = append(sp.parts, part{area: area, file: spore.AreaFile(area, ".md"), doc: parse(string(data))})
			described[area] = true
		case strings.HasSuffix(name, ".yaml"):
			yamls = append(yamls, strings.TrimSuffix(name, ".yaml"))
		}
	}
	for _, area := range yamls {
		if !described[area] {
			sp.orphans = append(sp.orphans, area)
		}
	}
	return sp, nil
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	name := fileName
	sp, err := readSpec(root)
	if errors.Is(err, fs.ErrNotExist) {
		return []spore.Result{result(name+" — document present", []string{
			"no spore.md in the project root: every spore has one, its intent half; .sporecaster/reference.md gives its format",
		})}
	}
	if err != nil {
		return []spore.Result{result(name+" — document present", []string{err.Error()})}
	}
	results := []spore.Result{
		result(name+" — document present", nil),
		checkSections(name, sp),
	}
	if sp.split() {
		results = append(results, checkAreas(sp))
	}
	results = append(results,
		checkFeatureIDs(name, sp),
		checkSuperseded(name, sp),
		checkComponents(name, s, sp),
		checkEntryPoints(name, s, sp),
		checkFlows(name, s, sp),
		checkPlaceholders(name, s, sp),
	)
	if sp.split() {
		results = append(results, checkDependencies(sp))
	}
	return results
}

// Describe says what the intent checks cover. They report only at zoom 0.
func (c Checker) Describe(zoom int) string {
	if zoom != zoomLevel {
		return ""
	}
	return "Checking that spore.md exists, has its required sections, names every package in spore.yaml as a component, that every command and flow belongs to a documented feature, that a superseded feature names the one replacing it, and that no template placeholder is left outside a file marked as a seed — and, in a spore split into areas, that the areas listed are the area files, each describing its own parts and features."
}

// checkSections: the root needs Intent, Components and Features — or, once
// the spore is split, Areas in place of Features, which may then live in
// the areas alone; each area needs Intent, Components and Features.
func checkSections(name string, sp spec) spore.Result {
	var issues []string
	for _, p := range sp.parts {
		required := []string{"intent", "components", "features"}
		if p.area == "" && sp.split() {
			required = []string{"intent", "components", "areas"}
		}
		for _, sec := range required {
			if _, ok := p.doc.sections[sec]; !ok {
				issues = append(issues, fmt.Sprintf("%smissing section \"## %s\"", p.prefix(), titleCase(sec)))
			}
		}
	}
	label := name + " — required sections (intent, components, features)"
	if sp.split() {
		label = name + " — required sections (intent, components, and areas in the root or features in each area)"
	}
	return result(label, issues)
}

// checkAreas: the areas the root lists under "## Areas" are exactly the
// spore/<area>.md files, and every spore/<area>.yaml has its spore.md.
func checkAreas(sp spec) spore.Result {
	var issues []string
	listed := sp.root().doc.listNames("areas")
	for _, p := range sp.areas() {
		if !areaName.MatchString(p.area) {
			issues = append(issues, fmt.Sprintf("%s: an area's name is lower-case kebab-case", p.file))
		}
		if !listed[p.area] {
			issues = append(issues, fmt.Sprintf("%s is not listed under \"## Areas\" in spore.md", p.file))
		}
	}
	for area := range listed {
		if _, ok := sp.part(area); !ok {
			issues = append(issues, fmt.Sprintf("area %q is listed under \"## Areas\", but there is no %s", area, spore.AreaFile(area, ".md")))
		}
	}
	for _, area := range sp.orphans {
		issues = append(issues, fmt.Sprintf("%s has no %s: an area is described before its shape is declared", spore.AreaFile(area, ".yaml"), spore.AreaFile(area, ".md")))
	}
	sort.Strings(issues)
	return result(fileName+" — the areas listed are the area files", issues)
}

func checkFeatureIDs(name string, sp spec) spore.Result {
	var issues []string
	seen := map[string]string{} // id → the file that declared it first
	count := 0
	for _, p := range sp.parts {
		for _, h := range p.doc.badHeadings {
			issues = append(issues, fmt.Sprintf("%sfeature heading %q must read \"### <id>: <title>\"", p.prefix(), h))
		}
		for _, f := range p.doc.features {
			count++
			if !featureID.MatchString(f.ID) {
				issues = append(issues, fmt.Sprintf("%sfeature id %q must be lower-case kebab-case", p.prefix(), f.ID))
			}
			switch first, ok := seen[f.ID]; {
			case ok && first == p.file:
				issues = append(issues, fmt.Sprintf("%sfeature id %q declared more than once", p.prefix(), f.ID))
			case ok:
				issues = append(issues, fmt.Sprintf("%sfeature id %q declared more than once (also in %s)", p.prefix(), f.ID, first))
			default:
				seen[f.ID] = p.file
			}
		}
		if len(p.doc.badHeadings) > 0 {
			count++
		}
	}
	if count == 0 {
		issues = append(issues, "no features declared under \"## Features\"")
	}
	return result(name+" — feature ids are unique and well-formed", issues)
}

// checkSuperseded: a feature on its way out names, on its **Superseded by**
// line, the feature that replaces it — one that is declared, is not itself,
// and is not on its way out too — so the replacement is always findable and
// the old feature is removed once it lands.
func checkSuperseded(name string, sp spec) spore.Result {
	var issues []string
	superseded := map[string]bool{}
	for _, p := range sp.parts {
		for _, f := range p.doc.features {
			if f.Superseded {
				superseded[f.ID] = true
			}
		}
	}
	for _, p := range sp.parts {
		for _, f := range p.doc.features {
			by := f.SupersededBy
			switch {
			case !f.Superseded:
			case by == "":
				issues = append(issues, fmt.Sprintf("%sfeature %q: its **Superseded by** line names no feature in backticks", p.prefix(), f.ID))
			case by == f.ID:
				issues = append(issues, fmt.Sprintf("%sfeature %q is superseded by itself", p.prefix(), f.ID))
			case !featureDeclared(sp, by):
				issues = append(issues, fmt.Sprintf("%sfeature %q is superseded by %q, which is not declared under \"## Features\"", p.prefix(), f.ID, by))
			case superseded[by]:
				issues = append(issues, fmt.Sprintf("%sfeature %q is superseded by %q, which is superseded too: name the feature that stays", p.prefix(), f.ID, by))
			}
		}
	}
	return result(name+" — every superseded feature names its replacement", issues)
}

func featureDeclared(sp spec, id string) bool {
	_, ok := sp.featureArea(id)
	return ok
}

// checkComponents requires every package in the spore to be named in
// `backticks` in the components section of its own file: the root's for a
// package the root spore.yaml declares, an area's for one its spore.yaml
// declares. The reverse is not checked: the document may describe
// components the spore does not cover, which is how doc-only parts of a
// mixed project are recorded.
func checkComponents(name string, s *spore.Spore, sp spec) spore.Result {
	var issues []string
	for _, pkg := range s.Packages {
		p, ok := sp.part(pkg.Area)
		if !ok {
			continue // checkAreas reports the area without its spore.md
		}
		if !p.doc.codeSpans("components")[pkg.Name] {
			where := ""
			if p.area != "" {
				where = " of " + p.file
			}
			issues = append(issues, fmt.Sprintf("package %q is not named in \"## Components\"%s", pkg.Name, where))
		}
	}
	return result(name+" — every package in spore.yaml is described as a component", issues)
}

// checkEntryPoints requires every command to name a feature the document
// declares, so no way into the system exists without its intent being
// written down and reviewed.
func checkEntryPoints(name string, s *spore.Spore, sp spec) spore.Result {
	var issues []string
	for _, ch := range s.ExternalChannels {
		for _, cmd := range ch.Commands {
			issues = appendFeatureIssue(issues, sp, fmt.Sprintf("%s command %q", ch.Name, cmd.Name), cmd.Feature, cmd.Area)
		}
	}
	return result(name+" — every entry point belongs to a documented feature", issues)
}

func checkFlows(name string, s *spore.Spore, sp spec) spore.Result {
	var issues []string
	for _, f := range s.Flows {
		issues = appendFeatureIssue(issues, sp, fmt.Sprintf("flow %q", f.Name), f.Feature, f.Area)
	}
	return result(name+" — every flow belongs to a documented feature", issues)
}

// appendFeatureIssue checks that what — declared in area, "" for the root —
// names a feature that is declared in its own file or in the root.
func appendFeatureIssue(issues []string, sp spec, what, id, area string) []string {
	if area != "" {
		what = spore.AreaFile(area, ".yaml") + ": " + what
	}
	featureArea, found := sp.featureArea(id)
	switch {
	case id == "":
		return append(issues, what+" has no feature")
	case !found:
		return append(issues, fmt.Sprintf("%s names feature %q, which is not declared under \"## Features\"", what, id))
	case featureArea != "" && featureArea != area:
		return append(issues, fmt.Sprintf("%s names feature %q, which is in %s: an entry point lives in its feature's area, and a feature that spans areas in the root", what, id, spore.AreaFile(featureArea, ".md")))
	}
	return issues
}

// seedStatus is the one status a spore.md file may declare: a file still
// being written, whose placeholders are its open questions.
const seedStatus = "seed"

// checkPlaceholders fails while a template placeholder — text in double
// braces — is left in a spore.md file outside code, or in the app's
// description in spore.yaml. A spore straight from init therefore fails
// verify, and says what is left to fill in.
//
// A file whose "Status: **seed**" line says it is still being written keeps
// its placeholders as notes, the questions it carries, and passes; the
// root's seed covers the app's description too. A seed with no placeholder
// left is complete and fails until the line goes, so the status is decided
// by the placeholders, never by memory.
func checkPlaceholders(name string, s *spore.Spore, sp spec) spore.Result {
	var issues, notes []string
	var seeds []string
	for _, p := range sp.parts {
		seed := false
		switch p.doc.status {
		case "":
		case seedStatus:
			seed = true
			seeds = append(seeds, p.file)
			if len(p.doc.placeholders) == 0 && (p.area != "" || placeholderRE.FindString(s.Description) == "") {
				issues = append(issues, fmt.Sprintf("%sline %d: Status says seed, but no placeholder is left — the file is complete; remove the Status line", p.prefix(), p.doc.statusLine))
			}
		default:
			issues = append(issues, fmt.Sprintf("%sline %d: Status %q is not one sporecaster knows — a file still being written is a seed; a complete one has no Status line", p.prefix(), p.doc.statusLine, p.doc.status))
		}
		for _, ph := range p.doc.placeholders {
			msg := fmt.Sprintf("%sline %d: %s", p.prefix(), ph.line, shorten(ph.text, 72))
			if seed {
				notes = append(notes, "open in a seed: "+msg)
			} else {
				issues = append(issues, msg)
			}
		}
	}
	if p := placeholderRE.FindString(s.Description); p != "" {
		msg := "spore.yaml description: " + shorten(p, 72)
		if sp.root().doc.status == seedStatus {
			notes = append(notes, "open in a seed: "+msg)
		} else {
			issues = append(issues, msg)
		}
	}
	label := name + " — no template placeholders left"
	if len(seeds) > 0 {
		label += ", except as the open questions of a seed (" + strings.Join(seeds, ", ") + ")"
	}
	r := result(label, issues)
	r.Notes = notes
	return r
}

// checkDependencies: in a split spore, each library is listed under
// "## Dependencies" in one file — the root for the app-wide ones, an area
// for one only it needs — so its reason has one home.
func checkDependencies(sp spec) spore.Result {
	var issues []string
	where := map[string][]string{}
	for _, p := range sp.parts {
		for lib := range p.doc.codeSpans("dependencies") {
			where[lib] = append(where[lib], p.file)
		}
	}
	for lib, files := range where {
		if len(files) > 1 {
			issues = append(issues, fmt.Sprintf("%s: listed under \"## Dependencies\" in %s — list it once, in the root if more than one area needs it", lib, strings.Join(files, " and ")))
		}
	}
	sort.Strings(issues)
	return result(fileName+" — each dependency listed in one file", issues)
}

func shorten(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…}}"
	}
	return s
}

func result(label string, issues []string) spore.Result {
	return spore.Result{Zoom: zoomLevel, Label: label, OK: len(issues) == 0, Issues: issues}
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}
