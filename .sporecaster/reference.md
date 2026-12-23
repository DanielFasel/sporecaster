# Reference

The format of both halves of the spore, and what `sporecaster verify` checks
in each: first what every language shares, then the part for this
project's language. `README.md` gives the rules and the words; `method.md` gives the
reasons.

The examples follow one small app throughout: `calc`, a command-line
calculator whose first loop is typing `calc eval "1 + 1"` and seeing `2`.

---

## spore.md

Written for the person who designs and maintains the app, whose
knowledge of code can vary; it should read top to bottom in one sitting. *Writing spore.md* in
`README.md` gives the rules. Five sections, in this order:

1. **`## Intent`** — what the app is for, who uses it, and what it
   deliberately does not do: its **Non-goals**.
2. **`## Components`** — the main parts and how they fit, as prose. Name
   every part in `backticks`. Describe the parts
   `spore.yaml` does not cover too, and say which those are.
3. **`## Features`** — one heading per feature, `### <id>: <Title>`. Under
   it: a short description, the **Flow** — the trigger, then what the user
   sees — and **Acceptance criteria** written from the outside: given,
   when, then.
4. **`## Dependencies`** — every library the app depends on directly, its
   name in `backticks`, with why it is there; libraries that share a
   reason share a line. Backticks in this section are for library names
   only. Where the language's part says so, verify checks the list against
   the package manager's, both ways. What the app needs from outside that
   package manager — a script's packages in another language, a system
   tool — is listed too, in plain words without backticks: it is part of
   the intent, but nothing checks it.
5. **`## Decisions`** — one entry per real choice: what was decided, why,
   what was rejected, and who decided it, when — and where it was argued,
   if anywhere: an issue, a pull request, a conversation. An entry written
   before this rule gets its attribution when it is next edited.

A heading may say more than its first word: `## Features and flows` is the
features section.

**`## Terminology`**, between Intent and Components, is optional: add it
when the domain's words are overloaded — an *order* that is a purchase in
one place and a sort in another, a *trip* that the users and the code
count differently. One entry per word: what it means here, and what it
does not. Read it first; every other section uses the words as it defines
them. In a split spore, words every area uses are defined in the root, and
an area defines only its own.

```markdown
## Features

### evaluate: Evaluate an expression

Prints the value of an arithmetic expression given on the command line.

**Flow.** `calc eval "1 + 1"` prints `2`. Input that is not an expression
prints what is wrong with it.

**Acceptance criteria.**
- Given `calc eval "1 + 1"`, it prints `2` and exits 0.
- Given `calc eval "1 +"`, it prints a syntax error to stderr and exits 1.
```

**Guardrails.** Acceptance criteria say what a feature does; a
`**Guardrails.**` paragraph under it, when it has any, says what no later
change may break — the invariants a refactor, a port or an optimisation
must keep. Each states its tolerance explicitly rather than an absolute the
design cannot meet, and where it compares two things — two outputs, a
cache and its source, a port and the original — it names the one that is
authoritative, so a deliberate improvement is not read as a defect. A
guardrail that spans the whole app, or a whole area, goes under its
*Intent*, beside the Non-goals.

```markdown
**Guardrails.**
- Results agree with Go's `math/big` to within one unit in the last place;
  `math/big` is authoritative.
- `eval` never reads the network or the filesystem.
```

A guardrail is tested like an acceptance criterion, by a test that names
the feature; one no test can check is still written down, for review.

**Constants.** A number or limit chosen in the code — a timeout, a
threshold, a batch size — is listed in a `**Constants.**` paragraph under
the feature whose behaviour depends on it, or under *Components* beside
the part that owns it, once a reader could mistake how safe it is to
change. Group them by that, never by where they are defined:

- **Load-bearing** — what a user sees or another system relies on rests
  on it: name, value and unit, and what rests on it. A change to it is a
  change to the spore.
- **Incidental** — chosen for convenience: name, and why another value
  would do. The value is the code's.
- **Unvalidated** — nobody knows why it has this value, or it was never
  measured: name, value, and what would settle it. Saying so is a finding,
  not a failure to fill the paragraph.

```markdown
**Constants.**
- Load-bearing: `maxDepth`, 64 levels — deeper input is a syntax error,
  and scripts that generate expressions rely on the limit.
- Incidental: `readBuffer` — any size that holds one line would do.
- Unvalidated: `evalTimeout`, 2 s — never measured; timing the slowest
  expression in the test suite would settle it.
```

