# sporecaster

## Intent

Sporecaster keeps an AI-assisted codebase from eroding. It gives a project a
**spore** — a spec in two files, `spore.md` for intent and behaviour and
`spore.yaml` for shape — checks that the code still matches it, and ships
agent instructions that make the spore the first thing every agent reads.

It is for developers who build with AI agents and want the design to stay
something they decided, rather than something that accumulated.

**Non-goals.**
- It does not check behaviour. Verify checks shape and the links between
  the two halves of the spore; tests check behaviour.
- It does not generate code. Agents generate code from the spore;
  sporecaster tells them, and the human, when the result has drifted.
- It does not run agents or depend on one agent tool. It ships their
  instructions as plain markdown, found through whichever file the
  project's agent tools read.

## Components

Sporecaster is a single CLI binary. `spore.yaml` covers every part of it.

`sporecaster` is the entry package: the main package. It parses the subcommand and
its flags, selects the language checker for the spore's `language`,
combines it with the intent checker, and dispatches. It does no work of its
own, and it is the only package that ends the process; everything else
returns errors.

`spore` is the shared vocabulary: every struct that represents a parsed
`spore.yaml` field, and `Result`, the output of a check. It has no logic
and no imports. Every other package depends on it rather than on each
other, which keeps the dependency graph a star rather than a web. Its JSON
tags make it the wire format for the visualiser as well.

`loader` turns a `spore.yaml` on disk into a `*spore.Spore`, and rejects
one that is not a well-formed spore: a field the model does not define —
with directions to the new form for one an earlier format had — a missing
`app` or `language`, a package declared twice, a kind it does not know, a
cli channel with commands and no package to check them in, a name that
refers to no declared package, or a section the language's checker does not
check. It reports every such problem at once. It knows which sections each
language has and how names are spelled in it; what they mean is each
checker's business.

`verify` owns the `Checker` interface — the extension point for new
languages — and the report: it runs a checker, groups results by zoom
level, and prints them under the checker's own description of each level.
It knows nothing about any language. Its implementations:

- `verify/intent` checks the links between `spore.md` and `spore.yaml`
  (zoom 0). It is language-independent and always runs: a project without
  `spore.md` fails it.
- `verify/golang` checks Go code against `spore.yaml`, by zoom level:
  skeleton (1), connections (2), contracts (3). It loads the module once,
  through the `go` command and with type information, so it checks what
  `go build` sees: build tags count, calls are resolved by type, and
  channels are matched by their element type.
- `verify/rails` checks a Rails app. It boots the app through
  `bin/rails runner` in the test environment to ask Rails what it draws
  and defines, reads `db/schema.rb` as a file, and links what the app
  records about itself to `spore.md`, through `verify/intent`: the models
  to *Components*, the routes to the features that serve them. It also
  checks what Rails leaves until a request fails: tables without a model,
  invalid associations, routes to missing actions.

`visualizer` and `visualizer/server` serve a local web page that draws
the packages, their imports, exports and flows, coloured by the latest
verification results.

`scaffold` writes what `init` puts into a project, in three modes — new,
existing, update — and keeps the project's files and sporecaster's apart:
it writes `spore.md`, `spore.yaml` and `progress.md` only when they are
missing, never writes an agent file — it prints the sentence that points
agents to the guidance — and replaces `.sporecaster/` wholesale on
update. It is the only code here that deletes
files.

`assets` embeds everything `init` writes into a project. Its
`sporecaster/` directory mirrors a project's `.sporecaster/`, and its
`ToolFiles` function is the one definition of what that directory holds,
used by `init` and by the test that keeps this repo's own copy current. It
also holds the reference — a part every language shares and a part per
language, joined into a project's `reference.md` — and the templates for
`spore.md`, `spore.yaml` and `progress.md`, and the sentence `init` prints
for the project's agent file. It lives at the module root rather
than under `internal/` so that the files it embeds sit next to it.

## Features

### verify-project: Verify a project against its spore

