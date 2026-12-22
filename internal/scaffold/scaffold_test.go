package scaffold

// feature: init-project — the acceptance criteria in spore.md.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pointer is the sentence init asks the project to add to its agent file.
const pointer = "Before any change, read `.sporecaster/README.md` and follow it."

func run(t *testing.T, root string, mode Mode) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(root, mode, "golang", &out); err != nil {
		t.Fatalf("Run(%s): %v", mode, err)
	}
	return out.String()
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(root, name string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(name)))
	return err == nil
}

func TestNewWritesTheProjectAndTheToolFiles(t *testing.T) {
	root := t.TempDir()
	run(t, root, New)
	for _, name := range []string{
		"spore.md", "spore.yaml", "progress.md",
		".sporecaster/README.md", ".sporecaster/method.md", ".sporecaster/reference.md",
		".sporecaster/agents/architect.md", ".sporecaster/agents/builder.md",
		".sporecaster/agents/debugger.md", ".sporecaster/agents/reviewer.md",
	} {
		if !exists(root, name) {
			t.Errorf("%s not written", name)
		}
	}
	if exists(root, ".sporecaster/agents/convert.md") {
		t.Error("convert agent written for a new project")
	}
	if exists(root, "AGENTS.md") {
		t.Error("init wrote AGENTS.md; an agent file is the project's to write")
	}
}

func TestExistingAddsTheConvertAgent(t *testing.T) {
	root := t.TempDir()
	run(t, root, Existing)
	if !exists(root, ".sporecaster/agents/convert.md") {
		t.Error("convert agent not written")
	}
}

// A conversion writes spore.md first, so --existing writes the same
// project files as --new: the spore.md template included.
func TestExistingWritesTheSameProjectFilesAsNew(t *testing.T) {
	newRoot, existingRoot := t.TempDir(), t.TempDir()
	run(t, newRoot, New)
	run(t, existingRoot, Existing)
	for _, name := range []string{"spore.md", "spore.yaml", "progress.md"} {
		if read(t, newRoot, name) != read(t, existingRoot, name) {
			t.Errorf("%s differs between --new and --existing", name)
		}
	}
}

func TestProjectFilesAreWrittenOnlyWhenMissing(t *testing.T) {
	for _, mode := range []Mode{New, Existing} {
		root := t.TempDir()
		for _, name := range []string{"spore.md", "spore.yaml", "progress.md"} {
			write(t, root, name, "mine\n")
		}
		run(t, root, mode)
		for _, name := range []string{"spore.md", "spore.yaml", "progress.md"} {
			if got := read(t, root, name); got != "mine\n" {
				t.Errorf("%s: %s overwritten", mode, name)
			}
		}
	}
}

func TestUpdateNeverWritesProjectFiles(t *testing.T) {
	root := t.TempDir()
	run(t, root, Update)
	for _, name := range []string{"spore.md", "spore.yaml", "progress.md"} {
		if exists(root, name) {
			t.Errorf("update wrote %s", name)
		}
	}
}

// Init never writes an agent file, whatever it holds: which file the agents
// read, and what else it says, are the project's. It prints the sentence to
// add instead.
func TestAgentFilesAreNeverWritten(t *testing.T) {
	for _, mode := range []Mode{New, Existing, Update} {
		root := t.TempDir()
		write(t, root, "AGENTS.md", "# Our rules\n")
		write(t, root, "CLAUDE.md", "@AGENTS.md\n")
		out := run(t, root, mode)
		if read(t, root, "AGENTS.md") != "# Our rules\n" || read(t, root, "CLAUDE.md") != "@AGENTS.md\n" {
			t.Errorf("%s changed an agent file", mode)
		}
		if !strings.Contains(out, "Add this to the file your agents read") || !strings.Contains(out, pointer) {
			t.Errorf("%s did not print the sentence to add:\n%s", mode, out)
		}
	}
}

// Once an agent file points to the guidance, init says so instead.
func TestAnExistingPointerIsReported(t *testing.T) {
	root := t.TempDir()
	write(t, root, "CLAUDE.md", "# Rules\n\nRead .sporecaster/README.md before any change.\n")
	out := run(t, root, New)
	if !strings.Contains(out, "CLAUDE.md (points agents to .sporecaster/README.md)") || strings.Contains(out, "Add this") {
		t.Errorf("want the existing pointer reported, not a request to add one:\n%s", out)
	}
}

func TestRunningTwiceWritesNothing(t *testing.T) {
	root := t.TempDir()
	run(t, root, New)
	out := run(t, root, New)
	if strings.Contains(out, "wrote") || strings.Contains(out, "updated") {
		t.Errorf("second run wrote files:\n%s", out)
	}
}

func TestUpdateRefreshesAndPrunesTheToolDirectory(t *testing.T) {
	root := t.TempDir()
	run(t, root, New)
	shipped := read(t, root, ".sporecaster/README.md")
	write(t, root, ".sporecaster/README.md", "edited by hand\n")
	write(t, root, ".sporecaster/agents/old.md", "no longer shipped\n")
	write(t, root, ".sporecaster/gone/deep.md", "no longer shipped\n")

	run(t, root, Update)
	if got := read(t, root, ".sporecaster/README.md"); got != shipped {
		t.Error("update did not restore the shipped README.md")
	}
	for _, name := range []string{".sporecaster/agents/old.md", ".sporecaster/gone"} {
		if exists(root, name) {
			t.Errorf("update left %s", name)
		}
	}
}

func TestNewDoesNotOverwriteToolFiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".sporecaster/README.md", "edited by hand\n")
	run(t, root, New)
	if got := read(t, root, ".sporecaster/README.md"); got != "edited by hand\n" {
		t.Error("new overwrote an existing .sporecaster file; only update may")
	}
}

func TestUpdateKeepsAFinishedConversionFinished(t *testing.T) {
	root := t.TempDir()
	run(t, root, Existing)

	run(t, root, Update)
	if !exists(root, ".sporecaster/agents/convert.md") {
		t.Error("update removed convert.md during a conversion")
	}

	if err := os.Remove(filepath.Join(root, ".sporecaster", "agents", "convert.md")); err != nil {
		t.Fatal(err)
	}
	run(t, root, Update)
	if exists(root, ".sporecaster/agents/convert.md") {
		t.Error("update brought convert.md back after the conversion finished")
	}
}

func TestUnknownLanguage(t *testing.T) {
	if err := Run(t.TempDir(), New, "cobol", &bytes.Buffer{}); err == nil {
		t.Error("want an error for a language sporecaster does not ship")
	}
}