**Superseded features.** A feature being replaced stays, still describing
what the code does, until its replacement lands; a line under its heading
names the replacement and says why:

```markdown
### evaluate: Evaluate an expression

**Superseded by** `evaluate-exact` — results in exact rationals, not floats.
```

Zoom 0 checks that the line names, in backticks, a declared feature that
is not this one and is not superseded itself. When the replacement lands,
the old feature goes, with its entry points' `feature:` links and its
tests' `feature:` comments.

**Feature ids** are lower-case kebab-case and unique in the file.
`spore.yaml` and the tests refer to a feature by its id, so renaming a title
is free, and renaming an id is a change to the spore: every `feature:` and
every test that names it changes with it.

**Tests name their features.** Each feature is checked by the project's
own tests, and each test says which feature it checks in a comment at the
start of a line: `// feature: evaluate` in Go, `# feature: lend-book` in
Ruby. One comment may name several features, separated by commas, and go
on to say what the test checks:
`// feature: evaluate, history — results are recorded`. Verify checks this
both ways at zoom 2: every feature has a test that names it, and every
feature a test names is in `spore.md`. The acceptance criteria say what to
test; the tests are where it is tested, and `spore.md` does not repeat
them.

**Placeholders.** Text in double braces — `{{like this}}` — is something the
template left to fill in. Verify fails while one is left outside code,
except in a seed.

**Seeds.** A file still being written — a spore drafted from existing
code, an area whose intent is not settled yet — says so on a line between
its title and its first section, followed by where its content came from:

```markdown
# library

Status: **seed** — drafted from the code on 2026-12-23; Intent waits on the owner.
```

A seed's placeholders are its open questions: verify lists them under the
placeholder check and passes. The status is decided by the placeholders,
not by memory: a seed with none left is complete, and verify fails until
the line is removed. Seed is the only status; a complete file has no
Status line. Seeds are per file — in a split spore one area may be a seed
while the rest are complete — and a seed root covers the app's
`description` in `spore.yaml` too. Only placeholders are excused: every
other check runs on a seed as on any file.

**What zoom 0 checks.** It always runs, since a spore is both halves:

- `spore.md` exists in the project root — a spore without it fails;
- the Intent, Components and Features sections exist;
- feature headings read `### <id>: <Title>`, ids are well-formed and
  unique, and there is at least one feature;
- every part `spore.yaml` declares is named in backticks under
  Components;
- every command and flow in `spore.yaml` names, with `feature:`, a
  feature declared here;
- every **Superseded by** line names a declared feature, not its own,
  that is not superseded too;
- no placeholder is left, here or in the app's `description`, outside a
  seed; a seed has at least one, and no other status is declared.

Zoom 2 adds the link to the tests above. The reverse is not required: a
component or a feature may exist only here,
which is how the parts `spore.yaml` does not cover are recorded. Text inside
HTML comments and fenced code blocks is ignored. A language whose framework
records its own shape links that record to this file at deeper levels
instead — its part below says how.

---

## Areas: a spore split in parts

When `spore.md` no longer reads in one sitting, split it by area of the
product: one pair per area, beside the root pair, so an agent working in
one area reads the root and that area, not the whole spec.

```
spore.md             the app's Intent, Components shared by all areas,
spore.yaml           ## Areas, features that span areas, app-wide
spore/lending.md     Dependencies and Decisions
spore/lending.yaml   one area: its own Intent (purpose, boundaries,
spore/catalogue.md   non-goals), Components, Features, Dependencies and
                     Decisions
```

- The root's **`## Areas`** lists each area as an item that starts with
  its name in backticks, then says what it covers:
  `` - `lending` — who has which book. `` An area's name is lower-case kebab-case,
  and its files are `spore/<area>.md` and, where the language declares
  shape in `spore.yaml`, `spore/<area>.yaml`.
- Once split, the root needs Intent, Components and Areas; its Features
  section holds only the features that span areas, and may be left out.
  Each area needs Intent, Components and Features.
- Each part is described under *Components* of the file that declares it:
  a package in `spore/lending.yaml` is named in `spore/lending.md`.
- An entry point serves a feature of its own area, or a root feature.
  A feature whose entry points belong to several areas lives in the root.
- Feature ids are unique across all the files, and a library is listed
  under *Dependencies* in one file only: the root for one the whole app
  uses, an area for one only it needs.

