// Package assets embeds everything `sporecaster init` writes into a project.
//
// The sporecaster/ directory mirrors a project's .sporecaster/ exactly, apart
// from reference.md, which is reference/common.md followed by the part for
// the project's language. The templates seed the files the project owns:
// spore.md, spore.yaml and progress.md; agents-pointer.md is the sentence
// init prints for the project's agent file.
package assets

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
)

//go:embed sporecaster
var tool embed.FS

//go:embed reference/common.md
var referenceCommon []byte

//go:embed reference/golang.md
var referenceGolang []byte

//go:embed reference/rails.md
var referenceRails []byte

//go:embed templates/golang/spore.yaml
var templateGolang []byte

//go:embed templates/rails/spore.yaml
var templateRails []byte

//go:embed templates/spore.md
var TemplateIntent []byte

//go:embed templates/progress.md
var TemplateProgress []byte

//go:embed templates/agents-pointer.md
var AgentsPointer []byte

const convertAgent = "agents/convert.md"

// ToolFiles returns the contents of a project's .sporecaster/ directory for
// language, keyed by slash-separated path relative to that directory. The
// convert agent is included only when withConvert is set.
func ToolFiles(language string, withConvert bool) (map[string][]byte, error) {
	ref, err := reference(language)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"reference.md": ref}
	err = fs.WalkDir(tool, "sporecaster", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := p[len("sporecaster/"):]
		if rel == convertAgent && !withConvert {
			return nil
		}
		data, err := tool.ReadFile(p)
		files[path.Clean(rel)] = data
		return err
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// SporeTemplate returns the starter spore.yaml for language.
func SporeTemplate(language string) ([]byte, error) {
	switch language {
	case "golang":
		return templateGolang, nil
	case "rails":
		return templateRails, nil
	default:
		return nil, fmt.Errorf("no spore.yaml template for language %q", language)
	}
}

// reference returns the reference for language: the part every language
// shares, then the language's own.
func reference(language string) ([]byte, error) {
	var part []byte
	switch language {
	case "golang":
		part = referenceGolang
	case "rails":
		part = referenceRails
	default:
		return nil, fmt.Errorf("no reference for language %q", language)
	}
	return append(append([]byte{}, referenceCommon...), part...), nil
}
