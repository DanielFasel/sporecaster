# sporecaster

## Intent

Sporecaster keeps an AI-assisted codebase from eroding. It gives a project a
**spore** — a spec in two files, `spore.md` for intent and behaviour and
`spore.yaml` for shape — checks that the code still matches it, and ships
agent instructions that make the spore the first thing every agent reads.

It is for developers who build with AI agents and want the design to stay
something they decided, rather than something that accumulated.

**Non-goals.**
- It does not check behaviour. Verify checks shape and the links between
  the two halves of the spore; tests check behaviour.
- It does not generate code. Agents generate code from the spore;
  sporecaster tells them, and the human, when the result has drifted.
- It does not run agents or depend on one agent tool. It ships their
  instructions as plain markdown, found through whichever file the
  project's agent tools read.

## Components

Sporecaster is a single CLI binary, in three areas and the two packages
they share. `spore.yaml` covers every part of it.

`sporecaster` is the entry package: the main package. It parses the subcommand and
its flags, selects the language checker for the spore's `language`,
combines it with the intent checker, and dispatches. It does no work of its
own, and it is the only package that ends the process; everything else
returns errors.

`spore` is the shared vocabulary: every struct that represents a parsed
`spore.yaml` field, and `Result`, the output of a check. It has no logic
and no imports. Every other package depends on it rather than on each
other, which keeps the dependency graph a star rather than a web. Its JSON
tags make it the wire format for the visualiser as well.

## Areas

- `verification` — loading a spore and checking a project against it:
  the loader, the report and the checkers for spore.md, Go and Rails.
- `inspection` — the local web page that draws the spore with its
  verification results.
- `setup` — what `init` writes into a project: the templates, the shipped
  guidance and the agent instructions.

## Dependencies

- `gopkg.in/yaml.v3` — reads `spore.yaml`, with line numbers and strict
  field checking.

## Decisions

- **Spore and code agree at all times; the spore is checked first.** Work
  is built from the spore down, and a disagreement is checked from the top
  down — `spore.md`, `spore.yaml`, the code — with the fix made at the
  first level that is wrong. Neither side is right by default, but deciding
  that the spore is wrong is a person's call, recorded here. Rejected: the
  code always wrong, which turns a mistaken spec into broken code; the
  spore always edited to match, which makes it a mirror of the code instead
  of a check on it; and documentation that trails the code, which goes
  stale by construction.
- **Two halves, each the home of different facts.** `spore.yaml` holds the
  shape, `spore.md` the intent and behaviour, and each fact has one
  home. Rejected: putting flows and descriptions only in `spore.yaml` —
  package-sequence flows do not fit convention-driven frameworks such as
  Rails, and `description` strings in YAML rot unreviewed.
- **A large spore splits by area.** `spore/<area>.md`, and
  `spore/<area>.yaml` where the language declares shape there, beside the
  root pair; the root lists the areas and keeps what spans them. Verify
  reads all the files as one spore, so the language checkers need not know
  about areas, and zoom 0 checks that each area describes its own parts
  and features. An agent reads the root and the areas its change touches.
  Rejected: one ever-growing `spore.md`, which every agent reads in full
  before every change; splitting by layer, which every feature crosses;
  an area `spore.yaml` for Rails, which has no shape there to declare.
- **A file still being written may say so: `Status: **seed**`.** Its
  placeholders are open questions that verify lists and does not fail on;
  the status is decided by the placeholders, so a seed with none left
  fails until the line goes, and seed is the only status. Taken from the
  living-spec practice at Marfle, where seed specs let intent accumulate
  without a guess standing in for it. Decided by Daniel, 2026-12-23. Rejected:
  failing on every placeholder, which leaves a converted spore red until
  its owner answers, or tempts a guess; a `current` status alongside
  seed, which a file could keep claiming after it stopped being true;
  excusing more than placeholders, which would let a seed's shape drift.
- **Guardrails beside acceptance criteria.** A feature may carry a
  `**Guardrails.**` paragraph — what no later change may break, each with
  its tolerance, naming the authoritative side of a comparison — and the
  app or an area may carry its own under *Intent*. Not checked by verify;
  tested where it can be, by tests that name the feature. Taken from the
  regression guardrails of Marfle's living specs. Decided by Daniel,
  2026-12-23.
  Rejected: folding them into acceptance criteria, where a change reads
  only the criteria it is changing.
- **Constants grouped by how safe they are to change.** A
  `**Constants.**` paragraph lists the numbers a feature or part depends
  on as load-bearing (value written, a change is a spore change),
  incidental (no value, any would do) or unvalidated (value, and what
  would settle it). Taken from Marfle's living-spec template. Decided by
  Daniel, 2026-12-23. Rejected: grouping by where they are defined, which says
  nothing about whether one may change; leaving them to the code, where a
  load-bearing value and a round number look the same.
- **Intent says where it came from.** A decision names who made it and
  when, and where it was argued; a seed says what it was drafted from. A
  stated reason is checked against the code before it is written, and an
  absence read off the code is a question, not a Non-goal or a Decision.
  Taken from Marfle's living-spec practice ("why it exists is not in the
  code"). Decided by Daniel, 2026-12-23. Rejected: requiring attribution
  on every existing entry at once — entries gain it when next edited.
- **An optional Terminology section, read first.** Between Intent and
  Components, for words the domain overloads; shared words in the root,
  an area's own in the area. Not checked by verify. Taken from Marfle's
  living specs, where the section has earned a place in a quarter of
  them. Decided by Daniel, 2026-12-23.
- **A feature being replaced is marked, not deleted.** A `**Superseded
  by**` line names its replacement, checked at zoom 0, and the feature
  stays until the replacement lands. Taken from Marfle's "deprecate over
  delete". Decided by Daniel, 2026-12-23. Rejected: a status per feature
  (deprecated, planned), which describes a delivery rather than intent.
- **`spore.md` is written for the person who designs and maintains the
  app.** Their knowledge of code can vary, so agents write as teachers,
  in Simplified Technical English (ASD-STE100), and introduce a complex
  concept before they use it. Decided by Daniel, 2026-12-23.
- **Dependencies are intent, listed in `spore.md`.** Every library the app
  depends on directly is named under *Dependencies*, with why it is there,
  and a Rails app's list is checked against its `Gemfile`, both ways. A
  dedicated section, not a mention anywhere, so the check can run both
  ways and a name in passing prose cannot count; it splits by area with
  the rest of `spore.md`. Rejected: a `dependencies` list in `spore.yaml`,
  a copy of the `Gemfile` with no reasons; leaving gems to review of the
  `Gemfile` diff, which lets one arrive by accident.
- **"Spore" names the whole spec; the files are `spore.md` and
  `spore.yaml`.** Rejected: calling the intent file `architecture.md`,
  because "architecture" was already used to mean the shape, and readers
  could not tell which was meant.
- **The entry package dispatches; packages do the work.** Init's file handling —
  the one place sporecaster writes and deletes a user's files — lives in
  `scaffold`, where tests can exercise it on a temporary directory.
  Rejected: keeping it in `main`, where nothing could test it.
- **Check failures are data, not errors.** A failing check is a `Result`
  with `OK: false`; errors are reserved for setup failures. This lets one
  run report every problem instead of stopping at the first.
- **One shared type package.** `spore` holds every shared type so that
  `loader`, `verify` and the checkers depend on it and not on each other.
