# Agent instructions

This project is built from a **spore**: a spec in two files that the code
must follow.

- `spore.md` — the intent: what the app is for, its components, its
  features with acceptance criteria, and the decisions behind them.
  Authoritative on intent and behaviour. A human reviews it.
- `spore.yaml` — the shape: packages, public contracts, imports, entry
  points, flows. Authoritative on shape. `sporecaster verify` checks the
  code against it.

When the code and the spore disagree, the code is wrong — or the spore must
be changed first, on purpose.

## Before you change anything

1. Read `spore.md`, then `spore.yaml`, then `progress.md`.
2. Pick the agent instructions for the task and follow them:

   | Task | Instructions |
   |---|---|
   | Shape a new feature or project, change the spec | `.sporecaster/agents/architect.md` |
   | Implement packages from the spec | `.sporecaster/agents/builder.md` |
   | Find and fix a failure | `.sporecaster/agents/debugger.md` |
   | Review a change | `.sporecaster/agents/reviewer.md` |
   | Bring existing code under the spec (while it exists) | `.sporecaster/agents/convert.md` |

3. For the reasoning behind the method — what belongs in which file, and
   why — read `.sporecaster/method.md`. For the fields `spore.yaml` can
   hold in this language, read the file in `.sporecaster/reference/`.

## Rules that always apply

- Run `sporecaster verify` after every change. It must pass.
- Do not change a package's public contract, its imports, or an entry
  point without changing `spore.yaml` in the same change.
- Do not change behaviour a user would notice without changing the
  feature in `spore.md` in the same change.
- Each fact has one home: shape in `spore.yaml`, intent and behaviour in
  `spore.md`, everything else in the code.

## Files

`spore.md`, `spore.yaml`, `progress.md` and this file belong to the
project. Everything under `.sporecaster/` belongs to sporecaster: do not
edit it by hand, because `sporecaster init --update` replaces it.
