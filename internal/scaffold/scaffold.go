// Package scaffold writes what `sporecaster init` puts into a project.
//
// A project owns spore.md, spore.yaml, progress.md and AGENTS.md: the first
// three are written only when missing, and AGENTS.md only ever gains or
// refreshes one marked block. Sporecaster owns .sporecaster/: New and
// Existing write its files when missing, Update rewrites them and removes
// files no longer shipped.
package scaffold

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/DanielFasel/sporecaster/assets"
)

// Mode is what init does.
type Mode string

const (
	New      Mode = "new"      // start a project from the templates
	Existing Mode = "existing" // adopt existing code: New, plus the convert agent
	Update   Mode = "update"   // refresh what sporecaster owns, nothing else
)

// toolDir holds the files sporecaster owns in a project.
const toolDir = ".sporecaster"

const (
	pointerStart = "<!-- sporecaster -->"
	pointerEnd   = "<!-- /sporecaster -->"
)

// Run writes the files mode calls for into the project at root, for
// language, and reports every file it writes, skips or removes to out.
func Run(root string, mode Mode, language string, out io.Writer) error {
	if mode != New && mode != Existing && mode != Update {
		return fmt.Errorf("unknown init mode %q", mode)
	}
	dir := filepath.Join(root, toolDir)
	// convert.md is deleted once a conversion is complete; Update must not
	// bring it back.
	withConvert := mode == Existing ||
		(mode == Update && fileExists(filepath.Join(dir, "agents", "convert.md")))
	files, err := assets.ToolFiles(language, withConvert)
	if err != nil {
		return err
	}

	w := writer{out: out}
	if mode != Update {
		tmpl, err := assets.SporeTemplate(language)
		if err != nil {
			return err
		}
		for _, f := range []struct {
			name string
			data []byte
		}{
			{"spore.md", assets.TemplateIntent},
			{"spore.yaml", tmpl},
			{"progress.md", []byte(progressContent(mode))},
		} {
			if err := w.write(filepath.Join(root, f.name), f.data, false); err != nil {
				return err
			}
		}
	}

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := w.write(filepath.Join(dir, filepath.FromSlash(p)), files[p], mode == Update); err != nil {
			return err
		}
	}
	if mode == Update {
		if err := w.removeUnshipped(dir, files); err != nil {
			return err
		}
	}
	if err := w.writeAgentsPointer(filepath.Join(root, "AGENTS.md")); err != nil {
		return err
	}

	fmt.Fprintln(out)
	switch mode {
	case New:
		fmt.Fprintln(out, "project initialized.")
		fmt.Fprintln(out, "describe the app in spore.md, define its shape in spore.yaml, then run `sporecaster verify`.")
	case Existing:
		fmt.Fprintln(out, "sporecaster added to existing project.")
		fmt.Fprintln(out, "open "+toolDir+"/agents/convert.md for next steps, then run `sporecaster verify`.")
	case Update:
		fmt.Fprintln(out, "refreshed "+toolDir+"/ and the sporecaster block in AGENTS.md. spore.md, spore.yaml and progress.md were not touched.")
	}
	return nil
}

// writer writes files and reports each one.
type writer struct{ out io.Writer }

func (w writer) report(verb, path, note string) {
	if note != "" {
		note = " (" + note + ")"
	}
	fmt.Fprintf(w.out, "  %-7s %s%s\n", verb, path, note)
}

// write writes data to path, creating directories. An existing file is
// skipped unless overwrite is set.
func (w writer) write(path string, data []byte, overwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", path, err)
	}
	existed := fileExists(path)
	if existed && !overwrite {
		w.report("skip", path, "already exists")
		return nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	verb := "wrote"
	if existed {
		verb = "updated"
	}
	w.report(verb, path, "")
	return nil
}

// removeUnshipped deletes files under dir that keep does not ship, and
// directories left empty, so dir holds exactly the current set.
func (w writer) removeUnshipped(dir string, keep map[string][]byte) error {
	var stale, dirs []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if _, ok := keep[filepath.ToSlash(rel)]; !ok {
			stale = append(stale, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, p := range stale {
		if err := os.Remove(p); err != nil {
			return fmt.Errorf("removing %s: %w", p, err)
		}
		w.report("removed", p, "")
	}
	for i := len(dirs) - 1; i > 0; i-- { // deepest first; never dir itself
		if entries, err := os.ReadDir(dirs[i]); err == nil && len(entries) == 0 {
			os.Remove(dirs[i])
		}
	}
	return nil
}

// writeAgentsPointer makes AGENTS.md carry the current sporecaster block: it
// creates the file if missing, replaces the block between the markers if
// present, and otherwise appends the block. The rest of the file is the
// project's and is never changed.
func (w writer) writeAgentsPointer(path string) error {
	block := strings.TrimRight(string(assets.AgentsPointer), "\n")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return w.write(path, []byte(block+"\n"), false)
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	s := string(data)
	var updated, verb string
	if i := strings.Index(s, pointerStart); i >= 0 {
		j := strings.Index(s[i:], pointerEnd)
		if j < 0 {
			return fmt.Errorf("%s: %q has no closing %q", path, pointerStart, pointerEnd)
		}
		updated = s[:i] + block + s[i+j+len(pointerEnd):]
		verb = "updated"
	} else {
		sep := "\n"
		if !strings.HasSuffix(s, "\n") {
			sep = "\n\n"
		}
		updated = s + sep + block + "\n"
		verb = "added"
	}
	if updated == s {
		w.report("ok", path, "sporecaster block current")
		return nil
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	w.report(verb, path, "sporecaster block")
	return nil
}

func progressContent(mode Mode) string {
	if mode == New {
		return "# Progress\n\n## Status: Ready\n\n" +
			"Project initialized with sporecaster. spore.md states the intent, spore.yaml the shape.\n\n" +
			"Start building — run `sporecaster verify` at any time to check alignment.\n"
	}
	return "# Conversion Progress\n\n## Status: In Progress\n\n" +
		"Converting existing project to sporecaster management.\n\n" +
		"### Steps\n\n" +
		"- [ ] Map existing packages to `spore.yaml` — Zoom 1 passes\n" +
		"- [ ] Declare import relationships — Zoom 2 import checks pass\n" +
		"- [ ] Declare CLI commands in external_channels — Zoom 2 CLI checks pass\n" +
		"- [ ] Declare exports (functions, structs, interfaces) — Zoom 3 passes\n" +
		"- [ ] Write spore.md: intent, components, features; link commands, routes and flows to features — Zoom 0 passes\n" +
		"- [ ] `sporecaster verify` passes clean at all zoom levels\n" +
		"- [ ] Delete `.sporecaster/agents/convert.md` — conversion complete\n"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
