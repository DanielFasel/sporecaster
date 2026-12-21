package golang

import (
	"fmt"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

type Checker struct{}

func (c Checker) Run(s *spore.Spore, root string) []spore.Result {
	var results []spore.Result

	corePath := resolveCorePath(s, root)
	corePkg := coreGoPackage(s)

	// ── Zoom 1: structure ───────────────────────────────────────────────

	for _, pkg := range s.Packages {
		if pkg.Parent == "" {
			continue
		}
		if !packageExists(s.Packages, pkg.Parent) {
			results = append(results, spore.Result{
				Zoom:        1,
				Label:       fmt.Sprintf("%s — parent %q declared but not found in spore.yaml", pkg.Name, pkg.Parent),
				PackageName: pkg.Name,
				OK:          false,
				Issues:      []string{fmt.Sprintf("declared parent %q not found in spore.yaml", pkg.Parent)},
			})
		}
	}

	results = append(results, withPkg(checkDir(s.Core.Name+" (core)", corePath, s.Core.Files), s.Core.Name))
	if dirExists(corePath) {
		results = append(results, withPkg(checkPkgDecl(s.Core.Name+" (core)", corePath, corePkg), s.Core.Name))
	}

	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		results = append(results, withPkg(checkDir(pkg.Name, pkgPath, pkg.Files), pkg.Name))
		if dirExists(pkgPath) {
			results = append(results, withPkg(checkPkgDecl(pkg.Name, pkgPath, leafName(pkg.Name)), pkg.Name))
		}
	}

	// ── Zoom 2: connections ─────────────────────────────────────────────

	modulePath, err := readModulePath(root)
	if err != nil {
		results = append(results, spore.Result{
			Zoom:   2,
			Label:  "module path",
			OK:     false,
			Issues: []string{err.Error()},
		})
		return results
	}

	knownPkgs := buildKnownImportPaths(s, modulePath)

	if dirExists(corePath) {
		results = append(results, withPkg(checkImports(s.Core.Name+" (core)", corePath, knownPkgs, s.Core.Imports), s.Core.Name))
	}
	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		if dirExists(pkgPath) {
			results = append(results, withPkg(checkImports(pkg.Name, pkgPath, knownPkgs, pkg.Imports), pkg.Name))
		}
	}

	if dirExists(corePath) {
		results = append(results, withPkgSlice(checkCLICommands(s.Core.Name+" (core)", corePath, s.ExternalChannels), s.Core.Name)...)
	}

	if s.ErrorHandling.TerminatesAt != "" {
		if corePkg != s.ErrorHandling.TerminatesAt && dirExists(corePath) {
			results = append(results, withPkg(checkNoOsExit(s.Core.Name+" (core)", corePath), s.Core.Name))
		}
		for _, pkg := range s.Packages {
			if leafName(pkg.Name) == s.ErrorHandling.TerminatesAt {
				continue
			}
			pkgPath := resolvePkgPath(s, pkg, root)
			if dirExists(pkgPath) {
				results = append(results, withPkg(checkNoOsExit(pkg.Name, pkgPath), pkg.Name))
			}
		}
	}

	if s.ErrorHandling.SentinelsAreExported {
		if dirExists(corePath) {
			results = append(results, withPkg(checkExportedSentinels(s.Core.Name+" (core)", corePath), s.Core.Name))
		}
		for _, pkg := range s.Packages {
			pkgPath := resolvePkgPath(s, pkg, root)
			if dirExists(pkgPath) {
				results = append(results, withPkg(checkExportedSentinels(pkg.Name, pkgPath), pkg.Name))
			}
		}
	}

	// goroutines
	for _, gr := range s.Goroutines {
		if gr.StartedBy != "" {
			if path := resolveNamedPkgPath(s, gr.StartedBy, root); dirExists(path) {
				results = append(results, withPkg(checkSpawnsGoroutines(gr.StartedBy+" — goroutine: "+gr.Name, path), gr.StartedBy))
			}
		}
		if gr.StoppedBy != "" {
			if path := resolveNamedPkgPath(s, gr.StoppedBy, root); dirExists(path) {
				results = append(results, withPkg(checkClosesChannel(gr.StoppedBy+" — stops goroutine: "+gr.Name, path), gr.StoppedBy))
			}
		}
	}

	// internal channels
	for _, ch := range s.InternalChannels {
		if ch.OwnedBy != "" {
			if path := resolveNamedPkgPath(s, ch.OwnedBy, root); dirExists(path) {
				results = append(results, withPkg(checkMakesChannel(ch.OwnedBy+" — owns channel: "+ch.Name, path), ch.OwnedBy))
			}
		}
		for _, sender := range ch.Senders {
			if path := resolveNamedPkgPath(s, sender, root); dirExists(path) {
				results = append(results, withPkg(checkSendsToChannel(sender+" — sends to channel: "+ch.Name, path), sender))
			}
		}
		for _, receiver := range ch.Receivers {
			if path := resolveNamedPkgPath(s, receiver, root); dirExists(path) {
				results = append(results, withPkg(checkReceivesFromChannel(receiver+" — receives from channel: "+ch.Name, path), receiver))
			}
		}
		if ch.ClosedBy != "" {
			if path := resolveNamedPkgPath(s, ch.ClosedBy, root); dirExists(path) {
				results = append(results, withPkg(checkClosesChannel(ch.ClosedBy+" — closes channel: "+ch.Name, path), ch.ClosedBy))
			}
		}
	}

	// ── Zoom 3: exports ─────────────────────────────────────────────────

	if dirExists(corePath) && len(s.Core.Exports) > 0 {
		results = append(results, withPkg(checkExports(s.Core.Name+" (core)", corePath, s.Core.Exports), s.Core.Name))
	}

	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		if dirExists(pkgPath) && len(pkg.Exports) > 0 {
			results = append(results, withPkg(checkExports(pkg.Name, pkgPath, pkg.Exports), pkg.Name))
		}
	}

	return results
}

