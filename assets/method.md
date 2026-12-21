# The sporecaster method

Working with AI on a codebase creates a problem that doesn't exist when
humans work alone: the code and the *intent* behind it drift apart. One
prompt produces a structure the AI then forgets. A second prompt, written
two weeks later, quietly reshapes it. Public interfaces get renamed,
packages absorb responsibilities that weren't theirs, helper functions
proliferate. Nothing is obviously wrong — every individual change was
reasonable in isolation — but the design erodes until no one, human or AI,
has a clear picture of what the codebase actually is.

Sporecaster fixes this by making the design an explicit artifact: the
**spore**. Instead of hoping the code communicates the design, the design
lives in files that both humans and agents read and edit directly. An agent
that needs to change the program changes the spore first. Code is then
generated or updated from it. The code becomes the *derivation* of intent,
not its only record.

# Glossary

These words have one meaning each, everywhere in sporecaster.

- **Spore** — a project's complete spec. It is two files:
  - **`spore.md`** — the *intent*: what the system is for, what it is made
    of, what it does for the people who use it, and why it is built the way
    it is. Prose, reviewed by people.
  - **`spore.yaml`** — the *shape*: packages, public contracts, imports,
    entry points, flows. Structured, checked by `sporecaster verify`.
- **Intent** — why the system exists and what it should do. Lives in
  `spore.md`. Reviewed, never checked by a script.
- **Shape** — the structure of the code that a script can see. Lives in
  `spore.yaml`. Checked by verify.
- **Behaviour** — what the code actually does when run. Described in
  `spore.md`, checked by tests.
- **Component** — a part of the system as `spore.md` describes it. It maps
  to one or more packages, or to none when `spore.md` alone covers it.
- **Package** — a unit of code as `spore.yaml` declares it.
- **Feature** — a capability someone would notice if it disappeared. The
  unit of review in `spore.md`, with a stable id.
- **Entry point** — a way into the system: a CLI command, an HTTP route.
- **Flow** — what happens when an entry point is used: the behaviour in
  `spore.md`, the checkable mapping in `spore.yaml`.
- **Zoom level** — the depth of detail, used both for writing the spore and
  for the levels verify reports: 0 intent, 1 skeleton, 2 connections,
  3 contracts.

"Architecture" is not a term here. It means the overall design, which the
whole spore records.

# The spore is the source of truth

The load-bearing idea is that the spore is authoritative. When the spore
and the code disagree, the spore is correct and the code is wrong — by
definition. That inversion is the whole point. In a codebase-first
workflow, the code is the only durable record of decisions and the spec
(if there is one) is perpetually stale documentation. In a spore-first
workflow, the code is regenerable and the spore is the thing you protect.

Each half is authoritative for different things:

- **`spore.yaml` wins on shape.** Package names, exports, signatures,
  imports, channels, entry points. If the code's shape differs from
  `spore.yaml`, the code is wrong.
- **`spore.md` wins on intent and behaviour.** What a feature is for, what
  the user sees, which edge cases matter, what was decided and why. If the
  code behaves differently from what `spore.md` describes, the code is
  wrong — and a test should say so.

When the two halves disagree with each other — `spore.md` describes a
component that `spore.yaml` lays out differently, say — neither wins
silently. That is a bug in the spore, and it is fixed in the spore before
any code changes.

To avoid that, each fact has exactly one home. The `description` fields in
`spore.yaml` stay to a line that identifies a package; the explanation of
why it exists and how it fits lives in `spore.md`. Writing the same
explanation in both places guarantees that one of them goes stale.

Regeneration only works if two conditions hold for the shape. First,
`spore.yaml` has to capture enough about the system that regenerating the
code from it produces something functionally equivalent to what you had.
Second, it has to capture enough that *two independent regenerations*
produce essentially the same code — because if they don't, every
regeneration introduces churn, and churn destroys the trust that makes the
whole loop viable.

Be honest about where that guarantee ends. It holds for the parts of the
system `spore.yaml` covers. Code written from `spore.md` alone — a page, a
business rule, a component `spore.yaml` deliberately leaves out — will
differ between two generations. That is acceptable when the acceptance
criteria in `spore.md` and the tests pin the behaviour that matters; it is
not acceptable to pretend the whole system is regenerable when only its
skeleton is.

# What the spore should contain

The rule for deciding whether something belongs in the spore is simple:
**would a human reviewer notice or care if this changed silently between
two regenerations of the same spore?** If yes, it belongs in the spore. If
no, it belongs in the code.

A package's name, its public functions and their signatures, the types
that cross package boundaries, the interface contracts between components,
the error values callers can depend on, the dependency graph, the
lifecycle of long-running goroutines, the external channels the app
exposes — all of these produce visible, breaking differences when they
change. So do what a feature does for its user and why a component exists.
They belong in the spore.

