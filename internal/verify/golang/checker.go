package golang

import (
	"fmt"
	"path/filepath"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify"
)

type Checker struct{}

func (c Checker) Run(s *spore.Spore, root string) []verify.Result {
	var results []verify.Result

	corePath := resolveCorePath(s, root)
	corePkg := coreGoPackage(s)

	// ── Zoom 1: structure ───────────────────────────────────────────────

	for _, pkg := range s.Packages {
		if pkg.Parent == "" {
			continue
		}
		if !packageExists(s.Packages, pkg.Parent) {
			results = append(results, verify.Result{
				Zoom:   1,
				Label:  fmt.Sprintf("%s — parent %q declared but not found in spec", pkg.Name, pkg.Parent),
				OK:     false,
				Issues: []string{fmt.Sprintf("declared parent %q not found in spec", pkg.Parent)},
			})
		}
	}

	results = append(results, checkDir(s.Core.Name+" (core)", corePath, s.Core.Files))
	if dirExists(corePath) {
		results = append(results, checkPkgDecl(s.Core.Name+" (core)", corePath, corePkg))
	}

	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		results = append(results, checkDir(pkg.Name, pkgPath, pkg.Files))
		if dirExists(pkgPath) {
			results = append(results, checkPkgDecl(pkg.Name, pkgPath, leafName(pkg.Name)))
		}
	}

	// ── Zoom 2: connections ─────────────────────────────────────────────

	modulePath, err := readModulePath(root)
	if err != nil {
		results = append(results, verify.Result{
			Zoom:   2,
			Label:  "module path",
			OK:     false,
			Issues: []string{err.Error()},
		})
		return results
	}

	knownPkgs := buildKnownImportPaths(s, modulePath)

	if dirExists(corePath) {
		results = append(results, checkImports(s.Core.Name+" (core)", corePath, knownPkgs, s.Core.Imports))
	}
	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		if dirExists(pkgPath) {
			results = append(results, checkImports(pkg.Name, pkgPath, knownPkgs, pkg.Imports))
		}
	}

	if dirExists(corePath) {
		results = append(results, checkCLICommands(s.Core.Name+" (core)", corePath, s.ExternalChannels)...)
	}

	if s.ErrorHandling.TerminatesAt != "" {
		if corePkg != s.ErrorHandling.TerminatesAt && dirExists(corePath) {
			results = append(results, checkNoOsExit(s.Core.Name+" (core)", corePath))
		}
		for _, pkg := range s.Packages {
			if leafName(pkg.Name) == s.ErrorHandling.TerminatesAt {
				continue
			}
			pkgPath := resolvePkgPath(s, pkg, root)
			if dirExists(pkgPath) {
				results = append(results, checkNoOsExit(pkg.Name, pkgPath))
			}
		}
	}

	if s.ErrorHandling.SentinelsAreExported {
		if dirExists(corePath) {
			results = append(results, checkExportedSentinels(s.Core.Name+" (core)", corePath))
		}
		for _, pkg := range s.Packages {
			pkgPath := resolvePkgPath(s, pkg, root)
			if dirExists(pkgPath) {
				results = append(results, checkExportedSentinels(pkg.Name, pkgPath))
			}
		}
	}

	// goroutines
	for _, gr := range s.Goroutines {
		if gr.StartedBy != "" {
			if path := resolveNamedPkgPath(s, gr.StartedBy, root); dirExists(path) {
				results = append(results, checkSpawnsGoroutines(gr.StartedBy+" — goroutine: "+gr.Name, path))
			}
		}
		if gr.StoppedBy != "" {
			if path := resolveNamedPkgPath(s, gr.StoppedBy, root); dirExists(path) {
				results = append(results, checkClosesChannel(gr.StoppedBy+" — stops goroutine: "+gr.Name, path))
			}
		}
	}

	// internal channels
	for _, ch := range s.InternalChannels {
		if ch.OwnedBy != "" {
			if path := resolveNamedPkgPath(s, ch.OwnedBy, root); dirExists(path) {
				results = append(results, checkMakesChannel(ch.OwnedBy+" — owns channel: "+ch.Name, path))
			}
		}
		for _, sender := range ch.Senders {
			if path := resolveNamedPkgPath(s, sender, root); dirExists(path) {
				results = append(results, checkSendsToChannel(sender+" — sends to channel: "+ch.Name, path))
			}
		}
		for _, receiver := range ch.Receivers {
			if path := resolveNamedPkgPath(s, receiver, root); dirExists(path) {
				results = append(results, checkReceivesFromChannel(receiver+" — receives from channel: "+ch.Name, path))
			}
		}
		if ch.ClosedBy != "" {
			if path := resolveNamedPkgPath(s, ch.ClosedBy, root); dirExists(path) {
				results = append(results, checkClosesChannel(ch.ClosedBy+" — closes channel: "+ch.Name, path))
			}
		}
	}

	// ── Zoom 3: exports ─────────────────────────────────────────────────

	if dirExists(corePath) && len(s.Core.Exports) > 0 {
		results = append(results, checkExports(s.Core.Name+" (core)", corePath, s.Core.Exports))
	}

	for _, pkg := range s.Packages {
		pkgPath := resolvePkgPath(s, pkg, root)
		if dirExists(pkgPath) && len(pkg.Exports) > 0 {
			results = append(results, checkExports(pkg.Name, pkgPath, pkg.Exports))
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

func resolveImportPath(s *spore.Spore, pkg spore.Package, modulePath string) string {
	if pkg.GoPath != "" {
		return modulePath + "/" + pkg.GoPath
	}
	if s.GoLayout == "internal" {
		return modulePath + "/internal/" + pkg.Name
	}
	return modulePath + "/" + pkg.Name
}