func resolveNamedPkgPath(s *spore.Spore, name, root string) string {
	if name == s.Core.Name {
		return resolveCorePath(s, root)
	}
	for _, pkg := range s.Packages {
		if pkg.Name == name {
			return resolvePkgPath(s, pkg, root)
		}
	}
	return ""
}

func resolveCorePath(s *spore.Spore, root string) string {
	if s.Core.GoPath != "" {
		return filepath.Join(root, filepath.FromSlash(s.Core.GoPath))
	}
	return filepath.Join(root, "cmd", s.Core.Name)
}

func coreGoPackage(s *spore.Spore) string {
	if s.Core.GoPackage != "" {
		return s.Core.GoPackage
	}
	return "main"
}

func resolvePkgPath(s *spore.Spore, pkg spore.Package, root string) string {
	if pkg.GoPath != "" {
		return filepath.Join(root, filepath.FromSlash(pkg.GoPath))
	}
	if s.GoLayout == "internal" {
		return filepath.Join(root, "internal", filepath.FromSlash(pkg.Name))
	}
	return filepath.Join(root, filepath.FromSlash(pkg.Name))
}

func buildKnownImportPaths(s *spore.Spore, modulePath string) map[string]string {
	known := map[string]string{}
	for _, pkg := range s.Packages {
		known[resolveImportPath(s, pkg, modulePath)] = pkg.Name
	}
	return known
}

func withPkg(r spore.Result, name string) spore.Result {
	r.PackageName = name
	return r
}

func withPkgSlice(rs []spore.Result, name string) []spore.Result {
	for i := range rs {
		rs[i].PackageName = name
	}
	return rs
}

func resolveImportPath(s *spore.Spore, pkg spore.Package, modulePath string) string {
	if pkg.GoPath != "" {
		return modulePath + "/" + pkg.GoPath
	}
	if s.GoLayout == "internal" {
		return modulePath + "/internal/" + pkg.Name
	}
	return modulePath + "/" + pkg.Name
}
