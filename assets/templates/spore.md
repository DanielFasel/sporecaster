# my-app

<!--
The intent half of the spore, written for the person who designs and maintains
the app: see "Writing spore.md" in .sporecaster/README.md. The format, and
what verify checks in it, are in .sporecaster/reference.md. Replace every
{{…}}: verify fails while one is left. Delete this comment when done.
-->

## Intent

{{What this app is for, in two or three sentences: who uses it, and what problem it solves for them.}}

**Non-goals.** {{What it deliberately does not do, so nobody, person or agent, builds it by accident.}}

<!-- When the domain's words are overloaded, add "## Terminology" here: each word, what it means in this app, and what it does not. -->

## Components

{{How the app is put together, as prose. Name each part in backticks where you describe it, and say for each part whether spore.yaml covers it or this file alone does.}}

- `my-app` — {{where the app starts: what it receives and where it hands off.}}

## Features

<!-- One "### <id>: <Title>" heading per feature: something a user would notice if it disappeared. -->

### first-loop: {{The smallest thing the app must do, end to end}}

{{What it does, and for whom, in a sentence or two.}}

**Flow.** {{The trigger, then what the user sees, step by step, from the outside.}}

**Acceptance criteria.**
- {{Given …, when …, then ….}}

<!-- When a later change must not break something here — a limit, an equivalence, a promise to another system — add a **Guardrails.** paragraph: each invariant with its tolerance, naming the authoritative side where two things are compared. -->

<!-- Each test that checks this feature names it in a comment: "// feature: first-loop" in Go, "# feature: first-loop" in Ruby. -->

## Dependencies

<!-- Every library the app depends on directly, its name in backticks, with why it is there; libraries that share a reason share a line. Backticks here are for library names only. -->

- {{A library, and why the app needs it.}}

## Decisions

<!-- What was decided, why, what was rejected, and who decided it, when. Add an entry whenever a change to the spore involved a real choice. -->

- {{The decision. Why. Rejected: the alternative, and why not. Decided by …, on ….}}