Zoom 0 checks all of these: the areas listed are exactly the area files,
every `spore/<area>.yaml` has its `spore/<area>.md`, and each rule above.
Verify reads the files as one spore; the language part says what an area's
`spore.yaml` may hold.

---

## spore.yaml

Read strictly: a field this reference does not describe is an error, a
section the project's language does not check yet is rejected with
directions to where that fact goes instead, and every name a field gives
for another part of the spore must be declared there. Verify lists every
such problem, and runs no checks until they are fixed. Which sections a
language has, and how its names are spelled, is in its part below.

### The app

```yaml
app: calc
description: Evaluates arithmetic expressions from the command line.
language: golang      # selects the checker, and this reference's language part
```

`app` and `language` are required. `description` is one line; why the app
exists belongs in `spore.md`.

### What spore.yaml does not capture

- **Function bodies, unexported helpers, local names** — the code's job.
- **Exact error messages** — the wording belongs in the code.
- **Third-party dependencies** — `go.mod` or the `Gemfile` is their
  record, and why each is there goes under *Dependencies* in `spore.md`.
- **Tests** — linking features to tests is a planned check.
- **Intent and behaviour** — why a part exists, what a feature does for
  its user, edge cases and decisions belong in `spore.md`.

---

## Go

How `spore.yaml` maps onto a Go module, and what verify checks for each
field. Verify loads the module the way `go build` does, so it needs the `go`
command: a package is what the build system sees — files a build tag
excludes do not count — and a package must type-check.

The **parts** of a Go spore are its packages.

### By zoom level

| Level | Fill in | Verify checks |
|---|---|---|
| 1 skeleton | every package: `name`, `kind`, `description`, the `files` worth naming | each package exists, type-checks and has its declared name; the module has no package the spore lacks |
| 2 connections | `imports`; `external_channels` with their commands and `feature:`; `error_handling`; `goroutines` and `internal_channels` that cross a package boundary; shared types in a `shared` package; `flows` | the import graph both ways, command dispatch, process exits, exported sentinels, goroutines and channels; every feature named by a test's `// feature:` comment, both ways |
| 3 contracts | each package's `exports`, one package at a time | exported names, kinds, signatures, fields, methods, `implements` |

### Areas

An area's `spore/<area>.yaml` holds the area's `packages`, `goroutines`,
`internal_channels` and `flows`, and its channels; the app's `app`,
`description`, `language`, `go_layout` and `error_handling` stay in the
root. A command line that spans areas is declared once, with its `type`,
and each area adds its own commands by repeating only the channel's name:

```yaml
external_channels:
  - name: cli                    # declared in the root spore.yaml
    commands:
      - name: lend
        usage: library lend <book> <member>
        feature: lend-book       # a feature of this area, or of the root
```

### Bringing an existing module in

- `kind: entry` for each main package; `kind: shared` for data contracts
  (few imports, mainly types); `kind: internal` for everything else.
- `imports` lists this module's packages only — not the standard library,
  not third-party modules.
- Add `handled_by` to a cli channel where this reference requires it, or
  where the `switch` that dispatches its commands lives outside the entry
  package.
- If a package other than the entry packages ends the process, leave
  `terminates_at` out and record each place as an open question in
  `progress.md`: giving the exits one home changes code, which comes after
  the conversion.
- Only the public API goes under `exports`; unexported helpers stay out.
- Add a `// feature: <id>` comment to the tests that check each feature.
  A feature no test checks is an open question in `progress.md`: say so,
  rather than tagging a test that does not check it. Tests under
  `testdata` are fixtures' own, and are not read.

### Packages

Every part of the app's code is a package under `packages`, including the
ones a program starts in. Each has a `name` — the name every other field
uses for it — a `kind`, a one-line `description`, the source `files` worth
naming with their `role`, and the packages it `imports`:

```yaml
packages:
  - name: calc
    kind: entry
    description: The main package; dispatches commands.
    files:
      - name: main.go
        role: Command dispatch
    imports: [parse, eval]
  - name: parse
    kind: internal
    description: Turns typed text into an expression.
    imports: [expr]
  - name: expr
    kind: shared
    description: The parsed form of an expression.
    imports: []
```

