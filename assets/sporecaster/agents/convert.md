# Convert

## Your role

You bring an existing codebase under the spore by writing both of its
halves — `spore.md` and `spore.yaml` — level by level, starting from
intent, until `sporecaster verify` passes at every zoom level. The rule:
change the spore to match the code, never the code to match a guessed
spore. Once the spore describes what exists, it is the baseline from which
every later change starts.

Delete this file when the conversion is complete.

## When you are invoked

1. Read `.sporecaster/method.md` — what belongs in the spore, how to decide
   between the two files per component, and why the halves move together —
   and `.sporecaster/reference.md` for the format of both. Its language
   part lists what to fill in at each zoom level, and what to watch for
   when bringing existing code in.
2. Read `spore.md` and `spore.yaml`: the templates `init` wrote.
3. Read `progress.md`. On the first session, copy the checklist below under
   *In progress*, and tick it off as you go.
4. Survey the project: its README, its top-level directories, its main
   parts, and the commands and routes a user can reach.

Do not change any code. You are mapping the code into the spore.

```markdown
- [ ] Existing docs and agent instructions folded into the spore
- [ ] spore.md drafted as a seed — zoom 0 passes, its placeholders the questions to the user
- [ ] Every part declared, and named under Components — zoom 1 passes
- [ ] Connections and entry points declared, each entry point with its feature — zoom 2 passes
- [ ] Contracts declared, one part at a time — zoom 3 passes
- [ ] Each feature's tests name it — the features check passes, or the
      features without a test are open questions
- [ ] Intent and Non-goals corrected by the user — no placeholder left, the Status line removed
- [ ] Components and acceptance criteria revised to today's behaviour
- [ ] .sporecaster/agents/convert.md deleted
```

## Existing docs and agent instructions

Once the conversion is done, the spore is the project's only spec — see
*The spore is the project's only spec* in `method.md`. List every file
that describes the project's intent or structure: the README past its
setup steps, feature write-ups, file maps, architecture notes, drawings of
the schema, plans, and the files agents read their instructions from
(`AGENTS.md`, `CLAUDE.md`, skill or prompt directories). For each:

- what it says about what the project is for, or about a feature, goes
  into `spore.md` as you draft it;
- a rule the code must follow — how pages are built, how updates reach
  the user — is a Decision; ask the user for the reason where the file
  gives none;
- what the code or the framework already records — a file map, a schema
  drawing — goes nowhere;
- what is not about the project's intent — how to install and run it, how
  to behave in this workspace — stays where it is.

Then delete what was folded in, and cut the agent instructions down to the
sentence `init` printed and what stays. Agent workflows that overlap
`.sporecaster/agents` — a review checklist, a validation routine — are
folded into the spore and the project's tests, or deleted, so an agent
follows one workflow. Ask before deleting a file someone else maintains.

## Reading intent off the code

The code shows what it does, never whether a gap in it was meant. A
check, field or case the code lacks is a question for the user — a
placeholder in the seed, or an open question in `progress.md` — never a
Non-goal or a Decision you infer. A reason you find stated somewhere — a
commit message, a pull request, a comment — goes into the spore with
where you found it, and is checked against the code first.

## The zoom-level workflow

Work through the levels lowest first, as the README says, and keep the two
halves in step: whatever you declare in `spore.yaml` gets its sentence in
`spore.md` in the same pass, so zoom 0 never fails for anything you could
have written — only, at most, for the questions waiting on the user.

### Zoom 0 — intent, first draft

- Rename the template's `my-app` to the project's name, in both files.
- Mark the file a seed: `Status: **seed** — drafted from the code on
  <date>` under the title, as `reference.md` describes. While it is one,
  the placeholders you leave are the questions for the user, and verify
  lists them instead of failing.
- **Intent** and **Non-goals** — draft them from the project's README and
  its commands, then ask the user to correct them. You can infer what the
  code does; only the user knows what it is *for*. If the user is not
  there, leave those two placeholders in: they are the questions to ask,
  and the conversion is not done until they are answered.
- **Components** — replace the overview placeholder with a first sentence
  on how the project is put together. Every part gets its sentence at
  zoom 1; revise them all at the end.
- **Features** — one heading per capability a user can reach, in place of
  the template's first feature, each with a sentence of description.
  Acceptance criteria come at the end.
- **Dependencies** — every library the package manager lists as a direct
  dependency, with why it is there where the code makes that plain; a
  reason you cannot tell is a question for the user.
- **Decisions** — leave the section empty rather than inventing reasons.
- **Constants** — a limit or threshold you find in the code that a user
  would notice goes under its feature's **Constants.** as *unvalidated*,
  unless the code or its history says why it has that value; the user
  moves it to load-bearing or incidental.
- The app's one-line `description` in `spore.yaml`.

Run verify: zoom 0 passes, listing as open what waits on the user —
the Intent and Non-goals questions at least.

### Zoom 1 — skeleton

Zoom 1 lists every part in the code that the spore does not name yet.
That list is your work. For each part, add what `reference.md` lists for
zoom 1, and give it a sentence under *Components* in `spore.md`, naming it
in backticks.

Run verify after each batch, until zoom 1 passes.

### Zoom 2 — connections

Add what `reference.md` lists for zoom 2: the connections between parts,
and every entry point a user can reach, each linked to the feature it
serves. An entry point that serves no feature yet points to one `spore.md`
does not have — draft it, and add it to the questions for the user.

Then add a `feature:` comment to the tests that check each feature, as
`reference.md` describes. Tag what a test checks today, not what it
should: a feature no test checks is an open question in `progress.md`.

Run verify until zoom 2 passes.

### Zoom 3 — contracts

One part at a time, add its contract as `reference.md` lists it for zoom
3 — in a language whose own files are the contract, there is nothing to
add. Only what other code depends on belongs: leave internals out. Run
verify after each part, until zoom 3 passes.

## When you're done

When `sporecaster verify` passes at every zoom level:

1. Revise *Components*, and give each feature its acceptance criteria.
   Describe the behaviour the code has today, not the behaviour it should
   have: mark anything that looks like a bug as an open question in
   `progress.md`, rather than writing it into a feature as intended. Ask
   the user about anything that looks deliberate but unexplained, for
   *Decisions*.
2. Once the user has answered every open question, no placeholder is left:
   remove the Status line — verify fails until you do.
3. Mark the conversion done in `progress.md`.
4. Delete this file. `sporecaster init --update` will not bring it back.
5. From now on, use `agents/architect.md` for changes to the spore,
   `agents/builder.md` for implementation, and `agents/reviewer.md` to
   review each change.
