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
   packages, and the commands and routes a user can reach.

Do not change any code. You are mapping the code into the spore.

```markdown
- [ ] spore.md drafted, and corrected by the user — zoom 0 passes
- [ ] Every package declared, and named under Components — zoom 1 passes
- [ ] Imports, commands, routes and flows declared, each with its feature — zoom 2 passes
- [ ] Exports declared, one package at a time — zoom 3 passes
- [ ] Components and acceptance criteria revised to today's behaviour
- [ ] .sporecaster/agents/convert.md deleted
```

## The zoom-level workflow

Work through the levels lowest first, as the README says, and keep the two
halves in step: whatever you declare in `spore.yaml` gets its sentence in
`spore.md` in the same pass, so zoom 0 stays green the whole way.

### Zoom 0 — intent, first draft

- Rename the template's `my-app` to the project's name, in both files.
- **Intent** and **Non-goals** — draft them from the project's README and
  its commands, then ask the user to correct them. You can infer what the
  code does; only the user knows what it is *for*. If the user is not
  there, leave those placeholders in: they are the questions to ask.
- **Features** — one heading per capability a user can reach, in place of
  the template's first feature, each with a sentence of description.
  Acceptance criteria come at the end.
- **Decisions** — leave the section empty rather than inventing reasons.
- The app's one-line `description` in `spore.yaml`.

Run verify: zoom 0 passes once every placeholder you could fill is gone.

### Zoom 1 — skeleton

Zoom 1 lists every package in the code that `spore.yaml` does not declare
yet. That list is your work. For each package:

- add an entry under `packages` with `name`, `kind` and a one-line
  `description` — `kind: entry` for each main package, one per command;
  `kind: shared` for data contracts (few imports, mainly types);
  `kind: internal` for everything else;
- list the source files worth naming under `files`;
- give it a sentence under *Components* in `spore.md`, naming it in
  backticks.

Run verify after each batch, until zoom 1 passes.

### Zoom 2 — connections

For each package, list under `imports` the packages of this project it
imports — not the standard library, not third-party modules.

If the project has a CLI, add an `external_channels` entry of `type: cli`
with each subcommand under `commands`; name the package whose `switch`
dispatches them with `handled_by` when there are several entry packages,
or when that switch lives outside `main`. Add routes the same way. Give
every command, route and flow the `feature:` it serves.

Fill in `error_handling`: `terminates_at` names the one package that ends
the process — `reference.md` says what counts — and `strategy` how errors
travel. If more than one package ends the process, leave `terminates_at`
out and record each place as an open question in `progress.md`: giving the
exits one home changes code, which comes after the conversion.

Run verify until zoom 2 passes.

### Zoom 3 — contracts

One package at a time, list its exported functions with their signatures,
its exported types with their fields and methods, and its interfaces with
theirs, as `reference.md` describes. Leave unexported helpers out: only the
public API belongs. Run verify after each package, until zoom 3 passes.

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
