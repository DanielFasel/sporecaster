# Sporecaster

This project is built from a **spore**: a spec in two files that the code
is kept in line with.

- **`spore.md`** — the *intent*: what the app is for, its components, its
  features with acceptance criteria, and the decisions behind them. Prose,
  reviewed by people. Where intent and behaviour are decided.
- **`spore.yaml`** — the *shape*: the parts of the code — packages, or
  models — with their contracts and connections, the entry points, the
  flows. Where shape is decided. `sporecaster verify` checks the
  code against it.

The spore and the code agree at all times. When they don't, check from the
top down — `spore.md`, then `spore.yaml`, then the code — and fix the first
level that is wrong; the levels below follow it. Neither side is right by
default. But deciding that the spore is wrong — a change of intent or of a
contract — is a person's call, recorded under *Decisions* in `spore.md`;
fixing code to match a spore that is right is routine.

## Rules

- Read `spore.md`, `spore.yaml` and `progress.md` before changing anything.
- Run `sporecaster verify` after every change. It must pass.
- Adding a part `spore.yaml` declares — a package, a model, a dependency —
  or changing a contract, a connection or an entry point, means changing
  `spore.yaml` in the same change. `reference.md` lists what it declares
  in this project's language.
- Changing behaviour a user would notice means changing its feature in
  `spore.md` in the same change.
- Each fact has one home:

  | Would a reviewer care if it changed silently? | Can a script check it? | Home |
  |---|---|---|
  | yes | yes | `spore.yaml` |
  | yes | no | `spore.md`, and a test where behaviour can be tested |
  | no | — | the code |

- Before you stop, update `progress.md`, in the sections it has.
- Do not edit `.sporecaster/` by hand: `sporecaster init --update` replaces
  it.

## Which instructions to follow

| Task | Read |
|---|---|
| Shape a new project or feature, or change the spore | `agents/architect.md` |
| Implement the spore in code | `agents/builder.md` |
| Find and fix a failure | `agents/debugger.md` |
| Review a change | `agents/reviewer.md` |
| Bring existing code under the spore (only while the file exists) | `agents/convert.md` |

Paths are relative to `.sporecaster/`. Also there:

- `reference.md` — the format of `spore.md` and of `spore.yaml` in this
  project's language, and what verify checks in each.
- `method.md` — why the method works this way, and how to decide, per
  component, which file a part of the system belongs in. The architect,
  reviewer and convert instructions say when to read it.

## Commands

```
sporecaster verify [path]   # check the code against the spore (default ./spore.yaml)
sporecaster inspect [path]  # web view of the spore and verify results at http://127.0.0.1:7171
sporecaster init --update   # refresh .sporecaster/ after upgrading sporecaster
```

## Words

- **Spore** — the two files together. **Intent** lives in `spore.md`,
  **shape** in `spore.yaml`; **behaviour** is what the code does, checked
  by tests.
- **Component** — a part of the system as `spore.md` describes it; it maps
  to one or more **packages** or **models** in `spore.yaml`, or to none.
  The agent instructions say *package*; in a spore that declares models,
  read *model*, and declare only what `reference.md` lists for this
  language.
- **Entry package** — in a language whose spore declares packages, a
  package a program starts in (`kind: entry`); in Go, a `main` package. One
  per program — one per binary a module builds; a library has none.
- **Feature** — a capability someone would notice if it disappeared. Each
  has a heading `### <id>: <title>` in `spore.md`; the id is stable, and
  `spore.yaml` and tests refer to it.
- **Entry point** — a way in for a user: a CLI command or an HTTP route.
  **Flow** — what happens when one is used: behaviour in `spore.md`, the
  checkable mapping in `spore.yaml`.
- **First loop** — the smallest path through the app that proves it works
  end to end. It is built first.
- **Zoom levels** — the depth verify reports at, shallowest first. Fix the
  lowest failing level first:

  | Level | Checks | A failure means |
  |---|---|---|
  | 0 intent | `spore.md` exists and links up with `spore.yaml`, and no template placeholder is left | a missing `spore.md`, a package or model not described, an entry point or flow without a documented feature, or a template not yet filled in — a spore problem, for the architect |
  | 1 skeleton | every declared part exists — packages, or models — and the code has none the spore lacks | something was moved, renamed, never created, or added without a decision |
  | 2 connections | how the parts connect and how users reach them: imports, entry points, process exits and errors in Go; relations, routes and gems in Rails | the dependency graph has drifted, or an entry point or dependency changed without a decision |
  | 3 contracts | the detail of each contract: exported names and signatures in Go, a model's fields in Rails | a contract changed in the code or in `spore.yaml` but not both |

  Verify heads each level with exactly what it checks in this project's
  language.
