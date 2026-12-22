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
   and `.sporecaster/reference.md` for the format of both.
2. Read `spore.md` and `spore.yaml`: the templates `init` wrote.
3. Read `progress.md`. On the first session, copy the checklist below under
   *In progress*, and tick it off as you go.
4. Survey the project: its README, its top-level directories, its main
   packages or models, and the commands and routes a user can reach.

Do not change any code. You are mapping the code into the spore.

```markdown
- [ ] spore.md drafted — zoom 0 fails at most for the questions to the user
- [ ] Every package or model declared, and named under Components — zoom 1 passes
- [ ] Connections, commands, routes and flows declared, each with its feature — zoom 2 passes
- [ ] Contracts declared, one package or model at a time — zoom 3 passes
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
  on how the project is put together, and give the entry package's line
  what it receives and where it hands off. Every other package gets its
  sentence at zoom 1; revise them all at the end.
- **Features** — one heading per capability a user can reach, in place of
  the template's first feature, each with a sentence of description.
  Acceptance criteria come at the end.
- **Decisions** — leave the section empty rather than inventing reasons.
- The app's one-line `description` in `spore.yaml`.

Run verify: zoom 0 now fails, at most, for the Intent and Non-goals
questions.

### Zoom 1 — skeleton

Zoom 1 lists every package in the code that `spore.yaml` does not declare
yet. That list is your work. For each package:

- add an entry under `packages` with `name`, `kind` and a one-line
  `description` — `kind: entry` for each main package;
  `kind: shared` for data contracts (few imports, mainly types);
  `kind: internal` for everything else;
- list the source files worth naming under `files`;
- give it a sentence under *Components* in `spore.md`, naming it in
  backticks.

In a Rails app, zoom 1 lists the models instead: add each under `models`
with its `name`, give it a sentence under *Components*, and leave its
`fields` and `relations` for later zooms. Zoom 1 also fails until the app
boots — `reference.md` says what verify needs to run it.

Run verify after each batch, until zoom 1 passes.

### Zoom 2 — connections

For each package, list under `imports` the packages of this project it
imports — not the standard library, not third-party modules.

If the project has a CLI, add an `external_channels` entry of `type: cli`
with each subcommand under `commands`, and `handled_by` where `reference.md`
requires it or where the `switch` that dispatches them lives outside the
entry package. Add routes the same way. Give every command, route and flow
the `feature:` it serves.

Fill in `error_handling`: `terminates_at` names where the process may end —
`main` covers every entry package, and `reference.md` says what counts as
ending it — and `strategy` how errors travel. If a package other than the
entry packages ends the process, leave `terminates_at` out and record each
place as an open question in `progress.md`: giving the exits one home
changes code, which comes after the conversion.

In a Rails app, zoom 2 asks instead for each model's `relations`, the gems
under `dependencies`, and every route the app's own files draw, one line
each under an `http` channel, with the `feature:` it serves. Many routes
share a feature; a route that serves none points to a feature `spore.md`
does not have yet — draft it, and add it to the questions for the user.

Run verify until zoom 2 passes.

### Zoom 3 — contracts

One package at a time, list its exported functions with their signatures,
its exported types with their fields and methods, and its interfaces with
theirs, as `reference.md` describes. Leave unexported helpers out: only the
public API belongs. In a Rails app, list instead each model's `fields`, the
columns of its table. Run verify after each package or model, until zoom 3
passes.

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
