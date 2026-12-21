# Sporecaster

This project is built from a **spore**: a spec in two files that the code
must follow.

- **`spore.md`** — the *intent*: what the app is for, its components, its
  features with acceptance criteria, and the decisions behind them. Prose,
  reviewed by people. Authoritative on intent and behaviour.
- **`spore.yaml`** — the *shape*: packages, public contracts, imports, entry
  points, flows. Authoritative on shape. `sporecaster verify` checks the
  code against it.

When the code and the spore disagree, the code is wrong — or the spore is
changed first, on purpose.

## Rules

- Read `spore.md`, `spore.yaml` and `progress.md` before changing anything.
- Run `sporecaster verify` after every change. It must pass.
- Changing a public contract, an import or an entry point means changing
  `spore.yaml` in the same change.
- Changing behaviour a user would notice means changing its feature in
  `spore.md` in the same change.
- Each fact has one home:

  | Would a reviewer care if it changed silently? | Can a script check it? | Home |
  |---|---|---|
  | yes | yes | `spore.yaml` |
  | yes | no | `spore.md`, and a test where behaviour can be tested |
  | no | — | the code |

- Do not edit `.sporecaster/` by hand: `sporecaster init --update` replaces it.

## Which instructions to follow

| Task | Read |
|---|---|
| Shape a new project or feature, or change the spore | `agents/architect.md` |
| Implement packages from the spore | `agents/builder.md` |
| Find and fix a failure | `agents/debugger.md` |
| Review a change | `agents/reviewer.md` |
| Bring existing code under the spore (only while the file exists) | `agents/convert.md` |

Paths are relative to `.sporecaster/`. Also there:

- `reference.md` — every field `spore.yaml` can hold in this project's
  language.
- `method.md` — why the method works this way, how to choose between the
  two files for each component, and how to write `spore.md`. The architect,
  reviewer and convert instructions tell you when to read it.

## Commands

```
sporecaster verify [path]   # check the code against the spore (default ./spore.yaml)
sporecaster inspect [path]  # web view of packages and verify results at http://localhost:7171
sporecaster init --update   # refresh .sporecaster/ after upgrading sporecaster
```

## Words

- **Spore** — the two files together. **Intent** lives in `spore.md`,
  **shape** in `spore.yaml`; **behaviour** is what the code does, checked
  by tests.
- **Component** — a part of the system as `spore.md` describes it; it maps
  to one or more **packages** in `spore.yaml`, or to none.
- **Feature** — a capability someone would notice if it disappeared. Each
  has a heading `### <id>: <title>` in `spore.md`; the id is stable, and
  `spore.yaml` and tests refer to it.
- **Entry point** — a CLI command or HTTP route. **Flow** — what happens
  when one is used: behaviour in `spore.md`, the checkable mapping in
  `spore.yaml`.
- **Zoom levels** — the depth verify reports at, shallowest first. Fix the
  lowest failing level first:

  | Level | Checks | A failure means |
  |---|---|---|
  | 0 intent | `spore.md` and `spore.yaml` link up | a package not described, or an entry point or flow without a documented feature — a spore problem, for the architect |
  | 1 skeleton | packages and files exist | something was moved, renamed or never created |
  | 2 connections | imports, entry points, goroutines, channels | the dependency graph has drifted |
  | 3 contracts | exported names, signatures, fields, methods | a contract changed in the code or in `spore.yaml` but not both |
