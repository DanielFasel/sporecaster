# spore.yaml reference: Go

This file explains standard Go project structure and maps each concept to its
representation in `spore.yaml`. Read `.sporecaster/README.md` first.

`spore.yaml` is read strictly: a field this file does not describe is an
error, and every package name a field refers to — `imports`, `parent`,
`started_by`, `owned_by`, a flow step's `package` and the rest — must be
declared under `core` or `packages`. Verify lists every such problem and
runs no checks until they are fixed.

---

## Standard Go project structure

A Go project is organised around a **module** — declared in `go.mod` at the
project root. The module path (e.g. `github.com/acme/myapp`) is the import
prefix for every package in the project.

Packages are directories containing `.go` files. All files in a directory
share the same `package` declaration.

**Conventional layout for applications:**

```
go.mod
cmd/
  myapp/
    main.go         ← entry point, package main
internal/
  loader/
    loader.go       ← internal package, package loader
  verify/
    verify.go
    golang/
      checker.go    ← sub-package, package golang
```

- `cmd/<name>/` holds the binary's main package. By convention, and by
  `terminates_at: main` in `spore.yaml`, only it calls `os.Exit`.
- `internal/` makes packages importable only within this module.
- Sub-packages are nested directories. `verify/golang` is a separate package
  from `verify`; they share a name prefix but have no automatic relationship.

---

## How spore.yaml captures Go structure

Verify loads the module the way `go build` does — it needs the `go` command
— so a package is what the build system sees: files a build tag excludes do
not count, and a package must type-check. `core` is optional: a library has
none.

### Module and layout

```yaml
language: golang
go_layout: internal   # packages resolve to internal/<name> by default
```

`go_layout: internal` tells the checker to resolve package paths as
`internal/<name>`. Override for individual packages with `go_path`.

### Entry point (`core`)

```yaml
core:
  name: myapp
  go_path: cmd/myapp    # path relative to project root
  go_package: main      # expected package declaration in all .go files
  imports:
    - loader
    - verify
  exports: []           # main rarely exports; leave empty
```

### Packages

```yaml
packages:
  - name: loader         # resolves to internal/loader with go_layout: internal
    kind: internal
    description: Reads and parses the spec file
    files:
      - name: loader.go
        role: YAML parsing and validation
    imports:
      - spore             # internal packages only; not stdlib or third-party
    exports:
      - name: Load
        kind: func
        signature: "(path string) (*spore.Spore, error)"
```

- `kind: internal` — a private library package
- `kind: shared` — data-contract package; few or no imports, exports mainly types
- `kind: entry` — reserved for the core entry point

`imports` lists internal packages this package imports. The checker verifies the
import graph in both directions — declared but not imported is a failure, and
imported but not declared is a failure.

**Every package in the module is declared**, under `core` or `packages`. A
package that exists only in the code fails zoom 1, and any import of it fails
zoom 2 at the importer: a package added without a decision is the most
common way code outgrows its spore. Directories holding only tests do not
count, nor do `testdata`, `vendor` and nested modules, which the go command
leaves out. A package with nothing to declare yet still gets an entry — a
name, a `kind` and a one-line `description`.

### Non-internal packages

If a package lives outside `internal/`, declare its exact location with `go_path`:

```yaml
- name: assets
  go_path: assets       # resolves to <root>/assets, not internal/assets
```

### Exports

Every exported symbol — capitalised in Go — can be declared under `exports`:

```yaml
exports:
  - name: Load
    kind: func
    description: Reads and parses a spore.yaml file.
    signature: "(path string) (*spore.Spore, error)"

  - name: Spore
    kind: struct
    fields:
      - { name: App,      type: string }
      - { name: Language, type: string }

  - name: Checker
    kind: interface
    methods:
      - { name: Run, signature: "(s *spore.Spore, root string) []Result" }

  - name: ErrNotFound
    kind: var             # sentinel errors: no type field needed
                          # use type field for non-error vars, e.g. type: "[]byte"

  - name: DefaultTimeout
    kind: const
    type: "time.Duration"
```

Supported kinds: `func`, `struct`, `interface`, `var`, `const`, and `type`
for any other named type (`type Op string`, `type Handler func()`) and for
aliases.

The checker verifies names and kinds in both directions: once a package
declares `exports`, a symbol in code but absent from `spore.yaml` is a
failure, and vice versa. The same holds inside a declaration — once a struct
lists `fields` or a type lists `methods`, the lists must be complete.

**Signatures and types are written as Go source**, the way the package's own
code would write them: its own types bare (`Operation`), other packages' by
package name (`*spore.Spore`, `http.Handler`). Parameter names are optional
and never compared, nor is how parameters are grouped: `(a, b float64)`,
`(x float64, y float64)` and `(float64, float64)` are the same signature. A
generic function writes its type parameters first:
`"[K comparable](m map[K]int) []K"`.

**Struct fields** include embedded ones, under the embedded type's name
(`{ name: Time, type: time.Time }`).

**Methods** can be declared on a struct or any other named type, with value
or pointer receivers, the same way as on an interface:

```yaml
- name: Add
  kind: struct
  methods:
    - { name: Symbol, signature: "() string" }
    - { name: Apply,  signature: "(a, b float64) (float64, error)" }
```

For an interface, `methods` lists the methods it declares itself; an
embedded interface is not listed.

