package loader

// feature: verify-project — a spore.yaml that is not a well-formed spore is
// rejected, with every problem reported, before any check runs.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `app: calc
language: golang
core:
  name: calc
  imports: [parse]
packages:
  - name: expr
  - name: parse
    imports: [expr]
  - name: ops
  - name: ops/add
    parent: ops
goroutines:
  - name: writeLoop
    started_by: parse
    stopped_by: calc
internal_channels:
  - name: entries
    owned_by: parse
    senders: [calc]
    receivers: [parse]
    closed_by: calc
flows:
  - name: evaluate
    steps:
      - package: calc
      - package: parse
`

func load(t *testing.T, yaml string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "spore.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	return err
}

func wantError(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want an error mentioning %q, got none", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error does not mention %q:\n%v", w, err)
		}
	}
}

func TestLoadsAValidSpore(t *testing.T) {
	if err := load(t, valid); err != nil {
		t.Fatal(err)
	}
}

func TestLoadsThisRepositorysSpore(t *testing.T) {
	if _, err := Load(filepath.Join("..", "..", "spore.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "spore.yaml"))
	wantError(t, err, "reading")
}

func TestInvalidYAML(t *testing.T) {
	wantError(t, load(t, "app: [calc\n"), "parsing")
}

func TestEmptyFileLacksRequiredFields(t *testing.T) {
	wantError(t, load(t, ""), "app is required", "language is required")
}

func TestUnknownFieldIsRejected(t *testing.T) {
	err := load(t, strings.Replace(valid, "stopped_by: calc", "stoped_by: calc", 1))
	wantError(t, err, "field stoped_by not found")
}

func TestEveryUnresolvedNameIsReported(t *testing.T) {
	broken := strings.NewReplacer(
		"imports: [parse]", "imports: [parser]",
		"parent: ops", "parent: operations",
		"started_by: parse", "started_by: pars",
		"senders: [calc]", "senders: [calculator]",
		"      - package: parse", "      - package: eval",
	).Replace(valid)
	wantError(t, load(t, broken),
		"has 5 problems",
		`core.imports: no package "parser"`,
		`packages[ops/add].parent: no package "operations"`,
		`goroutines[writeLoop].started_by: no package "pars"`,
		`internal_channels[entries].senders: no package "calculator"`,
		`flows[evaluate].steps[1].package: no package "eval"`,
	)
}

func TestUnknownFieldsAndUnresolvedNamesTogether(t *testing.T) {
	broken := strings.NewReplacer("stopped_by: calc", "stoped_by: calc", "started_by: parse", "started_by: pars").Replace(valid)
	wantError(t, load(t, broken), "has 2 problems", "field stoped_by not found", `no package "pars"`)
}

func TestRouteHandlerMustResolve(t *testing.T) {
	spore := valid + `external_channels:
  - name: api
    type: http
    routes:
      - { method: GET, path: /eval, handler: web }
`
	wantError(t, load(t, spore), `external_channels[api].routes[GET /eval].handler: no package "web"`)
}

// feature: init-project — init --update reads only the language, so it works
// on a spore the loader rejects.
func TestLanguageReadsASporeTheLoaderRejects(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spore.yaml")
	if err := os.WriteFile(path, []byte("language: golang\nretired_field: true\npackages: [{name: a, imports: [nowhere]}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("the loader accepted a spore it must reject")
	}
	if lang, err := Language(path); err != nil || lang != "golang" {
		t.Errorf("Language = %q, %v; want golang", lang, err)
	}
	if err := os.WriteFile(path, []byte("app: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Language(path); err == nil || !strings.Contains(err.Error(), "language is required") {
		t.Errorf("want 'language is required', got %v", err)
	}
}

func TestPackageDeclaredTwice(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - name: expr\n", 1))
	wantError(t, err, "packages[expr]: declared more than once")
}

func TestPackageWithoutName(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - kind: internal\n", 1))
	wantError(t, err, "packages[3]: name is required")
}