The core loop. The developer, or an agent after each change, runs verify
to learn whether the code and the spore still agree.

**Flow.** `sporecaster verify [path]` reads `spore.yaml` (default
`./spore.yaml`; a directory means its `spore.yaml`), and the area files
beside it in a split spore, runs the intent checks and the language checks
against the directory the spore is in, and prints every check grouped by zoom level, with
the issues under each failure.

**Acceptance criteria.**
- Given a spore and code that agree, verify prints every check as `ok`,
  ends with `spore verified: all checks passed`, and exits 0.
- Given any failing check, verify prints `FAIL` with each issue beneath
  it, ends with `spore verification failed`, and exits 1.
- Given a `spore.yaml` that cannot be read, has a field sporecaster does
  not define, lacks `app` or `language`, or names a package it does not
  declare, verify prints every such problem to stderr and exits 1 without
  running checks.
- Given a field an earlier format had — `core`, `go_package`, `intent`,
  `architecture` — the problem names its line and says where the fact
  lives now, from the old values, and the error says that `init --update`
  installs the reference for the current format.
- Given a section the spore's language does not check — in a Rails spore,
  anything but `app`, `description` and `language` — the spore does not
  load, and the problem says where the fact goes instead; `models`,
  `dependencies` and `routes`, which an earlier format had, say that the
  app's own files are their record.
- Given a Go `main` package not declared with `kind: entry`, or an entry
  package that is not `package main`, verify fails at zoom 1; only an
  entry package counts as `main` for `terminates_at`.
- Given a cli channel, its commands are looked for in the package its
  `handled_by` names, or else in the only entry package; with commands and
  neither, the spore does not load.
- Given a path to a spore in another directory, or that directory, verify
  checks the project there, wherever it is run from.
- Given a spore split into areas, verify reads `spore/<area>.yaml` into
  the one spore, each package, command and flow marked with its area; an
  area channel with only a name adds its commands to the channel declared
  elsewhere; an area file that sets the app's own fields, declares a
  channel twice, or exists in a Rails spore does not load.
- Given a spore split into areas, zoom 0 fails when the root's `## Areas`
  and the `spore/<area>.md` files differ, a `spore/<area>.yaml` has no
  `.md`, a file lacks its sections (Intent, Components and Areas in the
  root; Intent, Components and Features in an area), a feature id repeats
  across files, a package is not named under the *Components* of its own
  file, an entry point names a feature of another area, a placeholder is
  left in any file, or a library is listed in two files.
- Given no `spore.md` in the directory verify checks, zoom 0 fails with one
  issue saying so, and verify exits 1.
- Zoom 0 fails when `spore.md` lacks a required section, a package is not
  named under *Components*, or a command or flow names no declared
  feature.
- Given a Go package in the module that `spore.yaml` does not declare,
  verify fails at zoom 1 naming its directory, and at zoom 2 naming every
  package that imports it.
- Given a template placeholder (`{{…}}`) left in `spore.md` outside code,
  or in the app's `description`, zoom 0 fails listing each one.
- Given `error_handling.terminates_at`, zoom 2 fails for each place another
  package ends the process through the standard library — `os.Exit`,
  `syscall.Exit`, `log.Fatal` and its kin, `flag.Parse`,
  `flag.CommandLine.Parse` or `flag.ExitOnError` — naming the file, the
  line and the call. A panic is not reported. In a library, with no entry
  package, `terminates_at: main` means that no package may end it.
- Given `language: rails`, zoom 1 boots the app through `bin/rails runner`
  in the test environment, with the bundle frozen, and fails with the
  app's own error, its backtrace left out, when it does not boot — saying
  to run `bundle install` when the bundle is missing, and that nothing
  else was checked. Reading the app opens no database connection, an
  association Rails cannot resolve is reported without stopping the boot,
  a process the app leaves running does not hold verify past the boot, and
  a `Gemfile.lock` the boot rewrites is put back and fails it.
