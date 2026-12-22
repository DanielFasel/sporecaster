package assets

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
	"gopkg.in/yaml.v3"
)

// feature: agent-guidance — the reference is where every spore.yaml field is
// described, so it must describe every field the loader accepts, and every
// example in it must be one the loader would accept.

var yamlBlock = regexp.MustCompile("(?s)```yaml\n(.*?)```")

// languages are those with a reference part, and the model's fields each
// one rejects (the loader's dialect), keyed Type.Field: those its reference
// need not show.
var languages = map[string]map[string]bool{
	"golang": {"ExternalChannel.Routes": true, "Spore.Dependencies": true, "Spore.Models": true},
	"rails": {
		"Spore.GoLayout": true, "Spore.ErrorHandling": true, "Spore.Packages": true,
		"Spore.Goroutines": true, "Spore.InternalChannels": true,
		"ExternalChannel.HandledBy": true, "ExternalChannel.Commands": true, "Spore.Flows": true,
	},
}

func TestReferenceExamplesAreValidSpore(t *testing.T) {
	for language := range languages {
		ref, err := reference(language)
		if err != nil {
			t.Fatal(err)
		}
		blocks := yamlBlock.FindAllSubmatch(ref, -1)
		if len(blocks) == 0 {
			t.Fatalf("%s: no yaml examples found in the reference", language)
		}
		for _, b := range blocks {
			dec := yaml.NewDecoder(bytes.NewReader(b[1]))
			dec.KnownFields(true)
			var s spore.Spore
			if err := dec.Decode(&s); err != nil {
				t.Errorf("%s: example does not decode as spore.yaml: %v\n%s", language, err, b[1])
			}
		}
	}
}

func TestReferenceDescribesEveryField(t *testing.T) {
	for language, rejected := range languages {
		ref, err := reference(language)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range yamlFields(reflect.TypeOf(spore.Spore{}), map[reflect.Type]bool{}, rejected) {
			if !bytes.Contains(ref, []byte(field+":")) {
				t.Errorf("%s: the reference never shows the field %q", language, field)
			}
		}
	}
}

// yamlFields lists every yaml key of t and of the structs it contains,
// leaving out the fields rejected names and what is only under them.
func yamlFields(t reflect.Type, seen map[reflect.Type]bool, rejected map[string]bool) []string {
	for t.Kind() == reflect.Slice || t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return nil
	}
	seen[t] = true
	var fields []string
	for i := range t.NumField() {
		f := t.Field(i)
		if rejected[t.Name()+"."+f.Name] {
			continue
		}
		if tag, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); tag != "" && tag != "-" {
			fields = append(fields, tag)
		}
		fields = append(fields, yamlFields(f.Type, seen, rejected)...)
	}
	return fields
}

// feature: init-project — a spore straight from init fails zoom 0 for its
// placeholders and for nothing else, so verify's first report is the list of
// what to fill in.
func TestTemplatesFailOnlyForPlaceholders(t *testing.T) {
	for language := range languages {
		root := t.TempDir()
		tmpl, err := SporeTemplate(language)
		if err != nil {
			t.Fatal(err)
		}
		var s spore.Spore
		if err := yaml.Unmarshal(tmpl, &s); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "spore.md"), TemplateIntent, 0o644); err != nil {
			t.Fatal(err)
		}
		placeholders := false
		for _, r := range (intent.Checker{}).Run(&s, root) {
			switch {
			case strings.Contains(r.Label, "placeholders"):
				placeholders = !r.OK
			case !r.OK:
				t.Errorf("%s template fails %q: %v", language, r.Label, r.Issues)
			}
		}
		if !placeholders {
			t.Errorf("the %s templates pass zoom 0 untouched; their placeholders must fail it", language)
		}
	}
}
