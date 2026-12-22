package rails

// feature: verify-project — the Rails checker against its fixture, a small
// library app whose code matches its spore.md.

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/loader"
	"github.com/DanielFasel/sporecaster/internal/spore"
	"github.com/DanielFasel/sporecaster/internal/verify/intent"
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

// requireRails skips a test that boots the fixture when Ruby or its bundle
// is not installed, or fails it when SPORECASTER_REQUIRE_RAILS is set, so a
// machine meant to test Rails support cannot skip it unseen.
func requireRails(t *testing.T, root string) {
	t.Helper()
	why := ""
	if _, err := exec.LookPath("bundle"); err != nil {
		why = "Ruby's bundle command is not installed"
	} else if out, err := exec.Command("bundle", "check", "--gemfile", filepath.Join(root, "Gemfile")).CombinedOutput(); err != nil {
		why = "the fixture's bundle is not installed: " + strings.TrimSpace(string(out))
	}
	if why == "" {
		return
	}
	if os.Getenv("SPORECASTER_REQUIRE_RAILS") != "" {
		t.Fatal(why)
	}
	t.Skip(why + " — the Rails checks are not tested here")
}

func TestBoots(t *testing.T) {
	root, _ := fixture(t)
	requireRails(t, root)
	a, err := boot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Routes) != 11 || len(a.Models) != 4 || !strings.HasPrefix(a.Rails, "8.") {
		t.Errorf("Rails %s, %d routes, %d models; want 8.x, 11 and 4", a.Rails, len(a.Routes), len(a.Models))
	}
	want := class{Name: "Loans::DueDate", Dir: "app/services", File: "app/services/loans/due_date.rb"}
	if !slices.Equal(a.Classes, []class{want}) {
		t.Errorf("classes %v; want only %v", a.Classes, want)
	}
}

