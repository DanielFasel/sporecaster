# Sporecaster

> Sporecaster defines what your codebase is for and what shape it has, and verifies it holds — giving AI agents the context to keep it growing without becoming messy and unmaintainable. Your spore is the single source of truth. The code follows.

---

## What it is

Sporecaster is a spec-driven workflow for building software with AI agents. Instead of pointing an AI at your code and hoping for the best, you write the **spore** first, and everything follows from it.

A spore is two files:

- **`spore.md`** — the *intent*: what the app is for, its components, its features with acceptance criteria, and the decisions behind them. Prose that a human reviews.
- **`spore.yaml`** — the *shape*: packages, public contracts, imports, entry points and flows, precisely enough for a script to check.

The codebase is what grows from them. Sporecaster keeps all three in step.

---

## How it works

**1. Write the intent.** `spore.md` states what the app is for, what it is made of, and what each feature does for its user.

**2. Define the shape.** `spore.yaml` declares the packages and how they connect. Every command, route and flow names the feature it serves in `spore.md`.

Not every fact belongs in both. A fact a reviewer cares about and a script can check goes in `spore.yaml`; one a script cannot check goes in `spore.md`. This is decided per component — a Go core package is shape-heavy, a Rails page lives in `spore.md`.

**3. Verify it holds.** `sporecaster verify` checks that the code matches `spore.yaml` — package declarations, imports, public contracts, goroutines and channels — and that the two files still link up: every package described in `spore.md`, every entry point and flow tied to a documented feature.

A green verify means the shape is intact. It does not mean the code is correct: verify checks shape, tests check behaviour. Both are necessary.

**4. Grow with agents.** `AGENTS.md` points every agent at the spore and at the instructions for its task:

| Agent | Role |
|---|---|
| **Architect** | Shapes the spore, from intent down to contracts |
| **Builder** | Implements packages from the spore |
| **Debugger** | Fixes failures without drifting from the spore |
| **Reviewer** | Checks each change for drift between intent, shape and behaviour that verify cannot see |
| **Convert** | Brings an existing codebase under a spore |

The instructions are plain markdown, so they work with any agent tool that reads `AGENTS.md`.

---

## Getting started

```
sporecaster init --new --language golang        # a new project
sporecaster init --existing --language golang   # an existing codebase
sporecaster verify
sporecaster inspect                             # web view at http://localhost:7171
```

`init` writes the files your project owns — `spore.md`, `spore.yaml`, `AGENTS.md`, `progress.md` — and never overwrites them. The method, the agents and the language reference go under `.sporecaster/`, which belongs to sporecaster:

```
sporecaster init --update    # refresh .sporecaster/ after upgrading sporecaster
```

The method and its glossary are in `.sporecaster/method.md` (in this repo, `assets/method.md`).

---

## Status

Early and experimental. Go is supported. Rails is the next target; until it has real checks, a Rails spore fails verify with "not implemented" rather than passing.

---

## Roadmap

- **Checker tests** — fixture projects that exercise every Go check.
- **Feature tests** — verify that every feature in `spore.md` is referenced by at least one test.
- **Flow checks** — verify that a flow's package sequence is consistent with the import graph; generate integration test stubs from flows.
- **Rails support** — checks for Rails conventions: routes, models and associations, service objects.

---

*Cast the spore. Grow the codebase.*
