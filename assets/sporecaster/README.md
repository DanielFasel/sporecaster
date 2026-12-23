# Sporecaster

This project is built from a **spore**: a spec in two files that the code
is kept in line with.

- **`spore.md`** — the *intent*: what the app is for, its components, its
  features with acceptance criteria, and the decisions behind them. Prose,
  reviewed by people. Where intent and behaviour are decided.
- **`spore.yaml`** — the *shape*: the parts of the code with their
  contracts and connections, and the entry points — what the language's
  own files do not already record. Where shape is decided. `sporecaster
  verify` checks the code against it, and links what a framework records
  about itself, such as Rails's routes and models, to `spore.md`.

The spore and the code agree at all times. When they don't, check from the
top down — `spore.md`, then `spore.yaml`, then the code — and fix the first
level that is wrong; the levels below follow it. Neither side is right by
default. But deciding that the spore is wrong — a change of intent or of a
contract — is a person's call, recorded under *Decisions* in `spore.md`;
fixing code to match a spore that is right is routine.

## Rules

- Read `spore.md`, `spore.yaml` and `progress.md` before changing anything.
  In a spore split into areas, read the root pair and the pair of each
  area your change touches — `spore/<area>.md` and `.yaml` — not every
  area.
- Run `sporecaster verify` after every change. It must pass.
- Adding a part or a dependency, or changing a contract, a connection or
  an entry point, means changing the spore in the same change.
  `reference.md` says where each lives in this project's language.
- Changing behaviour a user would notice means changing its feature in
  `spore.md` in the same change.
- Each fact has one home:

  | Would a reviewer care if it changed silently? | Can a script check it? | Home |
  |---|---|---|
  | yes | yes | `spore.yaml` — or, where the framework records it in a file verify reads, that file, linked from `spore.md` |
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

## Writing spore.md

`spore.md` is written for the person who designs and maintains the app.
Their knowledge of code can vary. So introduce a more complex concept
before you use it.

Write as a teacher. Do not compress. Use ASD-STE100 Simplified Technical
English (STE).

Acceptance criteria, guardrails and constants stay short lists. Intent,
the opening of each feature and the reasons in *Decisions* are prose. In
prose, walk the reader from the problem to the answer.

`spore.yaml` is for verify and the builder. These rules do not apply to it.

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
- **Part** — a unit of code the spore names, with its contract and
  connections: a package in Go, declared in `spore.yaml`; in
  Rails, a model, or a class in a directory the app added under `app/`,
  such as a service, named in `spore.md`. `reference.md` says what the parts are in
  this project's language, and what to write for them at each zoom level.
- **Component** — a piece of the system as `spore.md` describes it; it
  maps to one or more parts, or to none.
- **Area** — a part of the product with a pair of its own,
  `spore/<area>.md` and `spore/<area>.yaml`, once the spore is split; the
  root `spore.md` lists them under *Areas*.
- **Entry package** — in a language whose spore declares packages, a
  package a program starts in (`kind: entry`); in Go, a `main` package. One
  per program — one per binary a module builds; a library has none.
- **Feature** — a capability someone would notice if it disappeared. Each
  has a heading `### <id>: <title>` in `spore.md`; the id is stable, and
  `spore.yaml` and tests refer to it; each test names the
  feature it checks in a `feature:` comment, and verify checks that every
  feature has one.
- **Entry point** — a way in for a user: a CLI command or an HTTP route.
  **Flow** — what happens when one is used, under its feature in
  `spore.md`. Where the language has them, `spore.yaml` adds the
  checkable mapping.
- **Seed** — a `spore.md` file still being written, marked
  `Status: **seed**` under its title; its placeholders are its open
  questions, which verify lists instead of failing on them. A seed with no
  placeholder left is complete and loses the line.
- **First loop** — the smallest path through the app that proves it works
  end to end. It is built first.
- **Zoom levels** — the depth verify reports at, shallowest first. Fix the
  lowest failing level first:

  | Level | Checks | A failure means |
  |---|---|---|
  | 0 intent | `spore.md` exists and links up with `spore.yaml`, and no template placeholder is left outside a seed | a missing `spore.md`, a part not described, an entry point or flow without a documented feature, or a template not yet filled in — a spore problem, for the architect |
  | 1 skeleton | every part the spore names exists, and the code has none the spore leaves out | something was moved, renamed, never created, or added without a decision |
  | 2 connections | how the parts connect and how users reach them: imports, entry points, process exits and errors in Go; which feature serves each route, and valid associations, in Rails | the dependency graph has drifted, or an entry point or dependency changed without a decision |
  | 3 contracts | the detail of each contract: exported names and signatures in Go; nothing in Rails, whose model files and schema are the contract | a contract changed in the code or in `spore.yaml` but not both |

  Verify heads each level with exactly what it checks in this project's
  language.
