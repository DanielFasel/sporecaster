package rails

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

// write puts content at rel under root.
func write(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// edit replaces old, which must be there, with new in the file rel.
func edit(t *testing.T, root, rel, old, new string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s has no %q", rel, old)
	}
	write(t, root, rel, strings.Replace(string(data), old, new, 1))
}

// The dumper writes indexes and constraints inside a table the way it writes
// columns, a key other than id on create_table, and some columns with their
// SQL type; none of these is a column verify should get wrong.
func TestSchemaDumperLines(t *testing.T) {
	root := t.TempDir()
	write(t, root, "db/schema.rb", `ActiveRecord::Schema[8.1].define(version: 2026_12_22_000000) do
  create_schema "billing"
  create_table "isbns", primary_key: "code", force: :cascade do |t|
    t.string "note"
  end

  create_table "skus", primary_key: "code", id: :string, force: :cascade do |t|
    t.column "status", "enum('draft','live')"
    t.check_constraint "status IS NOT NULL", name: "status_present"
    t.exclusion_constraint "tsrange(a, b) WITH &&", using: :gist
    t.unique_constraint ["note"], deferrable: :immediate
    t.index "lower(note)", name: "index_skus_on_lower_note"
  end

  create_virtual_table "search", "fts5", ["body"]
  add_check_constraint "skus", "code <> ''", name: "code_present", validate: false
end
`)
	sch, err := readSchema(root)
	if err != nil {
		t.Fatal(err)
	}
	sch.keyTypes("sqlite3")
	want := map[string][]column{
		"isbns": {{"code", "integer"}, {"note", "string"}},
		"skus":  {{"code", "string"}, {"status", "enum"}},
	}
	for table, cols := range want {
		if got := sch.tables[table]; len(got) != len(cols) || (len(got) > 0 && (got[0] != cols[0] || got[1] != cols[1])) {
			t.Errorf("%s: columns %v, want %v", table, got, cols)
		}
	}
	sch.tables["isbns"][0].typ = ""
	if sch.keyTypes("postgresql"); sch.tables["isbns"][0].typ != "bigint" {
		t.Errorf("a Postgres key's default type is bigint, got %q", sch.tables["isbns"][0].typ)
	}
}

