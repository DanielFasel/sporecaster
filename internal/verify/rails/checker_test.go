package rails

// feature: verify-project — the Rails checker against its fixture, a small
// library app whose code matches its spore.yaml.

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
	if len(a.Routes) != 9 || len(a.Models) != 4 || !strings.HasPrefix(a.Rails, "8.") {
		t.Errorf("Rails %s, %d routes, %d models; want 8.x, 9 and 4", a.Rails, len(a.Routes), len(a.Models))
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

func TestReadsTheSchema(t *testing.T) {
	root, _ := fixture(t)
	sch, err := readSchema(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sch.order, []string{"authors", "books", "loans", "members"}) {
		t.Errorf("tables %v", sch.order)
	}
	if got := sch.tables["loans"]; len(got) != 6 || got[2] != (column{name: "due_on", typ: "date"}) {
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

func TestModelDrift(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	if err := os.WriteFile(filepath.Join(root, "app", "models", "fine.rb"), []byte("class Fine < ApplicationRecord\nend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.Models = append(s.Models, spore.Model{Name: "Reservation"})
	r := result(t, s, root, "models")
	for _, want := range []string{
		"Fine: defined in app/models/fine.rb, but not declared under models",
		"Reservation: declared, but the app defines no such model",
	} {
		if !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
}

func TestTableWithoutAModel(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	path := filepath.Join(root, "db", "schema.rb")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	extra := strings.Replace(string(data), `  create_table "members"`, "  create_table \"fines\", force: :cascade do |t|\n    t.integer \"amount\"\n  end\n\n  create_table \"members\"", 1)
	if err := os.WriteFile(path, []byte(extra), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := result(t, s, root, "tables"); !strings.Contains(issues(r), "fines: no declared model has this table") {
		t.Errorf("got %v", r)
	}
}

// The comparison, on routes as app.rb reports them, without a boot.
func TestCompareRoutes(t *testing.T) {
	drawn := []route{
		{Verb: "GET", Path: "/books", Controller: "books", Action: "index", Available: true, App: true, Source: "config/routes.rb:2"},
		{Verb: "PATCH", Path: "/books/:id", Controller: "books", Action: "update", Available: true, App: true},
		{Verb: "PUT", Path: "/books/:id", Controller: "books", Action: "update", Available: true, App: true},
		{Verb: "GET|POST", Path: "/search", Controller: "search", Action: "show", Available: true, App: true},
		{Verb: "", Path: "/jobs", RackApp: "MissionControl::Jobs::Engine", App: true},
		{Verb: "POST", Path: "/ping", RackApp: "PingApp", App: true},
		{Verb: "", Path: "/*path", Controller: "errors", Action: "missing", Available: true, App: true},
		{Verb: "GET", Path: "/old", Redirect: true, App: true, Source: "config/routes.rb:9"},
		{Verb: "GET", Path: "/lambda", Inline: true, App: true, Source: "config/routes.rb:10"},
		{Verb: "GET", Path: "/stats", Controller: "books", Action: "stats", Available: false, App: true},
		{Verb: "GET", Path: "/rails/active_storage/blobs", Controller: "active_storage/blobs", Action: "show", Gem: "activestorage"},
	}
	declared := []spore.Route{
		{Method: "GET", Path: "/books", Handler: "books#index"},
		{Method: "PATCH", Path: "/books/:id", Handler: "books#update"},
		{Method: "PUT", Path: "/books/:id", Handler: "books#update"},
		{Method: "GET", Path: "/search", Handler: "search#show"},
		{Method: "ANY", Path: "/jobs", Handler: "MissionControl::Jobs::Engine"},
		{Method: "ANY", Path: "/ping", Handler: "PingApp"},
		{Method: "ANY", Path: "/*path", Handler: "errors#missing"},
		{Method: "GET", Path: "/stats", Handler: "books#stats"},
		{Method: "DELETE", Path: "/books/:id", Handler: "books#destroy"},
	}
	got := strings.Join(compareRoutes(declared, drawn), "\n")
	for _, want := range []string{
		"PUT /books/:id → books#update: implied by its PATCH",
		"POST /search → search#show (): drawn, but not declared",
		"GET /old (config/routes.rb:9): a redirect, which spore.yaml cannot declare yet",
		"GET /lambda (config/routes.rb:10): a block or lambda, which spore.yaml cannot declare",
		"POST /ping → PingApp (): drawn, but not declared",
		"ANY /ping → PingApp: declared, but the app does not draw it",
		"GET /stats → books#stats: the controller has no such action",
		"DELETE /books/:id → books#destroy: declared, but the app does not draw it",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no issue %q in:\n%s", want, got)
		}
	}
	// Declared and drawn alike, or drawn by a gem: no issue.
	for _, line := range strings.Split(got, "\n") {
		for _, clean := range []string{"GET /books →", "PATCH /books/:id →", "GET /search →", "ANY /jobs →", "ANY /*path →", "GET /rails/active_storage"} {
			if strings.HasPrefix(line, clean) {
				t.Errorf("unexpected issue: %s", line)
			}
		}
	}
}

func TestRouteDrift(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	web := &s.ExternalChannels[0]
	web.Routes = append(web.Routes, spore.Route{Method: "DELETE", Path: "/books/:id", Handler: "books#destroy", Feature: "manage-catalogue"})
	s.ExternalChannels[2].Routes = nil // the health check, no longer declared
	r := result(t, s, root, "routes — the app's own")
	for _, want := range []string{
		"DELETE /books/:id → books#destroy: declared, but the app does not draw it",
		"GET /health → health#show (config/routes.rb:13): drawn, but not declared",
	} {
		if !strings.Contains(issues(r), want) {
			t.Errorf("no issue %q in:\n%s", want, issues(r))
		}
	}
	if g := result(t, s, root, "routes drawn by gems"); !strings.HasSuffix(g.Label, ": none") || !g.OK {
		t.Errorf("gem routes: %v", g)
	}
}

func TestCompareRelations(t *testing.T) {
	sch := &schema{tables: map[string][]column{"loans": {{name: "book_id", typ: "integer"}}}}
	code := model{Name: "Loan", Table: "loans", Associations: []association{
		{Macro: "belongs_to", Name: "book", ClassName: "Book", ImpliedClassName: "Book", ForeignKey: "book_id"},
		{Macro: "belongs_to", Name: "member", ClassName: "Member", ImpliedClassName: "Member", ForeignKey: "member_id"},
		{Macro: "belongs_to", Name: "lender", ClassName: "Member", ImpliedClassName: "Lender", ForeignKey: "book_id"},
		{Macro: "has_many", Name: "notes", ClassName: "Note", ImpliedClassName: "Note", Invalid: "Missing model Note"},
		{Macro: "belongs_to", Name: "subject", Polymorphic: true, ForeignKey: "subject_id"},
		{Macro: "has_one_attached", Name: "receipt"},
	}}
	declared := spore.Model{Name: "Loan", Relations: []spore.Relation{
		{Name: "book", Kind: "belongs_to", Model: "Book"},
		{Name: "member", Kind: "has_one"},
		{Name: "lender", Kind: "belongs_to"},
		{Name: "notes", Kind: "has_many"},
		{Name: "subject", Kind: "belongs_to"},
		{Name: "reviews", Kind: "has_many"},
	}}
	got := strings.Join(compareRelations(declared, code, sch), "\n")
	for _, want := range []string{
		"Loan.book: model Book is implied by the name; leave it out",
		"Loan.member: belongs_to in the code, has_one declared",
		"Loan.member: its foreign key member_id is not a column of loans",
		"Loan.lender: its model is Member, which the name does not imply — declare model: Member",
		"Loan.notes: Rails rejects it: Missing model Note",
		"Loan.subject: a polymorphic association, which spore.yaml cannot declare yet",
		"Loan.reviews: declared, but Loan has no such association",
		"Loan.receipt: in the code (has_one_attached), but not declared",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no issue %q in:\n%s", want, got)
		}
	}
}

func TestRelationDrift(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	if err := os.WriteFile(filepath.Join(root, "app", "models", "author.rb"), []byte("class Author < ApplicationRecord\n  has_many :books\n  has_many :reviews\nend\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	book := &s.Models[1]
	book.Relations = book.Relations[:1] // loans no longer declared
	r := result(t, s, root, "Author — relations")
	if !strings.Contains(issues(r), "Author.reviews: in the code (has_many), but not declared") {
		t.Errorf("Author: %s", issues(r))
	}
	if r := result(t, s, root, "Book — relations"); !strings.Contains(issues(r), "Book.loans: in the code (has_many), but not declared") {
		t.Errorf("Book: %s", issues(r))
	}
}

func TestCompareFields(t *testing.T) {
	sch := &schema{tables: map[string][]column{"loans": {
		{name: "book_id", typ: "integer"}, {name: "due_on", typ: "date"}, {name: "returned_at", typ: "datetime"},
		{name: "note", typ: "text"}, {name: "created_at", typ: "datetime"}, {name: "updated_at", typ: "datetime"},
	}}}
	code := model{Name: "Loan", Table: "loans", Associations: []association{{Macro: "belongs_to", Name: "book", ForeignKey: "book_id"}}}
	declared := spore.Model{Name: "Loan", Fields: []spore.Field{
		{Name: "due_on", Type: "datetime"},
		{Name: "returned_at", Type: "datetime"},
		{Name: "book_id", Type: "integer"},
		{Name: "fine", Type: "decimal"},
	}}
	got := strings.Join(compareFields(declared, code, sch), "\n")
	for _, want := range []string{
		"Loan.due_on: date in db/schema.rb, datetime declared",
		"Loan.book_id: implied by Rails; leave it out",
		"Loan.fine: declared, but loans has no such column",
		"Loan.note: a text column of loans, but not declared",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no issue %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "returned_at") || strings.Contains(got, "created_at") {
		t.Errorf("unexpected issues:\n%s", got)
	}
}
