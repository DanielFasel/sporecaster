# Go + Spore Reference

This file explains standard Go project structure and maps each concept to its
representation in `spore.yaml`. Read it alongside `about_spore.md`.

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

- `cmd/<name>/` holds the binary entry point. Only this package may call `os.Exit`.
- `internal/` makes packages importable only within this module.
- Sub-packages are nested directories. `verify/golang` is a separate package
  from `verify`; they share a name prefix but have no automatic relationship.

---

## How spore.yaml captures Go structure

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

Supported kinds: `func`, `struct`, `interface`, `var`, `const`.

The checker verifies names, kinds, signatures, fields, and method signatures in
both directions. A symbol in code but absent from the spec is a failure, and
vice versa.

To document that a struct satisfies an interface, add an `implements` field:

```yaml
- name: Checker
  kind: struct
  implements:
    - verify.Checker    # documents the compile-time var _ verify.Checker = Checker{} assertion
```

### Error handling

```yaml
error_handling:
  terminates_at: main       # only this package may call os.Exit
  sentinels_are_exported: true
  strategy: >
    All packages return errors to callers, wrapping with %w.
    main converts errors to stderr + exit code 1.
```

The checker enforces `terminates_at` (no `os.Exit` outside that package) and
`sentinels_are_exported` (any `var Err... = errors.New(...)` must be exported).

### dispatches_to — runtime-only dependencies

Some packages call methods on an interface implemented by another package,
without importing it directly. The wiring happens in `main`. Use
`dispatches_to` to document this runtime relationship — the checker doesn't
enforce it, but it makes the architectural link visible in the spec:

```yaml
- name: verify
  kind: internal
  imports:
    - spore               # compile-time: verify imports spore directly
  dispatches_to:
    - verify/golang       # runtime-only: verify holds a Checker interface;
    - verify/rails        # main wires the concrete implementation. verify
                          # does NOT import these packages.
```

`imports` is enforced by the compiler and the checker. `dispatches_to` is
documentation only — it records an architectural link the compiler cannot see.

### flow — cross-package call sequences

When the collaboration between packages is non-obvious, add a `flow` block
to describe the sequence of calls at the package-boundary level. Omit for
trivial flow; include when a new contributor would struggle to trace the path
through the spec alone:

```yaml
- name: verify
  flow:
    - main reads the spec path from CLI args
    - main calls loader.Load to parse the spec
    - main selects the Checker for the declared language
    - main calls verify.Run with the Checker and parsed spec
    - verify.Run invokes Checker.Run and aggregates the results
```

Describe package-boundary steps only. Do not describe internal algorithms —
that belongs in the code.

---

## Goroutines

Long-running goroutines with non-trivial lifecycles are declared at the
top level under `goroutines`. `started_by` and `stopped_by` name the package
responsible for each:

```yaml
goroutines:
  - name: workerLoop
    started_by: worker    # package that calls go ...
    stopped_by: worker    # package that signals shutdown
```

Only declare goroutines that cross a package boundary, run for a meaningful
duration, or have a subtle shutdown condition. Ad-hoc `go func()` calls for
quick parallel work don't need to be listed.

The checker verifies that the `started_by` package contains a `go` statement
and that the `stopped_by` package contains a `close()` call.

---

## Internal channels

Go channels that cross package boundaries are declared under
`internal_channels`. Channels used only within a single function do not need
to be declared. Exactly one package owns and closes each channel — this
prevents double-close panics:

```yaml
internal_channels:
  - name: jobs
    type: "chan Check"
    owned_by: verify      # creates the channel with make(chan ...)
    senders: [verify]     # packages that send on the channel
    receivers: [worker]   # packages that receive from the channel
    closed_by: verify     # exactly one owner
```

The checker verifies that `owned_by` contains a `make(chan ...)` call, senders
contain a send statement, receivers contain a receive expression, and
`closed_by` contains a `close()` call.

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

The checker verifies that each CLI command named here has a corresponding
`case` clause in a switch statement in the core package.

When `architecture` is set, every command and route also carries
`feature: <id>`, naming the feature in `architecture.md` that it serves.
Zoom 0 fails for any entry point without one.

---

## The architecture document (`architecture`)

```yaml
architecture: architecture.md   # path relative to the project root
```

Names the intent half of the spec. When set, `sporecaster verify` adds a
zoom 0 ("intent") level that checks the document has `## Intent`,
`## Components` and `## Features` sections, that every package and the
core are named in backticks under *Components*, that feature headings read
`### <id>: <title>` with unique ids, and that every command, route and
flow names a declared feature. When omitted, zoom 0 is skipped.

The checks are language-independent: the same document format works for a
Go spore and a Rails spore.

## Flows (`flows`)

The checkable half of a feature's flow. The behaviour lives under the
feature in `architecture.md`:

```yaml
flows:
  - name: verify-project
    feature: verify-project      # required when architecture is set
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

- **Function bodies** — implementation is the code's job, not the spec's.
- **Unexported helpers** — private functions, internal variables, unexported types.
- **Exact error messages** — wording belongs in the code.
- **Third-party dependencies** — only internal package relationships are declared.
- **Test files** — test coverage is a planned future zoom level.
- **Intent and behaviour** — why a package exists, what a feature does for
  the user, edge cases and decisions belong in `architecture.md`.

If a detail would look the same across two independent implementations of the
same spec, it does not belong in the spec.