The body of a function, the names of local variables, the organization of
helper code within a package, the exact wording of an error message,
whether a loop is a `for range` or a `for i := 0` — none of these matter
to a reviewer. Pinning them in the spore turns it into pseudocode and
defeats the purpose; the point isn't to specify *how* the code works but
*what contracts it upholds* and *what it is for*. The code-writer is
allowed, and expected, to make reasonable local decisions.

This principle matters more than any specific list of fields. The
templates show one way to organize the ideas — packages, exports,
goroutines, channels, error strategy; intent, components, features,
decisions — but the fields themselves are not sacred. A project without
goroutines has no use for a `goroutines` block. A library with no external
surface has no use for `external_channels`. When you hit a case the
current shape doesn't cover, add a field; when a section goes consistently
unused, remove it. The fields exist in service of the principle, not the
other way around.

# Choosing where a fact lives

The rule above decides whether a fact belongs in the spore at all. A
second question decides *which half* it belongs in: **can a script check
it?**

| Would a reviewer care if it changed silently? | Can a script check it? | Where it lives |
|---|---|---|
| yes | yes | `spore.yaml` |
| yes | no | `spore.md` — and a test, wherever behaviour can be tested |
| no | — | the code only |

A function signature, an import edge, a CLI command, a route: a reviewer
cares, and a script can check them. They go in `spore.yaml`. What a
feature is for, what a page shows, which inputs are rejected, why a
component exists, what was tried and abandoned: a reviewer cares, but no
script can read intent. They go in `spore.md`. Everything else belongs to
the code.

Apply the rule **per component, not per project.** Almost every real
system is a mix, and the mix is a design decision worth recording in the
components section of `spore.md`:

- **Shape-heavy** — libraries, core packages with contracts other code
  depends on, concurrency, anything whose shape is the point. Go packages
  usually land here.
- **Intent-heavy, thin shape** — frameworks driven by convention, such as
  Rails, where the import graph says little because everything can reach
  everything. `spore.yaml` keeps what is still checkable — routes, models
  and their associations, service objects with public contracts — and
  `spore.md` carries the behaviour.
- **Intent only** — user interface pages, product rules, workflows whose
  structure is dictated by the framework. A `spore.yaml` entry here would
  either restate the framework's conventions or turn into pseudocode.

When in doubt, start in `spore.md`. Promote a fact to `spore.yaml` once
its shape has settled and a check for it would catch a real mistake. A
fact promoted too early pins a shape that is still moving, and every
change to it becomes churn.

# Verification closes the loop

Declaring the spore authoritative doesn't make it true. A spore nobody
checks is just a wish. The other half of the system is a set of checks
that read the spore and inspect the code, confirming that the code
actually matches what `spore.yaml` says.

Every package declared must exist on disk. Every exported function must
have the declared signature. Every type listed must be present with the
declared fields. Every interface claimed must be satisfied by the types
that claim to implement it. Every dependency declared must match the
actual import graph — and no undeclared dependencies may exist. Every
sentinel error must be exported.

When verification fails, one of two things is true: either the code was
changed without updating the spore (fix the code or update the spore), or
the spore was changed without updating the code (run the builder, or do it
by hand). Either way, the divergence is surfaced immediately rather than
accumulating invisibly. This is what keeps the spore honest — not good
intentions, but a mechanical check that runs often and fails loudly.

The shape checks are language-specific because "what counts as a public
function" or "what counts as an import cycle" depends on the language.
Each language has its own checker that knows how to inspect its source
code and compare it against the claims in `spore.yaml`. The intent checks
are the same for every language.

# Verification has three layers

The first layer is shape: `sporecaster verify` confirms that the code's
shape matches `spore.yaml`. Packages exist on disk, exports have the
declared signatures, imports follow the declared graph. A green verify
means the shape is intact — not that the code does what it should. Two
packages with identical signatures can have completely different
behaviour; the check cannot tell them apart.

The second layer is intent: `spore.md` tells agents and people what the
system and each of its parts is *for*. No script can verify that a package
named `loader` actually loads anything — this layer depends on people
reviewing `spore.md` and agents reasoning from it honestly. It is the
layer most likely to rot, which is why it is a first-class file rather
than `description` strings scattered through YAML, and why its links to
`spore.yaml` are checked (see below). Updating `spore.md` when the system
changes is a design responsibility, not optional documentation.

The third layer is behaviour: tests confirm that the code actually does
what `spore.md` says it should. Neither `spore.md` nor the shape checks can
substitute for this. A green verify with no tests is a system that knows
its shape but not whether it works. The acceptance criteria under each
feature are the natural source for those tests.

