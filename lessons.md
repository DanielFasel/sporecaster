# Lessons

Episodes from using sporecaster on real projects, and from comparing it
with other spec practices, with what each taught. This is raw material,
not guidance: what an episode teaches in general is folded into the
shipped guidance in `assets/` — the rules in `sporecaster/README.md`, the
reasons in `method.md`, the formats in the reference — and the entry says
where. An entry that taught nothing general yet stays, marked *not
folded*, until a second episode says whether it does.

Projects record theirs under *Lessons* in their `progress.md`; bring them
here.

## 2026-12-23 — compared with Marfle's living specs

Marfle keeps one living spec per feature (`docs/specs/<feature>/spec.md`,
82 of them in marfle-ui), anchored to the code by convention and a grep
for leftover template markers, with no shape file. Set beside the spore,
its practice had learned things about the prose that sporecaster had not:

- **Seeds.** Intent that cannot be written in one sitting is kept as
  placeholders in a file that says it is a seed, and the status follows
  the placeholders. Folded in: `Status: **seed**`, checked at zoom 0.
- **Regression guardrails** with tolerances and an authoritative side.
  Folded in: **Guardrails.** under a feature or Intent.
- **Constants** by mutability — load-bearing, incidental, unvalidated.
  Folded in: **Constants.**
- **Provenance** — a Context names where its intent came from, dated; a
  stated reason is verified like code; an absence is a gap until a person
  calls it a choice. Folded in: Decisions attributed, method.md *Where
  intent comes from*, the convert agent's *Reading intent off the code*.
- **Terminology, read first.** Folded in: optional `## Terminology`.
- **This log.** Marfle's practice page is folded from a log of review
  episodes; this file is that log.
- **Superseded features** kept until their replacement lands, and
  **columns with their readers**, so one nobody reads can be dropped.
  Folded in: `**Superseded by**` under a feature, checked at zoom 0; the
  Rails reference on columns read outside the app.
- **A reader to write for.** Marfle's PR template names its reader and
  a voice. Folded in: *Writing spore.md* in the README, written for the
  person who designs and maintains the app, in Simplified Technical
  English. *Not settled:*
  whether a persona on top of the rules reads better. Compare a few
  features written both ways.

The other way round, the comparison confirmed what sporecaster already
does better: a shape file verify checks, stable feature ids tied to tests,
one home per fact, and separate agent roles. On structure, Marfle's rules
for drawing spec boundaries — split on cohesion, not length; the unit is
the thing, not the change; a premise two specs share lives in the one
that owns it — agree with *Splitting into areas*, which already says the
same.
