# What this file is for

Working with AI on a codebase creates a problem that doesn't exist when
humans work alone: the code and the *intent* behind it drift apart. One
prompt produces a structure the AI then forgets. A second prompt, written
two weeks later, quietly reshapes it. Public interfaces get renamed,
packages absorb responsibilities that weren't theirs, helper functions
proliferate. Nothing is obviously wrong — every individual change was
reasonable in isolation — but the architecture erodes until no one, human
or AI, has a clear picture of what the codebase actually is.

`spore.yaml` is an attempt to fix this by making the architecture an
explicit artifact. Instead of hoping the code communicates the design, the
design lives in a file that both humans and agents read and edit directly.
An agent that needs to change the program changes the spec. A separate step
generates or updates code from the spec. The code becomes the *derivation*
of intent, not its only record.

`spore.yaml` has a companion: `architecture.md`, the architecture document.
The spore records the *shape* of the system precisely enough for a script
to check it. The architecture document records *intent* — what the system
is for, what it is made of, and what it does for the people who use it —
in prose a human can read and review in one sitting. Together they are a
living spec: one half verified mechanically, the other half reviewed by
people, and the two linked so that neither can drift far from the other
without verification failing.

# The spec is the source of truth

The load-bearing idea is that the spec is authoritative. When the spec
and the code disagree, the spec is correct and the code is wrong — by
definition. That inversion is the whole point. In a codebase-first
workflow, the code is the only durable record of decisions and the spec
(if there is one) is perpetually stale documentation. In a spec-first
workflow, the code is regenerable and the spec is the thing you protect.

The spec has two halves, and each is authoritative for different things:

- **`spore.yaml` wins on shape.** Package names, exports, signatures,
  imports, channels, entry points. If the code's shape differs from the
  spore, the code is wrong.
- **`architecture.md` wins on intent and behaviour.** What a feature is
  for, what the user sees, which edge cases matter, what was decided and
  why. If the code behaves differently from what the document describes,
  the code is wrong — and a test should say so.

When the two halves disagree with each other — the document describes a
component the spore lays out differently, say — neither wins silently.
That is a spec bug, and it is fixed in the spec before any code changes.

To avoid that, each fact has exactly one home. The spore's `description`
fields stay to a line or two that identify a package; the explanation of
why it exists and how it fits lives in the document. Writing the same
explanation in both places guarantees that one of them goes stale.

This only works if two conditions hold for the shape half. First, the
spore has to capture enough about the system that regenerating the code
from it produces something functionally equivalent to what you had.
Second, it has to capture enough that *two independent regenerations*
produce essentially the same code — because if they don't, every
regeneration introduces churn, and churn destroys the trust that makes
the whole loop viable.

Be honest about where that guarantee ends. It holds for the parts of the
system the spore covers. Code written from the architecture document alone
— a page, a business rule, a component the spore deliberately leaves out
— will differ between two generations. That is acceptable when the
document's acceptance criteria and the tests pin the behaviour that
matters; it is not acceptable to pretend the whole system is regenerable
when only its skeleton is.

# What the spec should contain

The rule for deciding whether something belongs in the spec is simple:
**would a human reviewer notice or care if this changed silently between
two regenerations of the same spec?** If yes, it belongs in the spec. If
no, it belongs in the code.

A package's name, its public functions and their signatures, the types
that cross package boundaries, the interface contracts between components,
the error values callers can depend on, the dependency graph, the
lifecycle of long-running routines, the external channels the app exposes
— all of these produce visible, breaking differences when they change.
They belong in the spec.

The body of a function, the names of local variables, the organization of
helper code within a package, the exact wording of an error message,
whether a loop is a `for range` or a `for i := 0` — none of these are
architectural. Pinning them in the spec turns the spec into pseudocode and
defeats the purpose; the point isn't to specify *how* the code works but
*what contracts it upholds*. The code-writer AI is allowed, and expected,
to make reasonable local decisions.

