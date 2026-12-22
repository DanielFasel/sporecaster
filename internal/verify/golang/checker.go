// Package golang checks Go code against spore.yaml at zoom levels 1
// (skeleton), 2 (connections) and 3 (contracts).
//
// The module is loaded once, with type information, and every check reads
// from that one load: package names come from the build system, so build tags
// count; calls are resolved by type, so an import alias cannot hide os.Exit;
// and channels are matched by element type, not by any channel at all.
package golang

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"golang.org/x/tools/go/packages"
)

// Checker implements verify.Checker for Go projects.
type Checker struct{}

// unit is the core or one package: something spore.yaml declares and the
// checks treat alike.
type unit struct {
	name    string // as spore.yaml names it
	label   string // name, marked "(core)" for the core
	rel     string // directory relative to the root, slash-separated
	goName  string // the package clause its files must have
	files   []spore.File
	imports []string
	exports []spore.Export
	pkg     *packages.Package // nil if the build system found no package there
}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	units := unitsOf(s)
	var results []spore.Result

	// ── Zoom 1: skeleton ────────────────────────────────────────────────

	for _, u := range units {
		results = append(results, checkDir(u, root))
	}

	mod, err := loadModule(root, outsidePackages(s, units))
	if err != nil {
		return append(results, spore.Result{
			Zoom:   1,
			Label:  "Go module — loads",
			Issues: []string{err.Error()},
		})
	}
	byImportPath := map[string]*unit{}
	for _, u := range units {
		p := mod.importPath(u.rel)
		u.pkg = mod.byPath[p]
		byImportPath[p] = u
	}
	for _, u := range units {
		if dirExists(filepath.Join(root, filepath.FromSlash(u.rel))) {
			results = append(results, checkPackage(u))
		}
	}
	results = append(results, checkAllDeclared(mod, byImportPath))

	// ── Zoom 2: connections ─────────────────────────────────────────────

	loaded := func(name string) *unit {
		for _, u := range units {
			if u.name == name && u.pkg != nil {
				return u
			}
		}
		return nil
	}

	for _, u := range units {
		if u.pkg != nil {
			results = append(results, checkImports(u, byImportPath, mod))
		}
	}
	if core := loaded(s.Core.Name); core != nil {
		results = append(results, checkCLICommands(core, s.ExternalChannels)...)
	}
	if t := s.ErrorHandling.TerminatesAt; t != "" {
		exempt := false
		for _, u := range units {
			if t == u.name || t == u.goName {
				exempt = true
				continue
			}
			if u.pkg != nil {
				results = append(results, checkNoOsExit(u))
			}
		}
		if !exempt {
			results = append(results, spore.Result{
				Zoom:   2,
				Label:  "error_handling.terminates_at names a package",
				Issues: []string{fmt.Sprintf("no package in spore.yaml is named or declared %q", t)},
			})
		}
	}
	if s.ErrorHandling.SentinelsAreExported {
		for _, u := range units {
			if u.pkg != nil {
				results = append(results, checkExportedSentinels(u))
			}
		}
	}
	for _, g := range s.Goroutines {
		if u := loaded(g.StartedBy); u != nil {
			results = append(results, checkStartsGoroutine(u, g.Name))
		}
		if u := loaded(g.StoppedBy); u != nil {
			results = append(results, checkStopsGoroutine(u, g.Name))
		}
	}
	for _, ch := range s.InternalChannels {
		m := newChanMatcher(ch, loaded(ch.OwnedBy))
		if u := loaded(ch.OwnedBy); u != nil {
			results = append(results, checkMakesChannel(u, m))
		}
		for _, name := range ch.Senders {
			if u := loaded(name); u != nil {
				results = append(results, checkSendsOnChannel(u, m))
			}
		}
		for _, name := range ch.Receivers {
			if u := loaded(name); u != nil {
				results = append(results, checkReceivesFromChannel(u, m))
			}
		}
		if u := loaded(ch.ClosedBy); u != nil {
			results = append(results, checkClosesChannel(u, m))
		}
	}

	// ── Zoom 3: contracts ───────────────────────────────────────────────

	ifaces := interfaceResolver{units: units, mod: mod}
	for _, u := range units {
		if u.pkg != nil && len(u.exports) > 0 {
			results = append(results, checkExports(u, ifaces))
		}
	}

	for i := range results {
		sort.Strings(results[i].Issues)
	}
	return results
}

// Describe says what each zoom level checks in Go. A new check's level
// description must say what the level now checks.
func (c Checker) Describe(zoom int) string {
	switch zoom {
	case 1:
		return "Checking that every declared package directory exists with its declared files and holds a Go package with the declared name that type-checks, and that the module has no Go package spore.yaml does not declare. Files a build tag excludes do not count."
	case 2:
		return "Checking that the import graph matches spore.yaml, with no imports of undeclared packages, CLI commands are handled, os.Exit is used only where terminates_at allows, sentinel errors are exported, each goroutine is started by name and can be stopped where declared, and each internal channel is made, sent on, received from and closed, with its declared element type, where spore.yaml says."
	case 3:
		return "Checking the public contracts: exported symbols and their kinds, signatures (parameter names aside), struct fields, the methods of interfaces and of types that declare them, var/const types, and implements."
	}
	return ""
}

// unitsOf lists the core, if the spore has one, then every package, with the
// directory each resolves to.
func unitsOf(s *spore.Spore) []*unit {
	var units []*unit
	if c := s.Core; c.Name != "" {
		rel := c.GoPath
		if rel == "" {
			rel = "cmd/" + c.Name
		}
		goName := c.GoPackage
		if goName == "" {
			goName = "main"
		}
		units = append(units, &unit{
			name: c.Name, label: c.Name + " (core)", rel: cleanRel(rel), goName: goName,
			files: c.Files, imports: c.Imports, exports: c.Exports,
		})
	}
	for _, p := range s.Packages {
		rel := p.GoPath
		if rel == "" {
			rel = p.Name
			if s.GoLayout == "internal" {
				rel = "internal/" + p.Name
			}
		}
		units = append(units, &unit{
			name: p.Name, label: p.Name, rel: cleanRel(rel), goName: leafName(p.Name),
			files: p.Files, imports: p.Imports, exports: p.Exports,
		})
	}
	return units
}

func cleanRel(rel string) string {
	return path.Clean(filepath.ToSlash(rel))
}

// outsidePackages returns the import paths implements names that are not
// packages of the spore, such as "io" in io.Reader, so they load too.
func outsidePackages(s *spore.Spore, units []*unit) []string {
	known := map[string]bool{}
	for _, u := range units {
		known[u.name] = true
		known[u.goName] = true
	}
	seen := map[string]bool{}
	var extra []string
	for _, u := range units {
		for _, e := range u.exports {
			for _, name := range e.Implements {
				i := strings.LastIndex(name, ".")
				if i <= 0 {
					continue
				}
				q := name[:i]
				if !known[q] && !seen[q] {
					seen[q] = true
					extra = append(extra, q)
				}
			}
		}
	}
	return extra
}

// result starts a passing result; fail turns it into a failing one.
type result struct{ spore.Result }

func newResult(zoom int, u *unit, label string) *result {
	return &result{spore.Result{Zoom: zoom, Label: u.label + " — " + label, PackageName: u.name, OK: true}}
}

func (r *result) fail(format string, args ...any) {
	r.OK = false
	r.Issues = append(r.Issues, fmt.Sprintf(format, args...))
}