- Given `language: rails`, zoom 1 fails for a model the app defines that
  is not named under *Components* in `spore.md`, and for a table in
  `db/schema.rb` that no model, join table or gem model has.
- Given `language: rails`, zoom 2 fails for a route the app's own files
  draw that no feature's `**Serves.**` line names, or that two features
  name; for an entry there that names no route the app draws, or is not
  `controller#action`, a Rack app's constant or `METHOD /path`; and for a
  route whose controller lacks its action. Serving a PATCH serves its PUT
  twin; routes a gem draws are counted per gem and need not be served.
- Given `language: rails`, zoom 2 fails for an association Rails cannot
  resolve, and a `belongs_to` whose foreign key is not a column of its
  table.
- Given `language: rails`, zoom 2 compares the gems `Gemfile.lock` lists
  under DEPENDENCIES with the gems named under *Dependencies* in
  `spore.md`, both ways, without booting the app.

### inspect-project: Explore the spore visually

**Flow.** `sporecaster inspect [path]` loads `spore.yaml`, runs the same
checks as verify, and serves a page at `http://127.0.0.1:7171` showing the
package graph. Selecting a package shows its exports and verification
issues; selecting a flow highlights its packages in order.

**Acceptance criteria.**
- The page loads with every package drawn, coloured pass or fail from the
  current verification results.
- A failing verification does not prevent the page from being served.
- The page's summary counts every check, and lists the failing ones that
  belong to no package — `spore.md`, the module, undeclared packages — so
  it never reads "all checks passing" while verify fails.
- The page marks the packages `terminates_at` covers as verify decides it,
  draws a channel's edges only to the packages the spore names for it, and
  draws one node per goroutine, by the package that starts it.
- The page is served on the loopback interface only: other machines on
  the network cannot reach it, and inspect refuses to start on any other
  address.
- Requests addressed to any host but this machine's loopback name or
  address are refused, so a web page cannot read the project through the
  browser by re-pointing its own name at 127.0.0.1.
- The command blocks until interrupted.

### init-project: Start, adopt or refresh a project

