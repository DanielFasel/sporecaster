package rails

// feature: verify-project — the Rails checker against its fixture, a small
// library app whose code matches its spore.yaml.

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/loader"
	"github.com/DanielFasel/sporecaster/internal/spore"
)

// fixture copies testdata/library into a temporary directory, keeping the
// executable bits bin/rails needs, and loads its spore. A Rails app writes
// logs and temporary files when it boots; the copy keeps them out of the
// repository.
func fixture(t *testing.T) (string, *spore.Spore) {
	t.Helper()
	src := filepath.Join("testdata", "library")
	root := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(root, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := loader.Load(filepath.Join(root, "spore.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return root, s
}

func issues(r spore.Result) string { return strings.Join(r.Issues, "\n") }

func TestDependenciesMatch(t *testing.T) {
	root, s := fixture(t)
	if r := checkDependencies(s, root); !r.OK {
		t.Errorf("fixture: %s", issues(r))
	}
}

func TestDependencyDrift(t *testing.T) {
	root, s := fixture(t)
	s.Dependencies = slices.DeleteFunc(s.Dependencies, func(d string) bool { return d == "pagy" })
	s.Dependencies = append(s.Dependencies, "kaminari")
	r := checkDependencies(s, root)
	for _, want := range []string{
		"pagy: in the Gemfile, but not declared under dependencies",
		"kaminari: declared, but the Gemfile does not name it",
	} {
		if !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
}

func TestDependenciesWithoutALockfile(t *testing.T) {
	root, s := fixture(t)
	if err := os.Remove(filepath.Join(root, "Gemfile.lock")); err != nil {
		t.Fatal(err)
	}
	if r := checkDependencies(s, root); r.OK || !strings.Contains(issues(r), "reading Gemfile.lock") {
		t.Errorf("want a failure reading Gemfile.lock, got %v", r)
	}
}

// Until routes and models are checked, a Rails spore must not pass.
func TestWhatIsNotCheckedYetFails(t *testing.T) {
	root, s := fixture(t)
	for _, r := range (Checker{}).Run(s, root) {
		if r.Zoom == 1 && !r.OK && strings.Contains(r.Label, "not checked yet") {
			return
		}
	}
	t.Error("no failing result for what the Rails checker does not check yet")
}

// Describe heads each level in the report, so it must describe exactly the
// levels Run reports at.
func TestDescribesTheLevelsItReports(t *testing.T) {
	root, s := fixture(t)
	reported := map[int]bool{}
	for _, r := range (Checker{}).Run(s, root) {
		reported[r.Zoom] = true
	}
	for zoom := 0; zoom <= 4; zoom++ {
		if described := (Checker{}).Describe(zoom) != ""; described != reported[zoom] {
			t.Errorf("zoom %d: described %v, reported %v", zoom, described, reported[zoom])
		}
	}
}
