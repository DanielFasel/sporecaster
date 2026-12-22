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
both directions. A symbol in code but absent from `spore.yaml` is a failure, and
vice versa.

To declare that a struct satisfies an interface, add an `implements` field:

```yaml
- name: Checker
  kind: struct
  implements:
    - verify.Checker    # requires var _ verify.Checker = Checker{} in the package
```

The checker verifies that the compile-time assertion is present, so the
compiler then guarantees the interface is satisfied.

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