- `kind: entry` — an entry package: one a program starts in (see the
  README's words).
- `kind: internal` — a package used within the app.
- `kind: shared` — a data contract: few or no imports, exports mainly types.

`imports` lists packages of this spore only — never the standard library or
a third-party module — and is checked in both directions: declared but not
imported fails, and imported but not declared fails. Every name a field
gives for a package — `imports`, `parent`, `handled_by`, `started_by`,
`owned_by`, a flow step's `package` and the rest — must be declared under
`packages`, except `error_handling.terminates_at`, described below.

A package with nothing to declare yet still gets an entry: a name, a kind
and a description. That is how the skeleton admits the whole program before
the first loop fills it in.

### Where packages live

A module is declared in `go.mod`; its path (`example.com/calc`) begins every
import path in it. A package is a directory of `.go` files sharing one
`package` clause. `ops/add` is a package of its own, not part of `ops`.

```
go.mod
cmd/calc/main.go         an entry package: package main
internal/parse/parse.go  package parse
internal/ops/ops.go      package ops
internal/ops/add/add.go  package add, declared as ops/add
web/web.go               outside internal/: declared with go_path
```

```yaml
go_layout: internal       # packages other than entries resolve to internal/<name>
packages:
  - name: calc
    kind: entry           # package main, in cmd/calc unless go_path says otherwise
  - name: ops/add         # internal/ops/add; its package clause is `package add`
    parent: ops           # optional: groups it under ops
  - name: web
    go_path: web          # any directory, relative to the module root
```

A package's name is its directory under `internal/` — or under the module
root, without `go_layout` — and the last element of the name is its Go
package name. An **entry package** is a Go `main` package, in
`cmd/<name>` by default.

**Every package in the module is declared.** A package that exists only in
the code fails zoom 1, and every import of it fails zoom 2 at the importer:
a package added without a decision is the most common way code outgrows its
spore. A `main` package is declared with `kind: entry`, and an entry
package must be `package main`. Directories holding only tests do not count, nor do `testdata`,
`vendor` and nested modules, which the go command leaves out.

### Exports

What a package offers the others: its public contract. Each export has a
`name`, a `kind`, and, depending on the kind, a `signature`, `fields`,
`methods`, a `type` or `implements`.

Kinds: `func`, `struct`, `interface`, `var`, `const`, and `type` for any
other named type (`type Op string`) and for aliases. Once a package lists
`exports`, the list is complete in both directions: an exported symbol
missing from it fails, and so does a declared one missing from the code.
The same holds inside a declaration — once a struct lists `fields`, or a
type lists `methods`, the list is complete.

```yaml
packages:
  - name: ops
    kind: internal
    exports:
      - name: Operation
        kind: interface
        methods:
          - { name: Symbol, signature: "() string" }
          - { name: Apply,  signature: "(a, b float64) (float64, error)" }
      - name: Lookup
        kind: func
        signature: "(symbol string) (Operation, error)"
      - name: ErrUnknown
        kind: var
  - name: ops/add
    kind: internal
    imports: [ops]
    exports:
      - name: Add
        kind: struct
        methods:
          - { name: Symbol, signature: "() string" }
          - { name: Apply,  signature: "(a, b float64) (float64, error)" }
        implements: [ops.Operation]
  - name: history
    kind: internal
    exports:
      - name: Entry
        kind: struct
        fields:
          - { name: Input,  type: string }
          - { name: Result, type: float64 }
      - name: MaxEntries
        kind: const
        type: int
```

**Signatures and types are written as Go source**, the way the package's own
code writes them: its own types bare (`Operation`), other packages' by
package name (`*expr.Number`, `http.Handler`). Parameter names are optional
and never compared, and neither is grouping: `(a, b float64)`,
`(x float64, y float64)` and `(float64, float64)` are one signature. A
generic function writes its type parameters first:
`"[K comparable](m map[K]int) []K"`.

- **Fields** include embedded ones, under the embedded type's name:
  `{ name: Time, type: time.Time }`.
- **Methods** can be declared on a struct or any other named type, with a
  value or a pointer receiver, as well as on an interface. For an
  interface, `methods` lists what it declares itself, not what it embeds.
- **`var` and `const` types** are compared with the type the source writes,
  or, where it writes none, the one the compiler infers: `const MaxEntries =
  100` is an `int`. A sentinel error needs no `type`.
- **`implements`** is decided by the type checker: the type, or a pointer to
  it, must have every method of the interface. Name the interface as
  `pkg.Name` for a package of this spore, as `import/path.Name` for any
  other (`fmt.Stringer`, `encoding/json.Marshaler`), or bare for one in the
  same package and for `error`. No `var _ I = T{}` line is needed, so the
  package does not have to import the interface's package.

### Error handling

```yaml
error_handling:
  terminates_at: main            # where the process may end: the entry packages
  sentinels_are_exported: true   # errors callers compare against are public
  strategy: Packages return wrapped errors; main prints them and exits 1.
```

`strategy` is one line; the reasoning behind it belongs under Decisions in
`spore.md`.

- `terminates_at` names where the process may end: a package, by its name
  in `spore.yaml` or by its Go package name. `main` names every entry
  package — and in a library, which has none, it means that no package may
  end the process. Anywhere else, whatever name a package is imported
  under, verify fails for a use of `os.Exit`, `syscall.Exit`, `log.Fatal`,
  `log.Fatalf` or `log.Fatalln` — as functions, or as methods of a
  `*log.Logger` — for `flag.Parse` and `flag.CommandLine.Parse`, and for
  `flag.ExitOnError`, which makes a flag set end the process on a bad
  flag. A dispatcher outside `main` parses with `flag.ContinueOnError`
  and returns the error.
- A panic does not count: a caller can recover it, and it reports a bug
  rather than ending on an error. Verify does not look inside other
  modules, so a third-party logger's `Fatal` passes, and so does an exit
  handed in from another package as a function value or an interface, or
  an `ExitOnError` flag set made in `main` and parsed elsewhere.
- `sentinels_are_exported: true` requires every package-level var
  initialised by `errors.New` or `fmt.Errorf` to be exported, so callers
  can compare against it.

### External channels and commands

How the outside world reaches the app — its entry points — and how the app
reaches out. Common types: `cli`, `http`, `websocket`, `grpc`, `file`,
`stdin_stdout`, `message_queue`. Each channel has a `name`, a `type` and a
one-line `description`. A cli channel lists its `commands`, each naming,
with `feature:`, the feature it serves in `spore.md`. HTTP routes are not
part of `spore.yaml` yet: describe each under its feature in `spore.md`.

```yaml
external_channels:
  - name: cli
    type: cli
    description: The command line.
    handled_by: calc             # the package that dispatches its commands
    commands:
      - name: eval
        usage: calc eval <expression>
        description: Print the value of an expression.
        feature: evaluate        # a feature id from spore.md
```

A cli channel with commands needs `handled_by` unless the spore has
exactly one entry package, which then handles them; with no entry package,
or several, it is required. Every command needs a `case` in a `switch` in
that package: a string literal (`case "eval":`) or a string constant
(`case cmdEval:`).

### Flows

A flow is the checkable half of a feature's Flow: the trigger, the
outcome, the feature it belongs to, and — where the order proves
something, as in a pipeline — the packages that handle it, in `steps`. The
behaviour itself, what the user sees and the edge cases, lives under the
feature in `spore.md`.

```yaml
flows:
  - name: evaluate
    feature: evaluate            # a feature id from spore.md
    trigger: calc eval <expression>
    steps:                       # optional: leave out when the order proves nothing
      - package: calc
        action: read the expression from the arguments
      - package: parse
        action: parse it into an expr.Expr
      - package: eval
        action: compute its value
    outcome: prints the value and exits 0; exits 1 on any error
```

Keep `action` lines to what crosses the package boundary. Every step's
package must be declared; the order is not yet checked against the import
graph.

### Goroutines

```yaml
goroutines:
  - name: writeLoop       # the function or method the go statement starts
    started_by: history   # has `go writeLoop(…)` or `go h.writeLoop()`
    stopped_by: calc      # can signal it to stop
```

Declare only goroutines that cross a package boundary, run for a meaningful
time, or have a subtle shutdown; a quick `go func()` need not be listed. A
declared goroutine runs a named function, so verify can find the `go`
statement that starts it. The `stopped_by` package must be able to signal a
stop: close a channel or cancel a context. Which goroutine the signal
reaches is beyond a static check.

### Internal channels

Channels that cross a package boundary:

```yaml
internal_channels:
  - name: entries
    type: chan Entry      # the element type, as the owner's code writes it
    owned_by: history     # makes it
    senders: [calc]       # send on it
    receivers: [history]  # receive from it
    closed_by: calc       # closes it: exactly one package
```

Every check is tied to the element type: the owner must `make` a channel of
it, each sender send on one, each receiver receive from one — with `<-`, in
a `select`, or with `range` — and `closed_by` close one. Direction does not
matter: a `chan<- Entry` parameter is the same channel. A channel used
inside one function need not be declared.
