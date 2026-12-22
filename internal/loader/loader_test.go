package loader

// feature: verify-project — a spore.yaml that is not a well-formed spore is
// rejected, with every problem reported, before any check runs.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

const valid = `app: calc
language: golang
packages:
  - name: calc
    kind: entry
    imports: [parse]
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
		`packages[calc].imports: no package "parser"`,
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

// Each language's checker checks some sections; a section it does not check
// is rejected, with directions, so verify never passes over a declared fact.
func TestGoHasNoRailsSections(t *testing.T) {
	spore := strings.Replace(valid, "language: golang\n", "language: golang\nmodels: [{name: Book}]\n", 1) + `external_channels:
  - name: api
    type: http
    routes:
      - { method: GET, path: /eval, handler: web }
`
	wantError(t, load(t, spore), "line 3: field models not found", "field routes not found")
}

// A Rails app records its models, routes and gems itself, so the sections
// an earlier format copied them into are removed, with directions.
func TestRailsSectionsMovedOut(t *testing.T) {
	err := load(t, `app: library
language: rails
dependencies: [rails, pagy]
models:
  - name: Book
    fields:
      - { name: title, type: string }
external_channels:
  - name: web
    type: http
    routes:
      - { method: GET, path: /books, handler: books#index }
`)
	wantError(t, err,
		"line 3: dependencies: moved — list each gem under ## Dependencies in spore.md",
		"line 4: models: removed — the model classes and db/schema.rb are the record: name each model under Components",
		"line 11: routes: removed — config/routes.rb is the record: list the actions each feature serves on its **Serves.** line",
		"init --update",
	)
}

func TestRailsDialect(t *testing.T) {
	rails := `app: library
language: rails
go_layout: internal
packages:
  - name: billing
external_channels:
  - name: tasks
    type: cli
    commands:
      - name: import
flows:
  - name: lend
    trigger: x
`
	err := load(t, rails)
	wantError(t, err,
		"line 3: go_layout: a Go field",
		"line 4: packages: not a Rails section",
		"line 6: external_channels: not a Rails section",
		"line 11: flows: not a Rails section",
	)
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

// A spore written for an earlier format fails with directions to the new
// one. The decoder's message is matched as text, so these also pin it.
func TestCoreSaysWhereItWent(t *testing.T) {
	old := strings.Replace(valid, "packages:\n  - name: calc\n    kind: entry\n    imports: [parse]\n",
		"core:\n  name: calc\n  go_package: main\n  imports: [parse]\npackages:\n", 1)
	// With a cli channel too: moving the core must stay the one problem,
	// not also leave the channel without a package to check it in.
	err := load(t, old+cliChannel)
	wantError(t, err, "line 3: core: moved", "kind: entry", "drop go_package", "sporecaster init --update")
	for _, cascade := range []string{`no package "calc"`, "problems:", "handled_by"} {
		if strings.Contains(err.Error(), cascade) {
			t.Errorf("moving the core must be the one problem; found %q in:\n%v", cascade, err)
		}
	}
}

// A core that was not a main package becomes an ordinary package.
func TestCoreThatWasNotMain(t *testing.T) {
	err := load(t, "app: lib\nlanguage: golang\ncore:\n  name: lib\n  go_path: .\n  go_package: lib\n")
	wantError(t, err, "line 3: core: moved", "without kind: entry", "it is package lib")
}

// A spore half way through the move: the core is already a package, but the
// old section is still there. The direction is the one problem.
func TestHalfMovedCore(t *testing.T) {
	err := load(t, strings.Replace(valid, "packages:\n", "core:\n  name: calc\npackages:\n", 1))
	wantError(t, err, "core: moved")
	if strings.Contains(err.Error(), "declared more than once") {
		t.Errorf("calc is declared once under packages:\n%v", err)
	}
}

func TestIntentNamingAnotherFile(t *testing.T) {
	err := load(t, strings.Replace(valid, "language: golang\n", "language: golang\nintent: docs/intent.md\n", 1))
	wantError(t, err, "line 3: intent: removed", "move docs/intent.md there")
}

func TestArchitectureSaysWhereItWent(t *testing.T) {
	err := load(t, strings.Replace(valid, "language: golang\n", "language: golang\narchitecture: architecture.md\n", 1))
	wantError(t, err, "line 3: architecture: removed", "rename architecture.md to spore.md")
}

func TestNamelessPackageIsLabelledByPosition(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - kind: lib\n", 1))
	wantError(t, err, "packages[4]: name is required", `packages[4].kind: "lib" is not entry`)
}

func TestCLIChannelTypeIsNotCaseSensitive(t *testing.T) {
	none := strings.Replace(valid, "    kind: entry\n", "", 1)
	wantError(t, load(t, none+strings.Replace(cliChannel, "type: cli", "type: CLI", 1)), "handled_by: required")
}

func TestRetiredIntentFieldIsRejected(t *testing.T) {
	err := load(t, strings.Replace(valid, "language: golang\n", "language: golang\nintent: spore.md\n", 1))
	wantError(t, err, "line 3: intent: removed", "always checks spore.md")
}

func TestGoPackageSaysWhy(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: expr\n", "  - name: expr\n    go_package: expressions\n", 1))
	wantError(t, err, "line 8: go_package: removed", "is package main")
}

func TestUnknownKind(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: expr\n", "  - name: expr\n    kind: library\n", 1))
	wantError(t, err, `packages[expr].kind: "library" is not entry, internal or shared`)
}

const cliChannel = `external_channels:
  - name: cli
    type: cli
    commands:
      - name: eval
`

func TestCLIChannelNeedsAHandler(t *testing.T) {
	// One entry package: it handles the commands, no handled_by needed.
	if err := load(t, valid+cliChannel); err != nil {
		t.Errorf("one entry: %v", err)
	}
	// None: nothing says where the commands are handled.
	none := strings.Replace(valid, "    kind: entry\n", "", 1)
	wantError(t, load(t, none+cliChannel), "external_channels[cli].handled_by: required — no package has kind: entry")
	// Two: which one is ambiguous.
	two := strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - name: calctool\n    kind: entry\n", 1)
	wantError(t, load(t, two+cliChannel), "external_channels[cli].handled_by: required — 2 packages have kind: entry (calc, calctool)")
	if err := load(t, two+cliChannel+"    handled_by: calctool\n"); err != nil {
		t.Errorf("two entries, handled_by named: %v", err)
	}
}

func TestHandledByMustResolve(t *testing.T) {
	wantError(t, load(t, valid+cliChannel+"    handled_by: cmd\n"), `external_channels[cli].handled_by: no package "cmd"`)
}

func TestHandledByOnlyOnCLI(t *testing.T) {
	http := "external_channels:\n  - name: api\n    type: http\n    handled_by: parse\n"
	wantError(t, load(t, valid+http), "external_channels[api].handled_by: only a cli channel")
}

func TestPackageDeclaredTwice(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - name: expr\n", 1))
	wantError(t, err, "packages[expr]: declared more than once")
}

func TestPackageWithoutName(t *testing.T) {
	err := load(t, strings.Replace(valid, "  - name: ops\n", "  - name: ops\n  - kind: internal\n", 1))
	wantError(t, err, "packages[4]: name is required")
}

// The directions for an old core fit the spore's language.
func TestRetiredCoreInARailsSpore(t *testing.T) {
	err := load(t, `app: library
language: rails
core: { name: library, go_package: main }
`)
	wantError(t, err, "core: removed — a Rails spore has no packages")
	if strings.Contains(err.Error(), "kind: entry") {
		t.Errorf("a Rails spore is told to add a package:\n%v", err)
	}
}

// loadSplit writes a root spore.yaml and spore/<area>.yaml files, and loads
// them.
func loadSplit(t *testing.T, root string, areas map[string]string) (*spore.Spore, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "spore.yaml"), []byte(root), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "spore"), 0o755); err != nil {
		t.Fatal(err)
	}
	for area, content := range areas {
		if err := os.WriteFile(filepath.Join(dir, "spore", area+".yaml"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Load(filepath.Join(dir, "spore.yaml"))
}

// feature: verify-project — a split spore loads as one: each area's
// packages, flows and commands are marked with their area, and an area adds
// commands to a channel another file declares.
func TestAreasMerge(t *testing.T) {
	s, err := loadSplit(t, `app: calc
language: golang
packages:
  - name: calc
    kind: entry
    imports: [parse]
external_channels:
  - name: cli
    type: cli
    commands:
      - { name: version, feature: version }
`, map[string]string{
		"parsing": `packages:
  - name: parse
external_channels:
  - name: cli
    commands:
      - { name: eval, feature: evaluate }
flows:
  - { name: evaluate, feature: evaluate, steps: [{package: parse}] }
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Packages) != 2 || s.Packages[0].Area != "" || s.Packages[1].Area != "parsing" {
		t.Errorf("packages %+v", s.Packages)
	}
	if len(s.ExternalChannels) != 1 || len(s.ExternalChannels[0].Commands) != 2 || s.ExternalChannels[0].Commands[1].Area != "parsing" {
		t.Errorf("channels %+v", s.ExternalChannels)
	}
	if len(s.Flows) != 1 || s.Flows[0].Area != "parsing" {
		t.Errorf("flows %+v", s.Flows)
	}
}

func TestAreaProblems(t *testing.T) {
	_, err := loadSplit(t, `app: calc
language: golang
packages:
  - name: calc
    kind: entry
`, map[string]string{
		"a": `app: other
packages:
  - name: calc
  - name: helper
    imports: [nowhere]
external_channels:
  - name: web
    commands: [{name: x}]
  - name: cli
    type: cli
  - name: cli
    type: cli
retired: true
`,
	})
	wantError(t, err,
		"spore/a.yaml: app: only the root spore.yaml sets it",
		"spore/a.yaml: packages[calc]: declared more than once",
		`spore/a.yaml: packages[helper].imports: no package "nowhere"`,
		"spore/a.yaml: external_channels[web]: no spore file declares this channel",
		"external_channels[cli]: declared more than once",
		"spore/a.yaml: line 13: field retired not found",
	)
}

func TestRailsAreasHaveNoYAML(t *testing.T) {
	_, err := loadSplit(t, "app: library\nlanguage: rails\n", map[string]string{"lending": "{}\n"})
	wantError(t, err, "spore/lending.yaml: a Rails area has no spore.yaml")
}
