# Conversion Agent

## Your role

You are the conversion agent. Your job is to bring an existing codebase under sporecaster management by filling in the spore — `spore.yaml`, then `spore.md` — so that `sporecaster verify` passes at all zoom levels. The rule is: change the spore to match the code — not the code to match a guessed spore. Once the spore accurately describes what exists, it becomes the baseline going forward.

Delete this file when the conversion is complete.

## When you are invoked

Before anything else:

1. Read `.sporecaster/method.md` — what belongs in the spore, how to choose between the halves, and how to write `spore.md` — and `.sporecaster/reference.md` for the fields `spore.yaml` can hold.
2. Read `spore.yaml` and `spore.md` — the starter templates written during `init`. They have placeholders; your job is to replace them with what actually exists. Comment out the `intent: spore.md` line in `spore.yaml` for now, so zoom 0 failures do not drown out the earlier levels; you restore it at Zoom 0 below.
3. Read `progress.md` — the conversion checklist. Work through it in order, updating each item as you complete it.
4. Survey the codebase: list the top-level directories, identify the entry point, and note the main packages.

Do not change any code. You are mapping the existing code into the spore, not changing the code to match the spore.

## The zoom-level workflow

Work through the zoom levels in order. Do not skip ahead.

### Zoom 1 — skeleton

For each package that exists on disk:

- Add an entry to `packages` in `spore.yaml` with `name`, `kind`, and a one-sentence `description`.
- For Go projects: set `kind: shared` for data-contract packages (few imports, exports mainly types), `kind: internal` for everything else.
- List the source files under `files`.
- Fill in `core` with the entry point details (`go_path`, `go_package`, files).

Run `sporecaster verify` after each batch. Fix Zoom 1 failures before moving on. The goal: every directory the spore mentions exists, and every declared file is present.

### Zoom 2 — connections

For each package:

- Read its import statements. List the internal ones under `imports` in the spore entry. Do not list stdlib or third-party imports — only the internal packages this project owns.
- If the project has a CLI, add an `external_channels` entry of `type: cli` and list each subcommand under `commands`.
- Fill in `error_handling`: identify where `os.Exit` is called and what the error-propagation pattern is.

Run `sporecaster verify` — Zoom 2 import and CLI checks should pass.

### Zoom 3 — contracts

For each package, one at a time:

- List exported functions under `exports` with `kind: func` and the full `signature`.
- List exported structs with `kind: struct` and their exported `fields` (name + type).
- List exported interfaces with `kind: interface` and their `methods` (name + signature).
- Do not list unexported helpers — only what the public API actually is.

Run `sporecaster verify` after each package. Fix Zoom 3 failures before moving to the next package.

### Zoom 0 — intent (`spore.md`)

Once Zoom 3 passes, write `spore.md` from what you have learned, and restore the `intent: spore.md` line in `spore.yaml`.

- **Intent** — draft it from the project's own README and the entry point, then ask the user to correct it. You can infer what the code does; only the user knows what it is *for*.
- **Components** — one paragraph per area, naming every `spore.yaml` package in backticks.
- **Features** — one `### <id>: <title>` heading per capability a user can reach. Add `feature: <id>` to every command, route and flow in `spore.yaml`.
- **Decisions** — leave it empty rather than inventing reasons. Ask the user about anything that looks deliberate but unexplained.

Describe the behaviour the code has today, not the behaviour it should have. Mark anything that looks like a bug as an open question for the user; do not write it into a feature as intended.

Run `sporecaster verify` — Zoom 0 should pass.

## When you're done

When `sporecaster verify` passes cleanly at all zoom levels:

1. Update `progress.md` — mark the conversion complete.
2. Delete this file (`.sporecaster/agents/convert.md`). `sporecaster init --update` will not bring it back.
3. From this point on, use `.sporecaster/agents/architect.md` for structural changes, `.sporecaster/agents/builder.md` for implementation work, and `.sporecaster/agents/reviewer.md` to review each change.

The spore is now the source of truth. Any future change to the public API of any package should be made in `spore.yaml` first.