func TestBootFailureIsShown(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	if err := os.WriteFile(filepath.Join(root, "config", "routes.rb"), []byte("Rails.application.routes.draw do\n  get \"broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, r := range (Checker{}).Run(s, root) {
		if r.Label == "Rails app — boots" {
			if r.OK || !strings.Contains(issues(r), "routes.rb") {
				t.Errorf("want the boot to fail, naming routes.rb; got %v", r)
			}
			return
		}
	}
	t.Error("no boot result")
}

func TestDependenciesMatch(t *testing.T) {
	root, _ := fixture(t)
	doc, err := intent.Read(root)
	if r := checkDependencies(doc, err, root); !r.OK {
		t.Errorf("fixture: %s", issues(r))
	}
}

func TestDependencyDrift(t *testing.T) {
	root, _ := fixture(t)
	edit(t, root, "spore.md", "- `pagy` — paginates the catalogue; lighter than kaminari.", "- `kaminari` — paginates the catalogue.")
	doc, err := intent.Read(root)
	r := checkDependencies(doc, err, root)
	want := "kaminari: listed under \"## Dependencies\" in spore.md, but the Gemfile does not name it\n" +
		"pagy: in the Gemfile, but not listed under \"## Dependencies\" in spore.md, with why it is there"
	if issues(r) != want {
		t.Errorf("got:\n%s\nwant:\n%s", issues(r), want)
	}
}

func TestDependenciesWithoutALockfile(t *testing.T) {
	root, _ := fixture(t)
	if err := os.Remove(filepath.Join(root, "Gemfile.lock")); err != nil {
		t.Fatal(err)
	}
	doc, err := intent.Read(root)
	if r := checkDependencies(doc, err, root); r.OK || !strings.Contains(issues(r), "reading Gemfile.lock") {
		t.Errorf("want a failure reading Gemfile.lock, got %v", r)
	}
}

// Describe heads each level in the report, so it must describe exactly the
// levels Run reports at.
func TestDescribesTheLevelsItReports(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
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

func TestReadsTheSchema(t *testing.T) {
	root, _ := fixture(t)
	sch, err := readSchema(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sch.order, []string{"authors", "books", "loans", "members"}) {
		t.Errorf("tables %v", sch.order)
	}
	if got := sch.tables["loans"]; len(got) != 6 || got[2] != "due_on" {
		t.Errorf("loans columns %v", got)
	}
}

func TestSchemaLineNotUnderstood(t *testing.T) {
	root, _ := fixture(t)
	path := filepath.Join(root, "db", "schema.rb")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(data), `  add_foreign_key "books", "authors"`, `  create_view "overdue", sql_definition: "SELECT 1"`, 1)
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readSchema(root); err == nil || !strings.Contains(err.Error(), "a line verify does not read: create_view") {
		t.Errorf("want the unread line named, got %v", err)
	}
}

func TestStructureSQLIsNotReadYet(t *testing.T) {
	root, _ := fixture(t)
	if err := os.Rename(filepath.Join(root, "db", "schema.rb"), filepath.Join(root, "db", "structure.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := readSchema(root); err == nil || !strings.Contains(err.Error(), "structure.sql is not read yet") {
		t.Errorf("got %v", err)
	}
}

func TestFixturePasses(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	for _, r := range (Checker{}).Run(s, root) {
		if !r.OK {
			t.Errorf("zoom %d %s: %s", r.Zoom, r.Label, issues(r))
		}
	}
}

// result runs the checker and returns the result whose label starts with
// prefix.
func result(t *testing.T, s *spore.Spore, root, prefix string) spore.Result {
	t.Helper()
	for _, r := range (Checker{}).Run(s, root) {
		if strings.HasPrefix(r.Label, prefix) {
			return r
		}
	}
	t.Fatalf("no result %q", prefix)
	return spore.Result{}
}

func TestModelNotNamed(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	write(t, root, "app/models/fine.rb", "class Fine < ApplicationRecord\nend\n")
	r := result(t, s, root, "models")
	if want := `Fine (app/models/fine.rb): not named under "## Components" in spore.md`; issues(r) != want {
		t.Errorf("want %q, got:\n%s", want, issues(r))
	}
}

// A class in app/services, or any directory under app/ that Rails does not
// make, is named under Components, or a namespace it is in is.
func TestClassNotNamed(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	write(t, root, "app/services/loans/renewal.rb", "module Loans\n  class Renewal\n  end\nend\n")
	write(t, root, "app/queries/overdue_loans.rb", "class OverdueLoans\nend\n")
	write(t, root, "app/queries/concerns/dated.rb", "module Dated\nend\n")
	r := result(t, s, root, "classes")
	if want := `OverdueLoans (app/queries/overdue_loans.rb): not named under "## Components" in spore.md, nor is a namespace it is in`; issues(r) != want {
		t.Errorf("want only %q, got:\n%s", want, issues(r))
	}
	if !strings.Contains(r.Label, "(app/queries, app/services)") {
		t.Errorf("label %q does not say where it looked", r.Label)
	}
}

// Every feature is checked by a test in test/ or spec/ that names it.
func TestFeaturesNeedTheirTests(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	if err := os.Remove(filepath.Join(root, "test", "integration", "api_test.rb")); err != nil {
		t.Fatal(err)
	}
	r := result(t, s, root, "features")
	for _, id := range []string{"catalogue-api", "health-check", "loan-report"} {
		if want := id + ": no test names this feature — add a `# feature: " + id + "` comment"; !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
}

func TestTableWithoutAModel(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	edit(t, root, "db/schema.rb", `  create_table "members"`, "  create_table \"fines\", force: :cascade do |t|\n    t.integer \"amount\"\n  end\n\n  create_table \"members\"")
	if r := result(t, s, root, "tables"); issues(r) != "fines: no model has this table" {
		t.Errorf("got %v", r)
	}
}

// What features serve, against routes as app.rb reports them, without a
// boot.
func TestServes(t *testing.T) {
	drawn := []route{
		{Verb: "GET", Path: "/", Controller: "books", Action: "index", Available: true, App: true, Source: "config/routes.rb:2"},
		{Verb: "GET", Path: "/books", Controller: "books", Action: "index", Available: true, App: true},
		{Verb: "PATCH", Path: "/books/:id", Controller: "books", Action: "update", Available: true, App: true},
		{Verb: "PUT", Path: "/books/:id", Controller: "books", Action: "update", Available: true, App: true},
		{Verb: "PATCH", Path: "/authors/:id", Controller: "authors", Action: "update", Available: true, App: true},
		{Verb: "PUT", Path: "/authors/:id", Controller: "authors", Action: "update", Available: true, App: true},
		{Verb: "GET|POST", Path: "/search", Controller: "search", Action: "show", Available: true, App: true},
		{Verb: "", Path: "/jobs", RackApp: "MissionControl::Jobs::Engine", App: true},
		{Verb: "POST", Path: "/ping", RackApp: "PingApp", App: true},
		{Verb: "GET", Path: "/old", Redirect: true, App: true, Source: "config/routes.rb:9"},
		{Verb: "GET", Path: "/lambda", Inline: true, App: true, Source: "config/routes.rb:10"},
		{Verb: "GET", Path: "/stats", Controller: "books", Action: "stats", App: true},
		{Verb: "GET", Path: "/rails/active_storage/blobs", Controller: "active_storage/blobs", Action: "show", Gem: "activestorage"},
	}
	features := []intent.Feature{
		{ID: "browse", Serves: []string{"books#index", "books#update", "PATCH /authors/:id", "search#show", "GET /old"}},
		{ID: "ops", Serves: []string{"MissionControl::Jobs::Engine", "books#index", "books#destroy", "BooksController", "PingApp"}},
		{ID: "files", Serves: []string{"active_storage/blobs#show"}},
	}
	got := strings.Join(servesIssues(features, drawn), "\n")
	for _, want := range []string{
		"GET / → books#index (config/routes.rb:2): served by browse and ops — one feature serves each route",
		"GET /books → books#index: served by browse and ops",
		"GET /lambda → a block (config/routes.rb:10): no feature serves it — add `GET /lambda` to a feature's **Serves.** line in spore.md",
		"GET /stats → books#stats: no feature serves it — add `books#stats`",
		"ops serves `books#destroy`, which the app does not draw",
		"ops serves `BooksController`: write controller#action, a Rack app's constant, or METHOD /path",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no issue %q in:\n%s", want, got)
		}
	}
	if n := len(strings.Split(got, "\n")); n != 6 {
		t.Errorf("want 6 issues, got %d:\n%s", n, got)
	}
	if got := strings.Join(missingActions(drawn), "\n"); got != "GET /stats → books#stats: the controller has no such action" {
		t.Errorf("missing actions: %s", got)
	}
}

func TestRouteDrift(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	edit(t, root, "spore.md", "**Serves.** `health#show`", "")
	edit(t, root, "spore.md", "**Serves.** `books#create`", "**Serves.** `books#create`, `books#destroy`")
	r := result(t, s, root, "routes — each of the app's own")
	for _, want := range []string{
		"manage-catalogue serves `books#destroy`, which the app does not draw",
		"GET /health → health#show (config/routes.rb:13): no feature serves it",
	} {
		if !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
	// A route the app registers inside an engine, to its own controller, is
	// the app's: routes.rb does not show it, but the app's code answers it.
	edit(t, root, "spore.md", "**Serves.** `Kit::Engine`, `reports#index`", "**Serves.** `Kit::Engine`")
	r = result(t, s, root, "routes — each of the app's own")
	if want := "GET /admin/reports → reports#index (registered inside Kit::Engine, app/controllers/reports_controller.rb): no feature serves it — add `reports#index`"; !strings.Contains(issues(r), want) {
		t.Errorf("no issue %q in:\n%s", want, issues(r))
	}
	edit(t, root, "app/controllers/reports_controller.rb", "def index", "def summary")
	if r := result(t, s, root, "routes — each controller"); !strings.Contains(issues(r), "GET /admin/reports → reports#index (registered inside Kit::Engine") {
		t.Errorf("an engine route's missing action is not reported: %v", r.Issues)
	}
	if g := result(t, s, root, "routes drawn by gems"); !strings.HasSuffix(g.Label, ": none") || !g.OK {
		t.Errorf("gem routes: %v", g)
	}
}

func TestAssociations(t *testing.T) {
	sch := &schema{tables: map[string][]string{"loans": {"id", "book_id"}}}
	models := []model{
		{Name: "Loan", Table: "loans", App: true, Associations: []association{
			{Macro: "belongs_to", Name: "book", ForeignKey: "book_id"},
			{Macro: "belongs_to", Name: "member", ForeignKey: "member_id"},
			{Macro: "has_many", Name: "notes", Invalid: "Missing model Note"},
		}},
		{Name: "ActiveStorage::Blob", Table: "active_storage_blobs", Gem: "activestorage", Associations: []association{
			{Macro: "belongs_to", Name: "nowhere", ForeignKey: "nowhere_id"},
		}},
	}
	got := strings.Join(associationIssues(models, sch), "\n")
	want := "Loan.member: its foreign key member_id is not a column of loans\nLoan.notes: Rails rejects it: Missing model Note"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestAssociationDrift(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	write(t, root, "app/models/author.rb", "class Author < ApplicationRecord\n  has_many :books\n  has_many :reviews\nend\n")
	write(t, root, "app/models/loan.rb", "class Loan < ApplicationRecord\n  belongs_to :book\n  belongs_to :member\n  belongs_to :lender, class_name: \"Member\"\nend\n")
	r := result(t, s, root, "associations")
	for _, want := range []string{
		"Author.reviews: Rails rejects it:",
		"Loan.lender: its foreign key lender_id is not a column of loans",
	} {
		if !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
}

// feature: verify-project — a Rails spore split into areas: the models,
// routes and gems are linked to whichever file describes them.
func TestSplitSpore(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	lend := "### lend-book: Lend a book\n\n**Serves.** `loans#create`\n\n**Acceptance criteria.**\n- Given a member and a due date, `POST /books/:book_id/loans` records a loan.\n"
	edit(t, root, "spore.md", lend, "")
	edit(t, root, "spore.md", "## Features", "## Areas\n\n- `lending` — who has which book.\n\n## Features")
	edit(t, root, "spore.md", "- `pagy` — paginates the catalogue; lighter than kaminari.\n", "")
	write(t, root, "spore/lending.md", "# lending\n\n## Intent\n\nRecords loans.\n\n## Components\n\n`Loan` joins a book to a member.\n\n## Features\n\n"+lend+
		"\n## Dependencies\n\n- `pagy` — pages the list of loans.\n")
	for _, r := range append((intent.Checker{}).Run(s, root), (Checker{}).Run(s, root)...) {
		if !r.OK {
			t.Errorf("zoom %d %s: %s", r.Zoom, r.Label, issues(r))
		}
	}
}
