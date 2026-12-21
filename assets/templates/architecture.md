# my-app — architecture

<!--
The architecture document is the half of the spec a human reviews. It
records intent: what the app is for, what it is made of, what it does for
the people who use it, and why it is built the way it is. spore.yaml
records shape. Read about_spore.md for the reasoning; this comment lists
only the rules `sporecaster verify` enforces once spore.yaml sets
`architecture: architecture.md`:

- The sections "## Intent", "## Components" and "## Features" exist.
- Every package in spore.yaml, and the core, is named in `backticks`
  somewhere under "## Components".
- Every feature heading reads "### <feature-id>: <Title>", with a
  lower-case kebab-case id that is unique in this file.
- Every command, route and flow in spore.yaml names one of these ids in
  its `feature:` field.

Features and components may exist here without any spore entry: that is
how the parts of the app the spore does not cover are recorded.

Keep it short enough to read in one sitting. Delete this comment once the
document is filled in.
-->

## Intent

What this app is for, in two or three sentences. Who uses it, and what
problem it solves for them.

**Non-goals.** What this app deliberately does not do, so nobody — human
or agent — builds it by accident.

## Components

How the app is put together, as prose. Name each spore package in
backticks where you describe it, and say for each part whether the spore
covers it or this document alone does.

- `my-app` — the entry point. What it receives and where it hands off.

## Features

<!--
One "### <id>: <Title>" heading per feature: a capability someone would
notice if it disappeared. The id is stable — spore.yaml and the tests
refer to it — so change the title freely, and treat renaming the id as a
spec change. Write behaviour from the outside: what triggers it, what the
user sees, which edge cases matter. Leave implementation to the code.
-->

### first-feature: The first loop

What it does and for whom, in a sentence or two.

**Flow.** The trigger, then what the user sees, step by step from the
outside.

**Acceptance criteria.**
- Given …, when …, then ….

## Decisions

<!--
A short log of why things are the way they are. One entry per decision:
what was decided, why, and what was rejected. Add an entry whenever a
change to the spec involved a real choice.
-->

- **Decision.** Why. Rejected: the alternative, and why not.