This principle matters more than any specific list of fields. The template
that accompanies this document shows one way to organize the ideas —
packages, exports, goroutines, channels, error strategy — but the fields
themselves are not sacred. A project without goroutines has no use for a
`goroutines` block. A library with no external surface has no use for
`external_channels`. When you hit a case the current shape doesn't cover, add a
field; when a section goes consistently unused, remove it. The fields
exist in service of the principle, not the other way around.

# Choosing where a fact lives

The rule above decides whether a fact belongs in the spec at all. A second
question decides *which half* of the spec it belongs in: **can a script
check it?**

| Would a reviewer care if it changed silently? | Can a script check it? | Where it lives |
|---|---|---|
| yes | yes | `spore.yaml` |
| yes | no | `architecture.md` — and a test, wherever behaviour can be tested |
| no | — | the code only |

A function signature, an import edge, a CLI command, a route: a reviewer
cares, and a script can check them. They go in the spore. What a feature
is for, what a page shows, which inputs are rejected, why a component
exists, what was tried and abandoned: a reviewer cares, but no script can
read intent. They go in the document. Everything else belongs to the code.

Apply the rule **per component, not per project.** Almost every real
system is a mix, and the mix is a design decision worth recording in the
document's components section:

- **Spore-heavy** — libraries, core packages with contracts other code
  depends on, concurrency, anything whose shape is the point. Go packages
  usually land here.
- **Doc-heavy, thin spore** — frameworks driven by convention, such as
  Rails, where the import graph says little because everything can reach
  everything. The spore keeps what is still checkable — routes, models
  and their associations, service objects with public contracts — and the
  document carries the behaviour.
- **Document only** — user interface pages, product rules, workflows whose
  structure is dictated by the framework. A spore entry here would either
  restate the framework's conventions or turn into pseudocode.

When in doubt, start in the document. Promote a fact to the spore once its
shape has settled and a check for it would catch a real mistake. A fact
promoted too early pins a shape that is still moving, and every change to
it becomes spec churn.

# Verification closes the loop

Declaring the spec authoritative doesn't make it true. A spec nobody
checks is just a wish. The other half of the system is a set of
verification scripts that read the spec and inspect the code, confirming
that the code actually matches what the spec says.

Every package claimed in the spec must exist on disk. Every exported
function must have the declared signature. Every type listed must be
present with the declared fields. Every interface claimed must be
satisfied by the types that claim to implement it. Every dependency
declared must match the actual import graph — and no undeclared
dependencies may exist. Every sentinel error named must be a package-level
variable at the given path.

When verification fails, one of two things is true: either the code was
changed without updating the spec (fix the code or update the spec), or
the spec was changed without updating the code (run the code-writer, or
do it by hand). Either way, the divergence is surfaced immediately rather
than accumulating invisibly. This is what keeps the spec honest — not
good intentions, but a mechanical check that runs often and fails loudly.

The checks are language-specific because "what counts as a public
function" or "what counts as an import cycle" depends on the language.
That's why the structure includes per-language verify packages: each one
knows how to inspect its language's source code and compare it against
the generic claims the spec makes.

# Verification has three layers

Structural verification is one layer of a three-part system.

The first layer is structural: `sporecaster verify` confirms that the
architecture matches the spore. Packages exist on disk, exports have the
declared shapes, imports follow the declared graph. A green verify means
the architecture is intact — not that the code does what it should. Two
packages with identical signatures can have completely different behaviour;
the structural check cannot tell them apart.

The second layer is descriptive: the architecture document tells agents
and people what the system and each of its parts is *for*. No script can
verify that a package named `loader` actually loads anything — this layer
depends on people reviewing the document and agents reasoning from it
honestly. It is the layer most likely to rot, which is why it is a
first-class file rather than `description` strings scattered through YAML,
and why its edges are checked (see below). Updating the document when the
system changes is an architectural responsibility, not optional
documentation.

The third layer is behavioural: tests confirm that the code actually does
what the spec says it should. Neither the document nor structural checks
can substitute for this. A green verify with no tests is a system that
knows its shape but not whether it works. The acceptance criteria written
under each feature in the document are the natural source for those tests.

A component is complete when all three layers are satisfied: the structure
matches, the description is honest, and the behaviour is tested.

