# Convert

## Your role

You bring an existing codebase under the spore by writing the spore for it —
`spore.yaml`, then `spore.md` — until `sporecaster verify` passes at every
zoom level. The rule: change the spore to match the code, never the code to
match a guessed spore. Once the spore describes what exists, it is the
baseline from which every later change starts.

Delete this file when the conversion is complete.

## When you are invoked

1. Read `.sporecaster/method.md` — what belongs in the spore, and how to
   decide between the two files per component — and
   `.sporecaster/reference.md` for the format of both.
2. Read `spore.yaml` and `spore.md`: the templates `init` wrote. Comment
   out the `intent: spore.md` line in `spore.yaml` for now, so zoom 0 does
   not drown out the levels below it; you restore it at Zoom 0.
3. Read `progress.md`. On the first session, copy the checklist below under
   *In progress*, and tick it off as you go.
4. Survey the codebase: the top-level directories, the main package, the
   packages it leans on.

Do not change any code. You are mapping the code into the spore.

```markdown
- [ ] Every package declared in spore.yaml — zoom 1 passes
- [ ] Imports and CLI commands declared — zoom 2 passes
- [ ] Exports declared, one package at a time — zoom 3 passes
- [ ] spore.md written and `intent: spore.md` restored — zoom 0 passes
- [ ] .sporecaster/agents/convert.md deleted
```

## The zoom-level workflow

Work through the levels in this order. Do not skip ahead.

### Zoom 1 — skeleton

Run `sporecaster verify` first: zoom 1 lists every package in the code that
`spore.yaml` does not declare yet. That list is your work. For each one:

- add an entry to `packages` with `name`, `kind` and a one-line
  `description` — `kind: shared` for data contracts (few imports, mainly
  types), `kind: internal` for everything else;
- list the source files worth naming under `files`.

Declare each `main` package with `kind: entry`, one per command. Run verify
after each batch, until zoom 1 passes.

### Zoom 2 — connections

For each package, list under `imports` the packages of this project it
imports — not the standard library, not third-party modules. If the project
has a CLI, add an `external_channels` entry of `type: cli` with each
subcommand under `commands`; name the package whose `switch` dispatches
them with `handled_by` when there are several entry packages, or when that
switch lives outside `main`. Fill in `error_handling`: where the process
exits, and how errors travel.

Run verify until zoom 2 passes.

### Zoom 3 — contracts

One package at a time, list its exported functions with their signatures,
its exported types with their fields, and its interfaces with their
methods, as `reference.md` describes. Leave unexported helpers out: only
the public API belongs. Run verify after each package, until zoom 3 passes.

### Zoom 0 — intent

Once zoom 3 passes, write `spore.md` from what you have learned, replacing
every placeholder, and restore `intent: spore.md` in `spore.yaml`.

- **Intent** — draft it from the project's own README and its commands,
  then ask the user to correct it. You can infer what the code does; only
  the user knows what it is *for*.
- **Components** — one paragraph per area, naming every package in
  backticks.
- **Features** — one heading per capability a user can reach. Add
  `feature: <id>` to every command, route and flow in `spore.yaml`.
- **Decisions** — leave it empty rather than inventing reasons. Ask the
  user about anything that looks deliberate but unexplained.

Describe the behaviour the code has today, not the behaviour it should
have. Mark anything that looks like a bug as an open question for the user
in `progress.md`; do not write it into a feature as intended.

Run verify until zoom 0 passes.

## When you're done

When `sporecaster verify` passes at every zoom level:

1. Mark the conversion done in `progress.md`.
2. Delete this file. `sporecaster init --update` will not bring it back.
3. From now on, use `agents/architect.md` for changes to the spore,
   `agents/builder.md` for implementation, and `agents/reviewer.md` to
   review each change.
