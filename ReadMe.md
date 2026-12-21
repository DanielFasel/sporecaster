# Sporecaster

> The Sporecaster defines the shape of your codebase and verifies it holds — giving AI agents the context to keep it growing without becoming messy and unmaintainable. Your spore is the single source of truth. The code follows.

---

## What it is

The Sporecaster is a spec-driven AI workflow for software development. Instead of pointing an AI at your code and hoping for the best, you define the architecture first — in a file called a **spore** — and everything flows from that.

The spec has two halves. `architecture.md` describes what the application is for, its components and its features, in prose a human reviews. `spore.yaml` describes its shape — packages, how they connect, what flows between them — precisely enough for a script to check. The codebase is what grew from them. Sporecaster keeps all three in sync.

---

## How it works

**1. Write the intent**
`architecture.md` states what the app is for, its main components, and its features with their acceptance criteria. This is the half a human reviews.

**2. Define your spore**
A `spore.yaml` file at the root of your project defines the intended shape — packages, channels, dependencies, and structure. Every command, route and flow names the feature it serves. This is the truth your code's shape must reflect.

Not everything belongs in the spore. A fact a reviewer cares about and a script can check goes in the spore; one a script cannot check goes in the architecture document. Decided per component — a Go core package is spore-heavy, a Rails page lives in the document. See `about_spore.md`.

**3. Verify it holds**
Sporecaster checks that the actual codebase matches the spore — package declarations, channel ownership, import structure — and that the spore and the architecture document still link up: every package described, every entry point and flow tied to a documented feature. If something drifts, it gets flagged.

A green verify means the architecture is correct. It does not mean the code is correct. Verify checks shape; tests check behaviour. Both are necessary.

**4. Grow with agents**
A set of AI agent personalities use the spore as their primary context. They understand the intended architecture before touching a single file.

| Agent | Role |
|---|---|
| **Architect** | Evolves the spore, proposes structural changes |
| **Builder** | Implements features within the defined structure |
| **Debugger** | Diagnoses issues with full architectural context |
| **Reviewer** | Checks each change for drift between intent, shape and behaviour that verify cannot see |

---

## Status

Early and experimental. Currently targeting Go projects. The goal is to expand to multiple languages — starting with Ruby on Rails.

A web visualiser (`sporecaster inspect`) lets you explore packages, their connections, and exports interactively.

---

## Roadmap

- **Tests** — declare test coverage per package in `spore.yaml`; verify that test files exist and cover declared exports. Tests are the behavioural counterpart to structural verification: verify checks shape, tests check that the shape does what it should.
- **Feature tests** — verify that every feature in `architecture.md` is referenced by at least one test.
- **Flow checks** — verify that a flow's package sequence is consistent with the import graph; generate integration test stubs from flows.
- **Rails support** — extend verify checks to cover Rails conventions.

---

*Cast the architecture. Grow the codebase.*
