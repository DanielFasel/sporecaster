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

func TestReferenceExamplesAreValidSpore(t *testing.T) {
	ref, err := reference("golang")
	if err != nil {
		t.Fatal(err)
	}
	blocks := yamlBlock.FindAllSubmatch(ref, -1)
	if len(blocks) == 0 {
		t.Fatal("no yaml examples found in the reference")
	}
	for _, b := range blocks {
		dec := yaml.NewDecoder(bytes.NewReader(b[1]))
		dec.KnownFields(true)
		var s spore.Spore
		if err := dec.Decode(&s); err != nil {
			t.Errorf("example does not decode as spore.yaml: %v\n%s", err, b[1])
		}
	}
}

func TestReferenceDescribesEveryField(t *testing.T) {
	ref, err := reference("golang")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range yamlFields(reflect.TypeOf(spore.Spore{}), map[reflect.Type]bool{}) {
		if !bytes.Contains(ref, []byte(field+":")) {
			t.Errorf("the reference never shows the field %q", field)
		}
	}
}

// yamlFields lists every yaml key of t and of the structs it contains.
func yamlFields(t reflect.Type, seen map[reflect.Type]bool) []string {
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
		if tag, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); tag != "" && tag != "-" {
			fields = append(fields, tag)
		}
		fields = append(fields, yamlFields(f.Type, seen)...)
	}
	return fields
}

// feature: init-project — a spore straight from init fails zoom 0 for its
// placeholders and for nothing else, so verify's first report is the list of
// what to fill in.
func TestTemplatesFailOnlyForPlaceholders(t *testing.T) {
	root := t.TempDir()
	tmpl, err := SporeTemplate("golang")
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
			t.Errorf("template fails %q: %v", r.Label, r.Issues)
		}
	}
	if !placeholders {
		t.Error("the templates pass zoom 0 untouched; their placeholders must fail it")
	}
}
