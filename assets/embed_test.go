package assets

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/loader"
)

// feature: init-project — this repo is set up by `sporecaster init` like any
// other project, so its .sporecaster/ must be exactly what --update writes.
// When this fails after editing assets/, run:
//
//	go run ./cmd/sporecaster init --update
func TestRepoSporecasterDirIsCurrent(t *testing.T) {
	want, err := ToolFiles("golang", false) // this repo's spore.yaml language
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", ".sporecaster")
	got := map[string][]byte{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		got[filepath.ToSlash(rel)] = data
		return err
	})
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}

	var problems []string
	for p, data := range want {
		switch g, ok := got[p]; {
		case !ok:
			problems = append(problems, "missing: "+p)
		case !bytes.Equal(g, data):
			problems = append(problems, "out of date: "+p)
		}
	}
	for p := range got {
		if _, ok := want[p]; !ok {
			problems = append(problems, "not shipped by init: "+p)
		}
	}
	sort.Strings(problems)
	for _, p := range problems {
		t.Error(p)
	}
	if len(problems) > 0 {
		t.Log("run: go run ./cmd/sporecaster init --update")
	}
}

func TestToolFilesConvertOnlyWhenAsked(t *testing.T) {
	without, err := ToolFiles("golang", false)
	if err != nil {
		t.Fatal(err)
	}
	with, err := ToolFiles("golang", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := without[convertAgent]; ok {
		t.Error("convert agent included without withConvert")
	}
	if _, ok := with[convertAgent]; !ok {
		t.Error("convert agent missing with withConvert")
	}
	for _, p := range []string{"README.md", "method.md", "reference.md", "agents/architect.md"} {
		if _, ok := without[p]; !ok {
			t.Errorf("missing %s", p)
		}
	}
}

func TestToolFilesUnknownLanguage(t *testing.T) {
	if _, err := ToolFiles("cobol", false); err == nil {
		t.Error("want an error for a language without a reference")
	}
}

// feature: init-project — the spore.yaml init writes must load, so a fresh
// project starts from a spore verify accepts.
func TestSporeTemplatesLoad(t *testing.T) {
	for _, language := range []string{"golang", "rails"} {
		tmpl, err := SporeTemplate(language)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "spore.yaml")
		if err := os.WriteFile(path, tmpl, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loader.Load(path); err != nil {
			t.Errorf("%s template: %v", language, err)
		}
	}
}
