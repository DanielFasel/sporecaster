// Package scaffold writes what `sporecaster init` puts into a project.
//
// A project owns spore.md, spore.yaml and progress.md, written only when
// missing, and its agent files, which init never writes: it prints the
// sentence that points agents to the guidance. Sporecaster owns
// .sporecaster/: New and Existing write its files when missing, Update
// rewrites them and removes files no longer shipped.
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
			{"progress.md", assets.TemplateProgress},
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
	fmt.Fprintln(out)
	switch mode {
	case New:
		fmt.Fprintln(out, "project initialized.")
		fmt.Fprintln(out, "fill in spore.md and spore.yaml — `sporecaster verify` lists what is left — or have an agent do it, starting from "+toolDir+"/README.md.")
	case Existing:
		fmt.Fprintln(out, "sporecaster added to existing project.")
		fmt.Fprintln(out, "open "+toolDir+"/agents/convert.md for next steps, then run `sporecaster verify`.")
	case Update:
		fmt.Fprintln(out, "refreshed "+toolDir+"/. spore.md, spore.yaml, progress.md and your agent files were not touched.")
	}
	w.reportAgentsPointer(root)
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

// agentFiles are the files agent tools read their instructions from, in the
// order init looks for a pointer to the guidance.
var agentFiles = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md"}

// reportAgentsPointer tells the user how agents find the guidance. Init never
// writes an agent file: which one the project's agents read, and what else it
// says, are the project's own. If one already points to .sporecaster/README.md,
// init says which; otherwise it prints the sentence to add.
func (w writer) reportAgentsPointer(root string) {
	for _, name := range agentFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err == nil && strings.Contains(string(data), toolDir+"/README.md") {
			w.report("ok", filepath.Join(root, filepath.FromSlash(name)), "points agents to "+toolDir+"/README.md")
			return
		}
	}
	fmt.Fprintln(w.out)
	fmt.Fprintln(w.out, "Add this to the file your agents read their instructions from — AGENTS.md, CLAUDE.md or another:")
	fmt.Fprintln(w.out)
	fmt.Fprintln(w.out, "  "+strings.TrimSpace(string(assets.AgentsPointer)))
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