A project owns `spore.md`, `spore.yaml`, `progress.md` and its agent files
(`AGENTS.md`, `CLAUDE.md` or whatever its tools read). Sporecaster owns
`.sporecaster/` — `README.md`, `method.md`, `reference.md` (the reference
for the project's language) and `agents/`. One sentence in the project's
agent file points to it; `init` prints the sentence, and the project adds
it.

**Flow.**
- `sporecaster init --new --language <lang>` writes the project files from
  templates and writes `.sporecaster/`.
- `--existing` does the same plus `.sporecaster/agents/convert.md`, which
  guides an agent through describing code that already exists.
- `--update` rewrites `.sporecaster/` from the current binary and removes
  files no longer shipped. It reads
  the language from `./spore.yaml` unless `--language` is given — only the
  language, so it works on a spore this version's loader rejects, and
  installs the reference that says how to fix it.

**Acceptance criteria.**
- Exactly one of `--new`, `--existing` and `--update` is required.
- `--language` is required for `--new` and `--existing`, and must be
  supported (today: `golang` and `rails`); otherwise the supported languages are
  listed and it exits 1.
- `spore.md`, `spore.yaml` and `progress.md` are written only when missing
  and never by `--update`.
- Init never writes an agent file. It prints the sentence that points
  agents to `.sporecaster/README.md`, or, when `AGENTS.md`, `CLAUDE.md`,
  `GEMINI.md` or `.github/copilot-instructions.md` already mentions that
  file, names it instead. Running init twice writes nothing the second
  time.
- `--update` rewrites `.sporecaster/agents/convert.md` only if it still
  exists, so a finished conversion stays finished.
- A spore straight from `init` fails zoom 0 for its template placeholders
  and for nothing else, so the first verify lists what to fill in.

### agent-guidance: Instructions for agents working in the project

Not a command: the agent files are a feature in their own right, because
they are how the spore reaches the agents. This feature has no
`spore.yaml` entry — it is the clearest example in this project of a part
`spore.md` covers alone.

Agents are reached in three steps, so each reads only what it needs.
The project's agent file — `AGENTS.md`, `CLAUDE.md` or whichever its tools
read — carries one sentence pointing to `.sporecaster/README.md`. That README — short, read by every agent — holds
the rules, the words, the commands and which instructions to follow for
which task. `reference.md` holds the format of both files, and
`method.md` the reasoning, read by the agents that shape or review the
spore:

- **Architect** shapes the spore, zoom level by zoom level, starting from
  intent.
- **Builder** implements one part at a time against `spore.yaml` and
  the feature's acceptance criteria in `spore.md`.
- **Debugger** fixes failures without drifting from the spore.
- **Reviewer** checks every change for drift between intent, shape and
  behaviour that verify cannot see.
- **Convert** brings an existing codebase under a spore, then is deleted.

**Acceptance criteria.**
- Each agent tells the reader which files to read first and what it must
  not change.
- The agents use the words defined in `.sporecaster/README.md` and agree
  with it on where each kind of fact lives. They are written for every
  language: they say *part*, and each language's reference part says what
  a part is and what to fill in at each zoom level, so a language is added
  by adding its reference part, not by branching every agent file.
- Each piece of guidance has one home: the rules and the words in
  `README.md`, the reasons in `method.md`, the formats in `reference.md`,
  the progress sections in the `progress.md` template. An agent file adds
  only what its role needs and points to the rest.
- The reference shows every field `spore.yaml` can hold, and every example
  in it is a valid spore.

## Dependencies

- `gopkg.in/yaml.v3` — reads `spore.yaml`, with line numbers and strict
  field checking.
- `golang.org/x/tools` — loads the checked module with type information
  (`go/packages`), so the Go checks see what `go build` sees.

## Decisions

- **Spore and code agree at all times; the spore is checked first.** Work
  is built from the spore down, and a disagreement is checked from the top
  down — `spore.md`, `spore.yaml`, the code — with the fix made at the
  first level that is wrong. Neither side is right by default, but deciding
  that the spore is wrong is a person's call, recorded here. Rejected: the
  code always wrong, which turns a mistaken spec into broken code; the
  spore always edited to match, which makes it a mirror of the code instead
  of a check on it; and documentation that trails the code, which goes
  stale by construction.
- **Two halves, each the home of different facts.** `spore.yaml` holds the
  shape, `spore.md` the intent and behaviour, and each fact has one
  home. Rejected: putting flows and descriptions only in `spore.yaml` —
  package-sequence flows do not fit convention-driven frameworks such as
  Rails, and `description` strings in YAML rot unreviewed.
- **A Rails spore has no flows.** Rails decides the path a request takes,
  so a flow in `spore.yaml` could hold only a trigger and an outcome —
  the feature's Flow in `spore.md` again, beside the app's own integration
  or system test that already checks it. The loader rejects the section.
  Rejected: trigger-and-outcome flows, unchecked prose in YAML; and
  checking a flow's trigger against the routes, which links two things
  each feature's Serves line already links.
- **A Rails app's own records are its shape.** `config/routes.rb`, the
  model files and `db/schema.rb` already record the routes, associations
  and columns, so the spore does not copy them: verify reads them from the
  booted app and links them to `spore.md` — every model named under
  *Components*, every route on a feature's `**Serves.**` line. A Rails
  `spore.yaml` names the app and nothing more. Rejected: declaring gems,
  models with their fields and relations, and routes in `spore.yaml`,
  checked both ways — a second record of everything, whose only new facts
  were the route→feature links, and which grew "leave it out" rules
  (implied columns, implied models, PUT twins) only to manage the copy.
- **A large spore splits by area.** `spore/<area>.md`, and
  `spore/<area>.yaml` where the language declares shape there, beside the
  root pair; the root lists the areas and keeps what spans them. Verify
  reads all the files as one spore, so the language checkers need not know
  about areas, and zoom 0 checks that each area describes its own parts
  and features. An agent reads the root and the areas its change touches.
  Rejected: one ever-growing `spore.md`, which every agent reads in full
  before every change; splitting by layer, which every feature crosses;
  an area `spore.yaml` for Rails, which has no shape there to declare.
- **Dependencies are intent, listed in `spore.md`.** Every library the app
  depends on directly is named under *Dependencies*, with why it is there,
  and a Rails app's list is checked against its `Gemfile`, both ways. A
  dedicated section, not a mention anywhere, so the check can run both
  ways and a name in passing prose cannot count; it splits by area with
  the rest of `spore.md`. Rejected: a `dependencies` list in `spore.yaml`,
  a copy of the `Gemfile` with no reasons; leaving gems to review of the
  `Gemfile` diff, which lets one arrive by accident.
- **Agents say *part*.** The agent files and the shared reference are
  written once for every language; a part is a package in Go and a model
  in Rails, and the language's reference part lists what to fill in at
  each zoom level. Rejected: Go wording with "in Rails, instead" branches
  and a note to read *model* for *package*, which grows a branch in every
  file with each language.
- **"Spore" names the whole spec; the files are `spore.md` and
  `spore.yaml`.** Rejected: calling the intent file `architecture.md`,
  because "architecture" was already used to mean the shape, and readers
  could not tell which was meant.
- **Agents stay tool-neutral, found through the project's agent file.**
  Rejected: shipping them as one tool's subagents, which would tie the
  method to that tool.
- **The agent file gets one sentence, and the project places it.** `init`
  prints the sentence that points agents to `.sporecaster/README.md`, where
  everything else lives, and never writes an agent file. Rejected: writing
  a full `AGENTS.md`, which clashes with the project's own content and
  cannot be updated; and appending a marked block automatically, which
  edits a file the project owns, and may edit the wrong one — tools read
  `AGENTS.md`, `CLAUDE.md` or others.
- **This repo is set up by `init` like any other project.** Its
  `.sporecaster/` is generated from `assets/` and committed, and a test
  fails when they differ. Rejected: pointing this repo's agents at
  `assets/` directly, which would stop it testing what users get.
- **Project files and sporecaster files are kept apart.** The project's
  files are never overwritten; `.sporecaster/` is replaced by
  `init --update`. Rejected: writing everything into the project root,
  where shipped guidance could never be updated without clobbering the
  user's edits.
- **Entry packages are packages.** A program's main package is declared
  under `packages` with `kind: entry`, like every other package, and a
  module may have several — one per program it builds — or, for a library,
  none. An entry package is exactly a Go `main` package. A cli channel names
  the package that dispatches its commands unless there is exactly one
  entry package. Rejected: a `core` section of its own, which duplicated the
  package model and allowed one main package, so a module with a second
  command could not pass verify; accepting `core:` as an alias, two
  spellings of one fact; and a migrate command, permanent surface for a
  one-line edit the loader can describe.
- **The entry package dispatches; packages do the work.** Init's file handling —
  the one place sporecaster writes and deletes a user's files — lives in
  `scaffold`, where tests can exercise it on a temporary directory.
  Rejected: keeping it in `main`, where nothing could test it.
- **Each piece of guidance has one home.** Rules every agent needs live in
  `README.md`, reasons in `method.md`, formats in `reference.md`; agent
  files add only what their role needs. Tests hold the reference to the
  model. Rejected: restating the rules in every agent file, which left five
  copies of the one-home rule to drift apart — the drift the spore exists
  to prevent, in its own guidance.
- **Templates leave placeholders verify can see.** Rejected: plain
  example text, which passed zoom 0 untouched, so neither verify nor the
  architect could tell a spore nobody had written from a real one.
- **Check failures are data, not errors.** A failing check is a `Result`
  with `OK: false`; errors are reserved for setup failures. This lets one
  run report every problem instead of stopping at the first.
- **The loader knows each language's dialect.** A section of `spore.yaml`
  that the language's checker does not check is rejected at load, with
  directions to where that fact goes instead — so Rails spores declare no
  packages. Rejected:
  accepting every section for every language, which let verify pass over
  facts nothing compared with the code.
- **A malformed spore is an error, not a failed check.** Unknown fields
  and names that resolve to nothing are rejected by the loader, all at
  once, before any checker runs, so a checker can trust every name it is
  given. Rejected: ignoring unknown fields, which let a misspelt key
  (`stoped_by`) switch a check off without a word; and reporting them as
  check results, which left every checker to cope with names that point
  nowhere.
- **The intent checks always run, and are one-directional.** `spore.md` is
  half of every spore, so its name is fixed and a project without it fails
  zoom 0. Every package must appear in `spore.md`, but not the reverse,
  because intent-only components and features are how a mixed project
  records the parts `spore.yaml` does not cover. Rejected: an opt-in
  `intent` field, which let one commented-out line switch zoom 0 off
  silently — verify then called an unwritten template verified — and gave
  the file name a second, configurable home that nothing else honoured;
  and running zoom 0 only when `spore.md` exists, which moves the same
  silent skip to deleting a file.
- **A conversion writes both halves in step, starting from intent.** The
  convert agent drafts `spore.md` first and names each package and command
  there in the pass that declares it in `spore.yaml`, so zoom 0 never fails
  for anything the agent could have written — at most for the intent
  questions waiting on the user. Rejected: mapping `spore.yaml` first and writing `spore.md`
  last, which needed zoom 0 switched off, contradicted fixing the lowest
  level first, and produced shape changes with no intent change; and a
  `--zoom` flag for verify, new surface that becomes an opt-out when a
  partial run passes.
- **The spore declares every package the code has.** Verify fails for a
  Go package `spore.yaml` does not name, even one nothing imports.
  Rejected: checking only the packages the spore declares, which let an
  agent add a package, import it, and keep verify green — the drift
  sporecaster exists to catch.
- **`terminates_at` covers the standard library's ways to end the
  process, not panics.** Each is found by type, like every call verify
  checks, and matched by its full name, so a flag set that returns its
  errors is not mistaken for `flag.Parse`. Rejected: `os.Exit` alone,
  which let `log.Fatal` pass while the spore promised otherwise; a call
  graph through the dependencies, which flagged most of this repo's
  packages through `fmt.Errorf` and could not be suppressed; a list of
  calls in `spore.yaml`, which configures the checker rather than
  describing the app; and counting panics, which callers can recover and
  Must functions use for bugs.
- **Contracts are compared as source; relations are decided by type.**
  Signatures, fields and types are compared as the Go source `spore.yaml`
  writes them, without parameter names, which are not part of a contract.
  Whether a type implements an interface, which function a call reaches,
  and which channel a statement uses are answered by the type checker.
  Rejected: comparing rendered syntax, which made a renamed parameter a
  contract change and rendered every generic type as `?`; and requiring
  `var _ I = T{}` for `implements`, which forces an import the dependency
  graph may forbid — this repo's own checkers could not use it.
- **Each checker describes its own levels.** The report's heading for a
  zoom level comes from the checker that ran there, so it says what was
  checked in the project's language. Rejected: describing the levels in
  `verify`, which printed Go's checks under every language.
- **`inspect` listens on loopback only, and answers only requests
  addressed to it.** The page shows a project's whole structure. It
  listens on the address `127.0.0.1`, not the name `localhost`, so the
  address it prints is the one it bound. Rejected: listening on every
  interface, which published the structure to anyone on the network; and
  listening on loopback alone, which still let a DNS-rebound web page
  read it through the browser.
- **A checker fails for what it does not check yet; it does not pass.** A
  checker with no checks — Rails's, until its first slice — would otherwise
  report success for code nobody looked at; and a section no checker reads
  is rejected at load, for the same reason.
- **One shared type package.** `spore` holds every shared type so that
  `loader`, `verify` and the checkers depend on it and not on each other.
