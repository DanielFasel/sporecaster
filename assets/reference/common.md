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
sitting. Five sections, in this order:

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
   the package manager's, both ways.
5. **`## Decisions`** — one entry per real choice: what was decided, why,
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
- every part `spore.yaml` declares is named in backticks under
  Components;
- every command and flow in `spore.yaml` names, with `feature:`, a
  feature declared here;
- no placeholder is left, here or in the app's `description`.

The reverse is not required: a component or a feature may exist only here,
which is how the parts `spore.yaml` does not cover are recorded. Text inside
HTML comments and fenced code blocks is ignored. A language whose framework
records its own shape links that record to this file at deeper levels
instead — its part below says how.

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
