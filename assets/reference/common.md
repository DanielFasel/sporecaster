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