# The architecture document

`architecture.md` is written for a human reviewer first and an agent
second. It should read top to bottom in one sitting. It has four sections,
in this order:

1. **Intent** — what the system is for, who uses it, and what it
   deliberately does not do. Non-goals stop scope creep as effectively as
   goals do.
2. **Components** — the main parts and how they fit together, written as
   prose. Every package in the spore is named here in `backticks`; parts
   the spore does not cover are described here too, which is how the
   document records the spore/document mix for each part.
3. **Features** — the unit of review. Each feature is a capability someone
   would notice if it disappeared. It has a heading of the form
   `### <feature-id>: <title>`, a short description, the flows or
   behaviours inside it, and acceptance criteria. The ID is stable: the
   spore and the tests refer to it, so renaming the title is free and
   renaming the ID is a spec change.
4. **Decisions** — a short log of why things are the way they are:
   the decision, the reason, and what was rejected. This is the part that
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

- **The behaviour lives in the document**, under the feature it belongs
  to: the trigger, what the user sees, the edge cases, the acceptance
  criteria. This half works for every kind of software — a CLI, a Rails
  page, an event handler, a state machine.
- **The checkable mapping lives in the spore**: which entry point the
  trigger reaches (a CLI command, an HTTP route) and, where the package
  chain is meaningful, which packages handle it in order. Every spore
  flow names its feature, so each one is anchored to the behaviour a
  person reviewed.

The package chain is worth declaring when the packages genuinely pass
work along — a pipeline, a CLI command that loads, checks and reports.
It is not worth declaring when the framework decides the path — in Rails
a controller can always reach a model, so "controller then model" proves
nothing. In that case the spore flow keeps only its trigger, outcome and
feature, and the steps stay in the document.

A flow is also the natural source for an integration test. The test is
the executable version of the flow: trigger the action, assert the
outcome. Package tests verify that individual exports behave correctly in
isolation. Flow tests verify that the combination of packages produces
the right user-visible result. Both are necessary; neither replaces the
other.

The rule for what belongs in a flow is the same as for the spec
generally: capture what a human reviewer would notice or care about if it
changed silently. The trigger, the outcome and the edge cases that matter
belong in a flow. The internal implementation of each step does not.

# Keeping the document alive

Prose cannot be verified, but the links between the document and the
spore can. When the spore sets `architecture: architecture.md`,
`sporecaster verify` reports a zoom 0 ("intent") level that checks:

- the document exists and has its intent, components and features
  sections;
- every feature heading follows `### <id>: <title>`, and IDs are unique;
- every package in the spore, and the core, is named in the components
  section — so no part of the shape exists without being explained;
- every command, route and flow in the spore names a feature the
  document declares — so no way into the system exists without its
  intent being written down.

The reverse is deliberately not required: a feature or component may
exist only in the document. That is how the document-only parts of a mixed
system are recorded.

What a script cannot catch, review must. When a change touches the
spore's shape, the document should usually change in the same commit —
a new command means a new or extended feature, a new package means a new
sentence under components. A structural diff with no document diff is the
clearest sign of drift. `agents/reviewer.md` describes what to check on
every change and why.

# Evolving the spec itself

The shape of `spore.yaml` and of `architecture.md` is not a fixed standard. It is a working
attempt at an open problem — describing a codebase's architecture in a
form precise enough to regenerate from, readable enough for humans to
maintain, and structured enough for scripts to verify against.

Anyone improving this file should hold the principles tightly and the
format loosely. If a new kind of architectural fact matters for the
systems you're building — event flows, state machines, schedules,
configuration schemas, migration contracts — add a section for it. If a
section has only ever been filled with placeholder values, remove it. If
the template's assumptions about packages or channels don't translate
cleanly to your language, change the assumptions.

The test is always the same: does the spec, when read, let an AI agent
(or a new human contributor) understand the system well enough to change
it safely? Does a regenerated codebase from this spec produce essentially
the code that already exists? Does verification catch the cases where
they diverge? If yes, the spec is doing its job. If no, the spec needs to
grow, shrink, or reshape — regardless of what any previous version looked
like.