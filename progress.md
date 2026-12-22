# Progress

## First loop
`sporecaster verify` — load spore.yaml, run Go structural checks, print a pass/fail report.

## Completed

### Verify
- Zoom 0 — intent: spore.md has its sections, names every package as a component, and every command, route and flow names a documented feature (opt-in)
- Loading: spore.yaml is read strictly — unknown fields, missing `app`/`language`, duplicate packages and names that resolve to no package are all reported at once, before any check runs
- The Go checker loads the module once through `go/packages`, with types: build tags count, calls are resolved by type
- Zoom 1 — skeleton: package directories exist, declared files present, each holds a Go package with the declared name that type-checks; every Go package in the module is declared
- Zoom 2 — connections: import graph (declared vs actual, both directions; imports of undeclared module packages named at the importer), CLI commands handled in core (literal or constant cases), os.Exit only in `terminates_at` (under any import name), sentinel errors exported, goroutines started by name and stoppable where declared, internal channels made/sent/received (incl. range)/closed with their declared element type
- Zoom 3 — contracts: symbols by name and kind in both directions; signatures compared as source without parameter names, generics included; struct fields (embedded too); methods of interfaces and of types that declare them; var/const types; `implements` decided by the type checker
- Rails: placeholder checker reports "not implemented" instead of passing
- Checker tests: `internal/verify/golang/testdata/calc` is a small project that matches its spore; each test case breaks one thing and expects the matching zoom 1–3 issue

### Spore model
- Packages, core, exports (func, struct, interface, var, const), error handling, external channels (commands, routes), goroutines, internal channels, flows
- `feature:` on commands, routes and flows; top-level `intent` field naming spore.md

### Commands
- `verify`, `inspect` (graph view with verification status and flow highlighting), `init --new|--existing|--update`
- `init` lives in `scaffold`, tested against its acceptance criteria on temporary directories; `main` only parses and dispatches

### Agents and docs
- Shipped: `.sporecaster/README.md` (rules, words, commands, agent table — read by every agent), `method.md` (reasoning, read by architect/reviewer/convert), `reference.md` (spore.yaml fields for the project's language), five agents; templates for spore.md and spore.yaml
- Project layout: the project owns spore.md, spore.yaml, progress.md and AGENTS.md; sporecaster owns `.sporecaster/` and one marked block in AGENTS.md, both refreshed by `init --update`
- This repo is set up by `init` like any project: its `.sporecaster/` is generated from `assets/`, committed, and checked by a test

---

## Next

### Tests
- Feature → test link: verify that every feature id is referenced by at least one test

### Flows
- Check that a flow's step packages exist and that its package sequence is consistent with the import graph
- Generate integration test stubs from flows

### HTTP and web
- Verify that declared routes have handlers wired to the declared handler package
- Visualiser: route table; show features from spore.md

### Rails
- Real checks for Rails conventions: routes, models and associations, service objects

---

## Known gaps

- External dependencies (`gopkg.in/yaml.v3` etc.) not declared in spore.yaml
- `verify <path>` reads the spore at path but always checks the code in the current directory
- `inspect` loads Cytoscape from unpkg.com, so it does not work offline

## Deferred
- `visualizer` HTTP server goroutine — blocks in `http.ListenAndServe`; needs graceful shutdown and a goroutine declaration in spore.yaml
