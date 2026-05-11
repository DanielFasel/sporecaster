# Sporecaster

> The Sporecaster defines the shape of your codebase and verifies it holds — giving AI agents the context to keep it growing without becoming messy and unmaintainable. Your spore is the single source of truth. The code follows.

---

## What it is

The Sporecaster is a spec-driven AI workflow for software development. Instead of pointing an AI at your code and hoping for the best, you define the architecture first — in a file called a **spore** — and everything flows from that.

The spore describes your application: its packages, how they connect, what flows between them. The codebase is what grew from it. Sporecast keeps the two in sync.

---

## How it works

**1. Define your spore**
A `spore.yaml` file at the root of your project defines the intended architecture — packages, channels, dependencies, and structure. This is the truth your code must reflect.

**2. Verify it holds**
Sporecast checks that the actual codebase matches the spore. Package declarations, channel ownership, import structure — if something drifts from the spec, it gets flagged.

A green verify means the architecture is correct. It does not mean the code is correct. Verify checks shape; tests check behaviour. Both are necessary.

**3. Grow with agents**
A set of AI agent personalities use the spore as their primary context. They understand the intended architecture before touching a single file.

| Agent | Role |
|---|---|
| **Architect** | Evolves the spore, proposes structural changes |
| **Builder** | Implements features within the defined structure |
| **Debugger** | Diagnoses issues with full architectural context |

---

## Status

Early and experimental. Currently targeting Go projects. The goal is to expand to multiple languages — starting with Ruby on Rails.

A web visualiser (`sporecaster inspect`) lets you explore packages, their connections, and exports interactively.

---

## Roadmap

- **Tests** — declare test coverage per package in `spore.yaml`; verify that test files exist and cover declared exports. Tests are the behavioural counterpart to structural verification: verify checks shape, tests check that the shape does what it should.
- **Flows** — describe user-visible actions as sequences of package interactions in `spore.yaml`; verify that flows are consistent with the import graph; use flow descriptions as the source for integration test stubs.
- **Rails support** — extend verify checks to cover Rails conventions.

---

*Cast the architecture. Grow the codebase.*
