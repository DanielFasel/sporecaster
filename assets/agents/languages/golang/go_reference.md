# Go + Spore Reference

This file explains standard Go project structure and maps each concept to its representation in `spore.yaml`. Read it alongside `about_spore.md`.

---

## Standard Go project structure

A Go project is organised around a **module** — declared in `go.mod` at the project root. The module path (e.g. `github.com/acme/myapp`) is the import prefix for every package in the project.

Packages are directories containing `.go` files. All files in a directory share the same `package` declaration.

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
      checks.go     ← sub-package, package golang
```

- `cmd/<name>/` holds the binary entry point. Only this package may call `os.Exit`.
- `internal/` makes packages importable only within this module. Nothing outside the module can import them.
- Sub-packages are just nested directories. `verify/golang` is a separate package from `verify`; they share a name prefix but have no automatic relationship.

---

## How spore.yaml captures Go structure

### Module and layout

```yaml
language: golang
go_layout: internal   # all packages live under internal/
```

`go_layout: internal` tells the checker to resolve package paths as `internal/<name>`. If a package lives elsewhere, declare its exact location with `go_path`.

### Entry point (`core`)

```yaml
core:
  name: myapp
  go_path: cmd/myapp    # path relative to project root
  go_package: main      # expected package declaration
```

The `core` block maps to the `cmd/` entry point. `go_package: main` lets the checker verify the `package main` declaration in every `.go` file in that directory.

### Packages

```yaml
packages:
  - name: loader         # resolves to internal/loader
    kind: internal
    files:
      - name: loader.go
        role: YAML parsing and validation
    imports:
      - spore            # compile-time dependency on internal/spore
```

- `kind: internal` — a private library package
- `kind: shared` — a data-contract package; by convention it has few or no imports and exports mainly types
- `kind: entry` — reserved for the core entry point

`files` lists the `.go` files the checker verifies exist on disk. `imports` lists the internal packages this package imports — the checker verifies the import graph in both directions.

### Non-internal packages

If a package lives outside `internal/` (e.g. a public API package at the module root), declare it with `go_path`:

```yaml
packages:
  - name: api
    go_path: api          # resolves to <root>/api, not internal/api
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
      - name: Run
        signature: "(s *spore.Spore, root string) []Result"

  - name: DefaultTimeout
    kind: const
    type: "time.Duration"

  - name: ErrNotFound
    kind: var
    type: "[]byte"        # for embedded assets; for errors: no type field needed
```

Supported kinds: `func`, `struct`, `interface`, `var`, `const`.

The checker verifies names, kinds, signatures, fields, and method signatures — in both directions. An exported symbol present in code but absent from the spec is a failure, and vice versa.

### Error handling

```yaml
error_handling:
  terminates_at: main       # only this package may call os.Exit
  sentinels_are_exported: true  # var ErrFoo = errors.New(...) must be exported
  strategy: >
    All packages return errors to callers, wrapping with %w.
    main converts errors to stderr + exit code 1.
```

The checker enforces `terminates_at` (no `os.Exit` outside that package) and `sentinels_are_exported` (any `var Err... = errors.New(...)` must be capitalised).

---

## Go concepts declared but not used in this project

These fields exist in the spec format and have checker support planned or in progress. They are documented here so agents know to use them when the project grows.

### Interfaces and implementation

An interface is declared as an export with `kind: interface`. To document that a struct satisfies an interface, add an `implements` field:

```yaml
- name: Checker
  kind: struct
  implements:
    - verify.Checker    # documents the compile-time assertion
```

In Go code this is backed by a `var _ verify.Checker = Checker{}` assertion. The spec makes the relationship visible without the reader needing to find the assertion.

### Goroutines (`routines`)

When a package spawns goroutines, declare them under `routines`:

```yaml
packages:
  - name: worker
    routines:
      - name: checkWorker
        spawned_by: Start         # which function calls `go ...`
        count: configurable       # single | N | configurable
        purpose: >
          Reads jobs from the jobs channel, runs each check,
          sends the result on the results channel.
        reads_from: [jobs]
        writes_to:  [results]
        terminates_when: >
          The jobs channel is closed and drained, or ctx is cancelled.
```

Documenting termination conditions is important — an undocumented goroutine that never exits is a leak.

### Go channels (`channels`)

Internal Go channels that cross package boundaries are declared under the top-level `channels` section with `type: go_channel`:

```yaml
channels:
  - name: jobs
    type: go_channel
    element_type: Check
    buffered: true
    capacity: 16
    direction: one_way
    producers: [verify]
    consumers: [worker]
    closed_by: verify     # exactly one owner prevents double-close panics
```

Channels used only within a single function do not need to be declared.

### CLI, HTTP, and other external surfaces

The `channels` section also covers external interfaces:

```yaml
channels:
  - name: cli
    type: cli
    commands:
      - name: verify
        usage: "myapp verify [path]"
        description: Run checks against the spec.

  - name: api
    type: http
    routes:
      - method: GET
        path: /api/spore
        handler: visualizer/server
```

Supported types: `cli`, `http`, `websocket`, `grpc`, `go_channel`, `file`, `stdin_stdout`, `message_queue`.

---

## What spore.yaml deliberately does not capture

- **Function bodies** — implementation is the code's job, not the spec's.
- **Unexported helpers** — private functions, internal variables, unexported types.
- **Exact error messages** — wording belongs in the code.
- **Third-party dependencies** — only internal package relationships are declared.
- **Test files** — test coverage is a planned future zoom level.

If a detail would look the same across two independent implementations of the spec, it does not belong in the spec.
