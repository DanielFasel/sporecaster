# The sporecaster method

For the architect, reviewer and convert agents, and for people who want the
reasoning. It assumes `README.md`: the two files, the rules, the words.

## Why a spore

Working with AI on a codebase, the code and the intent behind it drift
apart. One prompt produces a structure the AI then forgets; a second,
written two weeks later, quietly reshapes it. Every change is reasonable in
isolation, and the design still erodes until nobody, human or AI, has a
clear picture of what the codebase is.

The spore makes the design an explicit artifact that people and agents
read and edit directly. A change to the program starts as a change to the
spore; the code is derived from it. The code becomes the *derivation* of
intent, not its only record.

## The two halves

`spore.yaml` wins on shape, `spore.md` on intent and behaviour. When the
two halves disagree with each other — `spore.md` describes a component that
`spore.yaml` lays out differently — neither wins silently. That is a bug in
the spore, fixed in the spore before any code changes.

Each fact has one home because a fact written twice will disagree with
itself eventually. The `description` fields in `spore.yaml` stay to a line
that identifies a package; why it exists and how it fits lives in
`spore.md`.

Regeneration depends on `spore.yaml` capturing enough that regenerating the
code gives something functionally equivalent, and that *two independent
regenerations* give essentially the same code — otherwise every
regeneration causes churn, and churn destroys trust in the loop. Be honest
about where that ends: it holds only for what `spore.yaml` covers. Code
written from `spore.md` alone — a page, a business rule — differs between
generations. That is acceptable when acceptance criteria and tests pin the
behaviour that matters, not when the whole system is presented as
regenerable.

## What belongs in the spore

The test is whether a reviewer would notice or care if it changed silently
between two regenerations. A package's name, its public functions and
signatures, the types that cross package boundaries, interface contracts,
the error values callers depend on, the dependency graph, the lifecycle of
long-running goroutines, the external channels — and what a feature does
for its user, and why a component exists. All of these belong in the spore.

Function bodies, local variable names, how helper code is organised, the
wording of an error message, the style of a loop: none of these matter to
a reviewer. Pinning them turns the spore into pseudocode. The point is
*what contracts the code upholds* and *what it is for*, not *how* it works;
the builder is expected to make reasonable local decisions.

## Choosing between the halves, per component

The table in `README.md` decides each fact: a reviewer cares and a script
can check it — `spore.yaml`; a reviewer cares but no script can read it —
`spore.md`. Apply it **per component, not per project**, and record the
choice under *Components* in `spore.md`:

- **Shape-heavy** — libraries, core packages with contracts other code
  depends on, concurrency, anything whose shape is the point. Go packages
  usually land here.
- **Intent-heavy, thin shape** — convention-driven frameworks such as
  Rails, where the import graph says little because everything can reach
  everything. `spore.yaml` keeps what is still checkable — routes, models
  and associations, service objects with public contracts — and `spore.md`
  carries the behaviour.
- **Intent only** — user interface pages, product rules, workflows the
  framework dictates. A `spore.yaml` entry would restate the framework or
  turn into pseudocode.

When in doubt, start in `spore.md`, and promote a fact to `spore.yaml` once
its shape has settled and a check for it would catch a real mistake.
Promoted too early, a moving shape turns every change into churn.

## Three layers of verification

- **Shape** — `sporecaster verify` confirms the code matches `spore.yaml`.
  Green means the shape is intact, not that the code works: two packages
  with identical signatures can behave completely differently.
- **Intent** — `spore.md` says what the system and each part is *for*. No
  script can check that `loader` loads anything; this layer rests on review.
  It rots fastest, which is why it is a first-class file and why its links
  to `spore.yaml` are checked.
- **Behaviour** — tests confirm the code does what `spore.md` says. The
  acceptance criteria under each feature are their source.

A component is complete when all three hold.

## Writing spore.md

Written for a human reviewer first, it should read top to bottom in one
sitting. Four sections, in this order:

1. **`## Intent`** — what the system is for, who uses it, and what it
   deliberately does not do. Non-goals stop scope creep as well as goals do.
2. **`## Components`** — the main parts and how they fit, as prose. Name
   every `spore.yaml` package, and the core, in `backticks`. Describe the
   parts `spore.yaml` does not cover too: that is how the mix is recorded.
3. **`## Features`** — one heading `### <id>: <Title>` per feature, with a
   lower-case kebab-case id unique in the file. Under it: a short
   description, the flows or behaviours, and acceptance criteria written
   from the outside (given, when, then). Renaming a title is free; renaming
   an id is a change to the spore.
4. **`## Decisions`** — what was decided, why, and what was rejected. Code
   records *what* was chosen and never *why*; this part disappears fastest
   when agents make the changes.

Features are the backbone, not pages, because every kind of software has
features and only some have pages. A web app may still group its features
by page inside the features section.

When `spore.yaml` sets `intent: spore.md`, verify's zoom 0 enforces the
edges of this format: the three first sections exist; feature headings and
ids are well-formed and unique; every package and the core is named under
*Components*; every command, route and flow in `spore.yaml` has a `feature:`
that `spore.md` declares. The reverse is not required — a feature or
component may exist only in `spore.md`, which is how intent-only parts are
recorded. Text inside HTML comments and fenced code blocks is ignored.

## Flows

A flow has two halves:

- **Behaviour, in `spore.md`**, under its feature: the trigger, what the
  user sees, the edge cases, the acceptance criteria. This works for any
  software — a CLI, a page, an event handler.
- **The checkable mapping, in `spore.yaml`**: the entry point the trigger
  reaches and, where it means something, the packages that handle it in
  order, plus `feature:`.

Declare the package sequence when packages genuinely pass work along — a
pipeline, a command that loads, checks and reports. Leave it out when the
framework decides the path: in Rails a controller can always reach a model,
so the sequence proves nothing. A flow is also the source of an integration
test: trigger the action, assert the outcome.

## Keeping the halves linked

Zoom 0 checks that the halves still point at each other, not that the prose
is true. Review covers the rest: a shape change should nearly always come
with a `spore.md` change in the same commit — a new command extends a
feature, a new package gets a sentence under *Components*. A shape diff
with no intent diff is the clearest sign of drift. `agents/reviewer.md`
lists what to check on every change and why.

## Evolving the format

Neither file's format is a fixed standard. Hold the principles tightly and
the format loosely: when a new kind of fact matters — state machines,
schedules, configuration schemas — add a section; when a section is only
ever filled with placeholders, remove it. The test stays the same: does the
spore let an agent or a new contributor change the system safely, does
regenerating from it give essentially the code that exists, and does verify
catch it when they diverge?
