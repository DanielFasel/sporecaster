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
- [ ] spore.md drafted — zoom 0 fails at most for the questions to the user
- [ ] Every part declared, and named under Components — zoom 1 passes
- [ ] Connections and entry points declared, each entry point with its feature — zoom 2 passes
- [ ] Contracts declared, one part at a time — zoom 3 passes
- [ ] Intent and Non-goals corrected by the user — zoom 0 passes
- [ ] Components and acceptance criteria revised to today's behaviour
- [ ] .sporecaster/agents/convert.md deleted
```

## The zoom-level workflow

Work through the levels lowest first, as the README says, and keep the two
halves in step: whatever you declare in `spore.yaml` gets its sentence in
`spore.md` in the same pass, so zoom 0 never fails for anything you could
have written — only, at most, for the questions waiting on the user.

### Zoom 0 — intent, first draft

- Rename the template's `my-app` to the project's name, in both files.
- **Intent** and **Non-goals** — draft them from the project's README and
  its commands, then ask the user to correct them. You can infer what the
  code does; only the user knows what it is *for*. If the user is not
  there, leave those two placeholders in: they are the questions to ask,
  the only zoom 0 failures to carry on with, and the conversion is not
  done until they are answered.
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
- The app's one-line `description` in `spore.yaml`.

Run verify: zoom 0 now fails, at most, for the Intent and Non-goals
questions.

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
2. Mark the conversion done in `progress.md`.
3. Delete this file. `sporecaster init --update` will not bring it back.
4. From now on, use `agents/architect.md` for changes to the spore,
   `agents/builder.md` for implementation, and `agents/reviewer.md` to
   review each change.
