package scaffold

// feature: init-project — the acceptance criteria in spore.md.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const block = "<!-- sporecaster -->"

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
		"spore.md", "spore.yaml", "progress.md", "AGENTS.md",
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
	if !strings.Contains(read(t, root, "AGENTS.md"), block) {
		t.Error("AGENTS.md lacks the sporecaster block")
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

func TestAgentsMdKeepsTheProjectsText(t *testing.T) {
	root := t.TempDir()
	write(t, root, "AGENTS.md", "# Our rules\n\nKeep this.")
	run(t, root, New)
	got := read(t, root, "AGENTS.md")
	if !strings.HasPrefix(got, "# Our rules\n\nKeep this.\n\n"+block) {
		t.Errorf("project text not kept before the block:\n%s", got)
	}

	// The block, and only the block, is replaced when it is out of date.
	stale := strings.Replace(got, "Before any change", "Old wording", 1)
	write(t, root, "AGENTS.md", stale+"\nAfter the block.\n")
	run(t, root, Update)
	refreshed := read(t, root, "AGENTS.md")
	if strings.Contains(refreshed, "Old wording") {
		t.Errorf("block not refreshed:\n%s", refreshed)
	}
	if !strings.HasPrefix(refreshed, "# Our rules\n\nKeep this.\n\n"+block) || !strings.HasSuffix(refreshed, "\nAfter the block.\n") {
		t.Errorf("text around the block changed:\n%s", refreshed)
	}
}

func TestRunningTwiceChangesNothing(t *testing.T) {
	root := t.TempDir()
	write(t, root, "AGENTS.md", "# Our rules\n")
	run(t, root, New)
	before := read(t, root, "AGENTS.md")
	out := run(t, root, New)
	if after := read(t, root, "AGENTS.md"); after != before {
		t.Errorf("AGENTS.md changed on a second run:\n%s", after)
	}
	if strings.Contains(out, "wrote") || strings.Contains(out, "updated") {
		t.Errorf("second run wrote files:\n%s", out)
	}
}

func TestUnclosedBlockIsAnError(t *testing.T) {
	root := t.TempDir()
	write(t, root, "AGENTS.md", block+"\nno end marker\n")
	if err := Run(root, New, "golang", &bytes.Buffer{}); err == nil {
		t.Fatal("want an error for an unclosed sporecaster block")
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
