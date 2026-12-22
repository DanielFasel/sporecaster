# Reference

The format of both halves of the spore, and what `sporecaster verify` checks
in each. `README.md` gives the rules and the words; `method.md` gives the
reasons.

The examples follow one small app throughout: `calc`, a command-line
calculator whose first loop is typing `calc eval "1 + 1"` and seeing `2`.

---

## spore.md

Written for a human reviewer first; it should read top to bottom in one
sitting. Four sections, in this order:

1. **`## Intent`** — what the app is for, who uses it, and what it
   deliberately does not do: its **Non-goals**.
2. **`## Components`** — the main parts and how they fit, as prose. Name
   every `spore.yaml` package in `backticks`. Describe the parts
   `spore.yaml` does not cover too, and say which those are.
3. **`## Features`** — one heading per feature, `### <id>: <Title>`. Under
   it: a short description, the **Flow** — the trigger, then what the user
   sees — and **Acceptance criteria** written from the outside: given,
   when, then.
4. **`## Decisions`** — one entry per real choice: what was decided, why,
   and what was rejected.

A heading may say more than its first word: `## Features and flows` is the
features section.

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

**Feature ids** are lower-case kebab-case and unique in the file.
`spore.yaml` and the tests refer to a feature by its id, so renaming a title
is free, and renaming an id is a change to the spore: every `feature:` and
every test that names it changes with it.

**Placeholders.** Text in double braces — `{{like this}}` — is something the
template left to fill in. Verify fails while one is left outside code.

**What zoom 0 checks.** It always runs, since a spore is both halves:

- `spore.md` exists in the project root — a spore without it fails;
- the Intent, Components and Features sections exist;
- feature headings read `### <id>: <Title>`, ids are well-formed and
  unique, and there is at least one feature;
- every package in `spore.yaml` is named in backticks under
  Components;
- every command, route and flow in `spore.yaml` names, with `feature:`, a
  feature declared here;
- no placeholder is left, here or in the app's `description`.

The reverse is not required: a component or a feature may exist only here,
which is how the parts `spore.yaml` does not cover are recorded. Text inside
HTML comments and fenced code blocks is ignored.

---

## spore.yaml

Read strictly: a field this reference does not describe is an error, a
section the project's language does not check yet is rejected with
directions to where that fact goes instead, and
every name a field gives for a package — `imports`, `parent`, a route's
`started_by`, `owned_by`, a flow step's `package` and the rest —
must be declared under `packages`. Verify lists every such problem, and runs
no checks until they are fixed. `error_handling.terminates_at` is the one
exception: how it names a package is the language's, below.

### The app

```yaml
app: calc
description: Evaluates arithmetic expressions from the command line.
language: golang      # selects the checker, and this reference's language part
```

`app` and `language` are required. `description` is one line; why the app
exists belongs in `spore.md`.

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
imported fails, and imported but not declared fails.

A package with nothing to declare yet still gets an entry: a name, a kind
and a description. That is how the skeleton admits the whole program before
the first loop fills it in.

### Exports

What a package offers the others: its public contract. Each export has a
`name`, a `kind`, and, depending on the kind, a `signature`, `fields`,
`methods`, a `type` or `implements`. Which kinds exist, and how signatures
and types are written, depends on the language: see its part below.

### Error handling

```yaml
error_handling:
  terminates_at: main            # where the process may end: the entry packages
  sentinels_are_exported: true   # errors callers compare against are public
  strategy: Packages return wrapped errors; main prints them and exits 1.
```

`strategy` is one line. The reasoning behind it belongs under Decisions in
`spore.md`. Which calls end the process depends on the language: see its
part below.

### External channels

How the outside world reaches the app — its entry points — and how the app
reaches out. Common types: `cli`, `http`, `websocket`, `grpc`, `file`,
`stdin_stdout`, `message_queue`.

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
  - name: api
    type: http
    routes:
      - method: GET
        path: /eval
        handler: web             # in the language's terms: see its part
        feature: evaluate
```

Every command and every route names the feature it serves.

A route names its handler in the language's terms — its part below says how,
and whether the language checks routes yet. A cli channel names the package
that dispatches all its commands with `handled_by`. A cli channel with
commands needs it unless the spore has exactly one entry package, which
then handles them; with no entry package, or several, it is required.

### Flows

The checkable half of a feature's flow: the trigger, the packages that
handle it in order, the outcome, and the feature it belongs to. The
behaviour itself — what the user sees, the edge cases — lives under the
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

### What spore.yaml does not capture

- **Function bodies, unexported helpers, local names** — the code's job.
- **Exact error messages** — the wording belongs in the code.
- **Third-party dependencies** — only the app's own packages are declared.
- **Tests** — linking features to tests is a planned check.
- **Intent and behaviour** — why a package exists, what a feature does for
  its user, edge cases and decisions belong in `spore.md`.