// What Rails decides about routes and associations, read from a booted app:
// has_and_belongs_to_many's own join models, an association Rails cannot
// resolve, a redirect, a lambda, via: :all, Rack apps routed to and mounted,
// and an engine's routes. Verify opens no database while it reads the app,
// and does not wait on a process the app leaves running.
func TestWhatRailsDecides(t *testing.T) {
	root, s := fixture(t)
	requireRails(t, root)
	edit(t, root, "config/application.rb", `# require "active_storage/engine"`, `require "active_storage/engine"`)
	write(t, root, "config/storage.yml", "test:\n  service: Disk\n  root: <%= Rails.root.join(\"tmp/storage\") %>\n")
	edit(t, root, "config/environments/test.rb", "Rails.application.configure do\n", "Rails.application.configure do\n  config.active_storage.service = :test\n")
	write(t, root, "config/initializers/helper.rb", `Process.detach(Process.spawn("sleep", "60"))`+"\n")
	write(t, root, "app/models/author.rb", "class Author < ApplicationRecord\n  has_many :books\n  has_and_belongs_to_many :members\nend\n")
	write(t, root, "app/models/member.rb", "class Member < ApplicationRecord\n  has_many :loans\n  has_and_belongs_to_many :authors\n  has_many :readers, through: :loans\nend\n")
	edit(t, root, "db/schema.rb", `  add_foreign_key "books", "authors"`, "  create_table \"authors_members\", id: false, force: :cascade do |t|\n    t.integer \"author_id\", null: false\n    t.integer \"member_id\", null: false\n  end\n\n  add_foreign_key \"books\", \"authors\"")
	write(t, root, "lib/ping_app.rb", "class PingApp\n  def self.call(env) = [200, {}, [\"pong\"]]\nend\n")
	edit(t, root, "config/routes.rb", "Rails.application.routes.draw do\n", "require_relative \"../lib/ping_app\"\nRails.application.routes.draw do\n")
	edit(t, root, "config/routes.rb", `  get "health", to: "health#show"`, `  get "health", to: "health#show"
  get "old", to: redirect("/books")
  get "lambda", to: ->(env) { [200, {}, ["ok"]] }
  match "anything", to: "health#show", via: :all
  post "ping", to: PingApp
  mount PingApp, at: "/mounted"`)
	for _, f := range []string{"test.sqlite3", "test.sqlite3-shm", "test.sqlite3-wal"} {
		os.Remove(filepath.Join(root, "storage", f))
	}
	t.Setenv("DATABASE_URL", "sqlite3:"+filepath.Join(root, "nowhere", "x.sqlite3"))

	author, member := &s.Models[0], &s.Models[2]
	author.Relations = append(author.Relations, spore.Relation{Name: "members", Kind: "has_and_belongs_to_many"})
	member.Relations = append(member.Relations,
		spore.Relation{Name: "authors", Kind: "has_and_belongs_to_many"},
		spore.Relation{Name: "readers", Kind: "has_many", Through: "loans"})
	health := &s.ExternalChannels[2]
	health.Routes = append(health.Routes,
		spore.Route{Method: "ANY", Path: "/anything", Handler: "health#show"},
		spore.Route{Method: "POST", Path: "/ping", Handler: "PingApp"},
		spore.Route{Method: "ANY", Path: "/mounted", Handler: "PingApp"})

	start := time.Now()
	results := (Checker{}).Run(s, root)
	if took := time.Since(start); took > 50*time.Second {
		t.Errorf("verify waited %v, on the process the app left running", took)
	}
	byLabel := map[string]spore.Result{}
	for _, r := range results {
		byLabel[r.Label] = r
	}
	if r := byLabel["Rails app — boots"]; !r.OK {
		t.Fatalf("does not boot: %s", issues(r))
	}
	for label, r := range byLabel {
		if strings.HasPrefix(label, "models") || strings.HasPrefix(label, "tables") || strings.HasPrefix(label, "Author") {
			if !r.OK {
				t.Errorf("%s: %s", label, issues(r))
			}
		}
	}
	member2 := issues(byLabel["Member — relations"])
	if !strings.Contains(member2, `Member.readers: Rails rejects it: Could not find the source association`) || strings.Contains(member2, "authors") {
		t.Errorf("Member — relations: %s", member2)
	}
	routes := issues(byLabel["routes — the app's own, both ways"])
	for _, want := range []string{
		"GET /old (config/routes.rb:15): a redirect, which spore.yaml cannot declare yet",
		"GET /lambda (config/routes.rb:16): a block or lambda",
	} {
		if !strings.Contains(routes, want) {
			t.Errorf("no issue %q in:\n%s", want, routes)
		}
	}
	if n := len(strings.Split(routes, "\n")); n != 2 {
		t.Errorf("want only the redirect and the lambda, got:\n%s", routes)
	}
	var gems string
	for label := range byLabel {
		if strings.HasPrefix(label, "routes drawn by gems") {
			gems = label
		}
	}
	if !strings.Contains(gems, "activestorage ") || strings.Contains(gems, "outside the app") {
		t.Errorf("engine routes not counted by gem: %s", gems)
	}
	if _, err := os.Stat(filepath.Join(root, "storage", "test.sqlite3")); err == nil {
		t.Error("reading the app created its test database")
	}
}

// When the app's own Bundler config unfreezes the bundle, a boot that
// rewrites Gemfile.lock gets it put back, and fails.
func TestBootKeepsGemfileLock(t *testing.T) {
	root, _ := fixture(t)
	requireRails(t, root)
	lock, err := os.ReadFile(filepath.Join(root, "Gemfile.lock"))
	if err != nil {
		t.Fatal(err)
	}
	edit(t, root, "Gemfile", `gem "rails", "~>`, "gem \"base64\"\ngem \"rails\", \"~>")
	cfg := exec.Command("bundle", "config", "set", "--local", "frozen", "false")
	cfg.Dir = root
	if out, err := cfg.CombinedOutput(); err != nil {
		t.Skipf("bundle config: %v\n%s", err, out)
	}
	_, err = boot(root)
	if err == nil || !strings.Contains(err.Error(), "rewrote Gemfile.lock, so verify put it back") {
		t.Errorf("got %v", err)
	}
	if after, _ := os.ReadFile(filepath.Join(root, "Gemfile.lock")); string(after) != string(lock) {
		t.Error("Gemfile.lock was left rewritten")
	}
}
