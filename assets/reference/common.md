# Reference

The format of both halves of the spore, and what `sporecaster verify` checks
in each: first what every language shares, then the part for this
project's language. `README.md` gives the rules and the words; `method.md` gives the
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

### External channels

How the outside world reaches the app — its entry points — and how the app
reaches out. Common types: `cli`, `http`, `websocket`, `grpc`, `file`,
`stdin_stdout`, `message_queue`. Each channel has a `name`, a `type`, a
one-line `description`, and its entry points: `commands` for a cli
channel, `routes` for an http one. Every entry point names, with
`feature:`, the feature it serves in `spore.md`. Which entry points a
language checks, and how their handlers are written, is in its part.

### Flows

The checkable half of a feature's flow: the trigger, the outcome, and the
feature it belongs to. The behaviour itself — what the user sees, the edge
cases — lives under the feature in `spore.md`.

```yaml
flows:
  - name: evaluate
    feature: evaluate            # a feature id from spore.md
    trigger: calc eval <expression>
    outcome: prints the value and exits 0; exits 1 on any error
```

Where a language lets the packages that handle a flow be listed in order,
its part shows `steps`.

### What spore.yaml does not capture

- **Function bodies, unexported helpers, local names** — the code's job.
- **Exact error messages** — the wording belongs in the code.
- **Third-party dependencies** — except where a language's part says
  otherwise, as Rails's does for the gems the `Gemfile` names.
- **Tests** — linking features to tests is a planned check.
- **Intent and behaviour** — why a package exists, what a feature does for
  its user, edge cases and decisions belong in `spore.md`.
