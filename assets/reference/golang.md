
---

## Go

How `spore.yaml` maps onto a Go module, and what verify checks for each
field. Verify loads the module the way `go build` does, so it needs the `go`
command: a package is what the build system sees — files a build tag
excludes do not count — and a package must type-check.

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

### HTTP routes

Not checked for Go yet: the loader rejects routes in a Go spore rather than
let verify pass over them. Describe each route under its feature in
`spore.md`.

### CLI commands

Every command of a `cli` channel needs a `case` in a `switch` in the package
that handles the channel — its `handled_by`, or the only entry package: a
string literal (`case "eval":`) or a string constant (`case cmdEval:`).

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
