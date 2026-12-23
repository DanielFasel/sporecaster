# verification

## Intent

Tells a developer, or an agent after each change, whether the code still
matches the spore — and where it does not, level by level, shallowest
first.

**Non-goals.** It does not check behaviour, which is what tests are for,
and it fixes nothing: it reports.

## Components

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
- `verify/featuretest` ties each feature to the tests that check it: a
  test names its feature in a `feature:` comment, and both checkers call it
  at zoom 2 with their language's test files and comment marker.
- `verify/golang` checks Go code against `spore.yaml`, by zoom level:
  skeleton (1), connections (2), contracts (3). It loads the module once,
  through the `go` command and with type information, so it checks what
  `go build` sees: build tags count, calls are resolved by type, and
  channels are matched by their element type.
- `verify/rails` checks a Rails app. It boots the app through
  `bin/rails runner` in the test environment to ask Rails what it draws
  and defines, reads `db/schema.rb` as a file, and links what the app
  records about itself to `spore.md`, through `verify/intent`: the models
  and the classes in the app's own `app/` directories to *Components*, the
  routes — those it registers inside engines too — to the features that
  serve them. It also
  checks what Rails leaves until a request fails: tables without a model,
  invalid associations, routes to missing actions.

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
- Given a feature no test names in a `feature:` comment — `//` in Go's
  `_test.go` files, `#` in Rails' `test/**/*_test.rb` and
  `spec/**/*_spec.rb` — zoom 2 fails naming the feature; given a test that
  names a feature `spore.md` does not have, zoom 2 fails naming the file
  and line. Tests under `testdata`, `vendor` and hidden directories are
  not read.
- Given a Rails class in a directory under `app/` that Rails does not make
  — `app/services` and the like, concerns aside — zoom 1 fails unless
  *Components* names it or a namespace it is in.
- Given a route a Rails app registers inside an engine it mounts, to a
  controller of its own, zoom 2 requires a feature to serve it by its
  `controller#action`, and checks that the action exists.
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
- Given a feature with a `**Superseded by**` line, zoom 0 fails unless the
  line names, in backticks, a declared feature — in any file of the spore
  — that is not the feature itself and is not superseded too.
- Given a file marked as a seed, verify does not fail on its
  placeholders. It lists them as open questions and exits 0.
- The last line of a run counts them: `spore verified: all checks passed,
  3 left open (listed above)`.
- A file is a seed when `Status: **seed**` stands under its title. A seed
  root also covers the placeholder in the app's `description`.
- Given a seed with no placeholder left, zoom 0 fails. The file is
  finished, and the Status line must go.
- Given a status other than seed, zoom 0 fails and names the line.
- A seed excuses only its own placeholders. Another file's still fail.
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

## Dependencies

- `golang.org/x/tools` — loads the checked module with type information
  (`go/packages`), so the Go checks see what `go build` sees.

## Decisions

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
- **A checker fails for what it does not check yet; it does not pass.** A
  checker with no checks — Rails's, until its first slice — would otherwise
  report success for code nobody looked at; and a section no checker reads
  is rejected at load, for the same reason.