**`var` and `const` types** compare against the type the source writes, or,
where it writes none, the one the compiler infers: `const MaxDepth = 32` is
an `int`.

To declare that a type satisfies an interface, add `implements`:

```yaml
- name: Checker
  kind: struct
  implements:
    - verify.Checker    # a package of this spore, by its name
    - fmt.Stringer      # or any import path: io, encoding/json, …
```

The type checker decides — the type, or a pointer to it, must have every
method of the interface. No `var _ verify.Checker = Checker{}` line is
needed, so the package does not have to import the interface's package. A
bare name (`error`, or an interface in the same package) works too.

### Error handling

```yaml
error_handling:
  terminates_at: main       # only this package may call os.Exit
  sentinels_are_exported: true
  strategy: >
    All packages return errors to callers, wrapping with %w.
    main converts errors to stderr + exit code 1.
```

The checker enforces `terminates_at` — no package but the one it names uses
`os.Exit`, under any import name — and `sentinels_are_exported`: any
package-level var initialised by `errors.New` or `fmt.Errorf` must be
exported. `terminates_at` names a package by its name in `spore.yaml` or by
its Go package name, so `main` names the core.

## Goroutines

Long-running goroutines with non-trivial lifecycles are declared at the
top level under `goroutines`. `started_by` and `stopped_by` name the package
responsible for each:

```yaml
goroutines:
  - name: writeLoop       # the function or method the go statement starts
    started_by: history   # package with `go writeLoop(…)` or `go x.writeLoop()`
    stopped_by: calc      # package that signals it to stop
```

Only declare goroutines that cross a package boundary, run for a meaningful
duration, or have a subtle shutdown condition. Ad-hoc `go func()` calls for
quick parallel work don't need to be listed. A declared goroutine runs a
named function, so it can be found.

The checker verifies that the `started_by` package has a `go` statement
starting the function or method `name`, and that the `stopped_by` package
can signal a stop: it closes a channel or calls a context's cancel
function. Which goroutine the signal reaches is beyond a static check.

---

## Internal channels

Go channels that cross package boundaries are declared under
`internal_channels`. Channels used only within a single function do not need
to be declared. Exactly one package owns and closes each channel — this
prevents double-close panics:

```yaml
internal_channels:
  - name: entries
    type: "chan Entry"    # element type as the owner's source writes it
    owned_by: history     # makes the channel
    senders: [calc]       # send on it
    receivers: [history]  # receive from it
    closed_by: calc       # closes it — exactly one package
```

Every check is tied to the element type: `owned_by` must `make` a channel of
that element type, each sender must send on one, each receiver must receive
from one — with `<-`, in a `select`, or with `range` — and `closed_by` must
close one. Direction does not matter: a `chan<- Entry` parameter is the
same channel. Write the element type as the owner's code does (`Entry` for
a type the owner declares, `expr.Value` for one from package `expr`).

---

## External channels

How the app communicates with the outside world. Declared under
`external_channels`. Common types: `cli`, `http`, `websocket`, `grpc`,
`file`, `stdin_stdout`, `message_queue`:

```yaml
external_channels:
  - name: cli
    type: cli
    description: User-facing command-line interface
    commands:
      - name: verify
        usage: "myapp verify [path]"
        description: Run checks against the spec at the given path
      - name: init
        usage: "myapp init --new|--existing --language <lang>"
        description: Scaffold or convert a project

  - name: api
    type: http
    routes:
      - method: GET
        path: /api/spore
        handler: visualizer/server
```

The checker verifies that each CLI command named here has a `case` in a
switch statement in the core package — a string literal (`case "verify":`)
or a string constant (`case cmdVerify:`).

When `intent` is set, every command and route also carries
`feature: <id>`, naming the feature in `spore.md` that it serves.
Zoom 0 fails for any entry point without one.

---

## The intent half (`intent`)

```yaml
intent: spore.md   # path relative to the project root
```

Names the intent half of the spore. When set, verify reports zoom 0, which
checks that `spore.md` and `spore.yaml` link up; when omitted, zoom 0 is
skipped. What it checks, and how to write `spore.md`, is in
`.sporecaster/method.md` ("Writing spore.md"). It is the same for every
language.

## Flows (`flows`)

The checkable half of a feature's flow. The behaviour lives under the
feature in `spore.md`:

```yaml
flows:
  - name: verify-project
    feature: verify-project      # required when intent is set
    trigger: "myapp verify [path]"
    steps:                       # optional: omit when the sequence proves nothing
      - package: my-app
        action: parse path argument
      - package: loader
        action: read and parse spec file
    outcome: exits 0 if all checks pass, exits 1 on any failure
```

Keep `action` lines to what crosses the package boundary. Edge cases and
user-visible detail belong in the document.

---

## What spore.yaml deliberately does not capture

- **Function bodies** — implementation is the code's job, not the spore's.
- **Unexported helpers** — private functions, internal variables, unexported types.
- **Exact error messages** — wording belongs in the code.
- **Third-party dependencies** — only internal package relationships are declared.
- **Test files** — test coverage is a planned future zoom level.
- **Intent and behaviour** — why a package exists, what a feature does for
  the user, edge cases and decisions belong in `spore.md`.

The test for everything else is the one in `.sporecaster/method.md`: if a reviewer
would notice the detail changing silently between two regenerations, it belongs
in the spore; if not, it belongs in the code.