A component is complete when all three layers are satisfied: the shape
matches, the intent is honest, and the behaviour is tested.

# Writing spore.md

`spore.md` is written for a human reviewer first and an agent second. It
should read top to bottom in one sitting. It has four sections, in this
order:

1. **Intent** — what the system is for, who uses it, and what it
   deliberately does not do. Non-goals stop scope creep as effectively as
   goals do.
2. **Components** — the main parts and how they fit together, written as
   prose. Every package in `spore.yaml` is named here in `backticks`;
   parts `spore.yaml` does not cover are described here too, which is how
   the mix of intent and shape is recorded for each part.
3. **Features** — the unit of review. Each feature has a heading of the
   form `### <feature-id>: <title>`, a short description, the flows or
   behaviours inside it, and acceptance criteria. The id is stable:
   `spore.yaml` and the tests refer to it, so renaming the title is free
   and renaming the id is a change to the spore.
4. **Decisions** — a short log of why things are the way they are: the
   decision, the reason, and what was rejected. This is the part that
   disappears fastest when changes are made by agents, because the code
   records *what* was chosen and never *why*.

Features are the backbone rather than pages or screens because every kind
of software has features, while only some have pages. A web app can still
organise its features by page — that is a writing choice inside the
features section, not a different format.

# Flows describe what users experience

Packages describe the system from the inside — components, their
contracts, their connections. Flows describe it from the outside: when a
user does X, this chain of events produces Y.

A flow has two halves, and they live in different places:

- **The behaviour lives in `spore.md`**, under the feature it belongs to:
  the trigger, what the user sees, the edge cases, the acceptance
  criteria. This half works for every kind of software — a CLI, a Rails
  page, an event handler, a state machine.
- **The checkable mapping lives in `spore.yaml`**: which entry point the
  trigger reaches and, where the package chain is meaningful, which
  packages handle it in order. Every flow in `spore.yaml` names its
  feature, so each one is anchored to the behaviour a person reviewed.

The package chain is worth declaring when the packages genuinely pass
work along — a pipeline, a CLI command that loads, checks and reports.
It is not worth declaring when the framework decides the path — in Rails
a controller can always reach a model, so "controller then model" proves
nothing. In that case the flow in `spore.yaml` keeps only its trigger,
outcome and feature, and the steps stay in `spore.md`.

A flow is also the natural source for an integration test. The test is
the executable version of the flow: trigger the action, assert the
outcome. Package tests verify that individual exports behave correctly in
isolation. Flow tests verify that the combination of packages produces
the right user-visible result. Both are necessary; neither replaces the
other.

The rule for what belongs in a flow is the same as for the spore
generally: capture what a human reviewer would notice or care about if it
changed silently. The trigger, the outcome and the edge cases that matter
belong in a flow. The internal implementation of each step does not.

# Keeping the two halves linked

Prose cannot be verified, but the links between `spore.md` and
`spore.yaml` can. When `spore.yaml` sets `intent: spore.md`,
`sporecaster verify` reports zoom level 0 ("intent"), which checks:

- `spore.md` exists and has its intent, components and features sections;
- every feature heading follows `### <id>: <title>`, and ids are unique;
- every package in `spore.yaml`, and the core, is named in the components
  section — so no part of the shape exists without being explained;
- every command, route and flow in `spore.yaml` names a feature that
  `spore.md` declares — so no way into the system exists without its
  intent being written down.

The reverse is deliberately not required: a feature or component may
exist only in `spore.md`. That is how the intent-only parts of a mixed
system are recorded.

What a script cannot catch, review must. When a change touches the shape,
`spore.md` should usually change in the same commit — a new command means
a new or extended feature, a new package means a new sentence under
components. A shape diff with no intent diff is the clearest sign of
drift. `.sporecaster/agents/reviewer.md` describes what to check on every
change and why.

# Evolving the format

The format of `spore.yaml` and `spore.md` is not a fixed standard. It is a
working attempt at an open problem — describing a codebase's design in a
form precise enough to regenerate from, readable enough for humans to
maintain, and structured enough for scripts to verify against.

Anyone improving it should hold the principles tightly and the format
loosely. If a new kind of fact matters for the systems you're building —
event flows, state machines, schedules, configuration schemas, migration
contracts — add a section for it. If a section has only ever been filled
with placeholder values, remove it. If the template's assumptions about
packages or channels don't translate cleanly to your language, change the
assumptions.

The test is always the same: does the spore, when read, let an AI agent
(or a new human contributor) understand the system well enough to change
it safely? Does a regenerated codebase from this spore produce essentially
the code that already exists? Does verification catch the cases where
they diverge? If yes, the spore is doing its job. If no, it needs to grow,
shrink, or reshape — regardless of what any previous version looked like.
