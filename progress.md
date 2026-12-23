# Progress

<!--
Where the work stands, so the next session, a person's or an agent's, can
pick it up. Read it before changing anything; update it before you stop.
Keep the sections, even empty ones.
-->

## First loop

`sporecaster verify` — load spore.yaml, run the Go checks, print a pass/fail report. Done.

## Done

**Loading**
- Each language has a dialect: sections its checker does not check are rejected at load, with directions (Rails: everything but app, description and language)
- spore.yaml is read strictly: unknown fields, a missing `app` or `language`, duplicate packages, unknown kinds and names that resolve to no package are all reported at once, before any check runs; a field an earlier format had (`core`, `go_package`, `intent`, `architecture`) fails with directions to the new form
- `init --update` reads only the language, so it installs the new reference even for a spore the loader rejects

**Verify**
- Zoom 0 — intent: spore.md has its sections, names every package as a component, every command and flow names a documented feature, and no template placeholder is left (always; a missing spore.md fails it)
- The Go checker loads the module once through `go/packages`, with types: build tags count, calls are resolved by type
- Zoom 1 — skeleton: package directories exist, declared files present, each holds a Go package with the declared name that type-checks; every Go package in the module is declared
- Zoom 2 — connections: import graph in both directions, with imports of undeclared module packages named at the importer; CLI commands handled in the package their channel names, by default the only entry package (literal or constant cases); the process ended only in `terminates_at` — `os.Exit`, `syscall.Exit`, `log.Fatal` and its kin, `flag.Parse`, `flag.CommandLine.Parse`, `flag.ExitOnError` — under any import name (in a library, `main` means nowhere); sentinel errors exported; goroutines started by name and stoppable where declared; internal channels made, sent on, received from (range included) and closed with their declared element type
- Zoom 3 — contracts: symbols by name and kind in both directions; signatures compared as source without parameter names, generics included; struct fields, embedded ones too; methods of interfaces and of types that declare them; var/const types; `implements` decided by the type checker
- Rails: the app's own records are its shape, linked to spore.md — the app booted through bin/rails runner; every model named under Components, and every class in a directory the app added under app/ (app/services and the like), or a namespace it is in; every schema.rb table has its model; every route served by exactly one feature's **Serves.** line, both ways, routes the app registers inside a mounted engine to its own controllers included, gem routes counted; every gem the Gemfile names listed under Dependencies in spore.md, both ways; every action defined; associations valid, with their foreign keys; a boot failure says what was not checked, and to run bundle install when gems are missing; the fixture is `internal/verify/rails/testdata/library`, a small Rails 8.1 app; `init --language rails` writes a Rails spore.yaml
- Features ↔ tests: every feature is named by a test's `feature:` comment (`//` in Go's `_test.go`, `#` in Rails' test/ and spec/), and every name a test gives is a feature, at zoom 2 in both languages; one shared package, `verify/featuretest`
- Tests: `internal/verify/golang/testdata/calc` matches its spore, and each case breaks one thing and expects the matching issue; the intent checker, the loader and init have tests from their acceptance criteria

**Spore model**
- Packages of kind entry (main packages, any number), internal or shared; exports (func, struct, interface, var, const, type, with methods on any named type), error handling, external channels (commands), goroutines, internal channels, flows
- `feature:` on commands and flows; a `**Serves.**` line on a feature in spore.md for a framework's routes

**Areas**
- A spore splits by area: `spore/<area>.md`, and `spore/<area>.yaml` outside Rails, beside the root pair; the loader merges the area YAML (packages, flows and commands marked with their area; an area adds commands to a channel by its name alone); zoom 0 checks the root's `## Areas` against the files, sections per file, feature ids across files, each package described in its own file, entry points serving their own area's features or the root's, placeholders everywhere, each library listed once; Rails reads all files as one; the visualiser draws a box per area around its packages, side by side so boxes never overlap
- This repo's own spore is split: verification, inspection, setup; the root keeps `sporecaster` and `spore`
- `verify [path]` and `inspect [path]` check the directory the spore is in, and take a directory

**Commands**
- `verify`, `inspect` (graph view with verification status and flow highlighting, served on loopback only), `init --new|--existing|--update`
- The page's decisions — the terminates_at marker, channel edges, goroutine nodes, area boxes, the summary — are tested by running the real viz.js under node
- Each checker describes its own zoom levels in the report; `verify` knows nothing about any language
- `init` lives in `scaffold`; `main` only parses and dispatches

**Agents and docs**
- Shipped: `.sporecaster/README.md` (rules and words, read by every agent), `method.md` (reasons), `reference.md` (formats: a shared part plus the language's), five agents that add only what their role needs, written for every language — they say *part*, and each language's reference part says what a part is and what to fill in at each zoom level; templates for spore.md, spore.yaml and progress.md
- The templates leave `{{placeholders}}` that zoom 0 reports, so an unwritten spore never passes
- Superseded features: a `**Superseded by**` line names the replacing feature, checked at zoom 0 (declared, not itself, not superseded too)
- Seeds: a `spore.md` file marked `Status: **seed**` keeps its placeholders as open questions — listed under the check, in the verdict's count and on the inspect page — and passes; the status follows the placeholders (a seed with none fails); the convert agent drafts as a seed
- Tests keep the reference honest: every spore.yaml field appears in it, and every example in it decodes strictly
- Project layout: the project owns spore.md, spore.yaml, progress.md and its agent files; sporecaster owns `.sporecaster/`, refreshed by `init --update`; init prints the sentence that points agents to it, and never writes an agent file
- This repo is set up by `init` like any project: its `.sporecaster/` is generated from `assets/`, committed, and checked by a test

## In progress

## Next

- Flows: check that a flow's package sequence is consistent with the import graph; generate integration test stubs from flows
- HTTP and web: routes in Go spores; a route table and the features from spore.md in the visualiser
- Rails, next: entry points that are not routes — rake tasks, recurring jobs in config/recurring.yml, scripts; jobs with their queues and schedules, mailers, the controllers' authentication guards; db/structure.sql and several databases; views stay in spore.md
- Deferred: `visualizer.Serve` blocks in `http.Serve` with no graceful shutdown; inspect stops only when interrupted

## Open questions

## Known gaps

- Exits verify does not see: inside other modules (a third-party logger's `Fatal`, `cobra.CheckErr`), handed in as a function value or an interface, and an `ExitOnError` flag set made in the exempt package but parsed elsewhere
- Go dependencies are listed under Dependencies in spore.md but not checked against go.mod yet; dependencies outside the package manager (a script's Python packages, system tools) are listed in plain words and never checked
- The zoom 0 report for a Rails spore still lists the checks about packages, entry points and flows, which a Rails spore has none of
- Routes drawn in a loop need one Serves entry each
- `inspect` loads Cytoscape from unpkg.com, so it does not work offline
- The page's tests need node; where it is not installed they are skipped, and say so

## Lessons

- Kept in `lessons.md`; this section is for a project's own, carried there.
