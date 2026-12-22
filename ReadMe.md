# Sporecaster

> Sporecaster defines what your codebase is for and what shape it has, and verifies it holds — giving AI agents the context to keep it growing without becoming messy and unmaintainable. Spore and code agree at all times — and when they don't, you check the spore first.

---

## What it is

Sporecaster is a spec-driven workflow for building software with AI agents. Instead of pointing an AI at your code and hoping for the best, you write the **spore** first, and everything follows from it.

A spore is two files:

- **`spore.md`** — the *intent*: what the app is for, its components, its features with acceptance criteria, and the decisions behind them. Prose that a human reviews.
- **`spore.yaml`** — the *shape*: the parts of the code, their contracts and connections, the entry points and the flows, precisely enough for a script to check.

The codebase is what grows from them. Sporecaster keeps all three in step.

---

## How it works

**1. Write the intent.** `spore.md` states what the app is for, what it is made of, and what each feature does for its user.

**2. Define the shape.** `spore.yaml` declares the parts of the code and how they connect. Every command and flow names the feature it serves in `spore.md`. Where a framework already records its shape — Rails's routes, models and schema — nothing is copied: verify reads the framework's own record and links it to `spore.md`.

When `spore.md` no longer reads in one sitting, it splits by area: `spore/<area>.md` and `.yaml` beside the root pair, so an agent reads the root and the area it works in. This repo's own spore is split that way.

Each fact lives in one of the two, decided per component: a library whose contracts other code depends on is mostly shape, in `spore.yaml`; a page or a business rule is mostly intent, in `spore.md`. The rule is in [the README every agent reads](assets/sporecaster/README.md#rules), the reasoning in [method.md](assets/sporecaster/method.md).

**3. Verify it holds.** `sporecaster verify` checks that the code matches `spore.yaml` — every part declared, how the parts depend on each other, the entry points, the contracts — and that the two files still link up: every part described in `spore.md`, every entry point and flow tied to a documented feature, no template placeholder left.

A green verify means the shape is intact. It does not mean the code is correct: verify checks shape, tests check behaviour. Both are necessary.

**4. Grow with agents.** `init` prints one sentence for you to add to the file your agents read — `AGENTS.md`, `CLAUDE.md` or another — pointing them to `.sporecaster/README.md`, which gives them the rules and the instructions for their task:

| Agent | Role |
|---|---|
| **Architect** | Shapes the spore, from intent down to contracts |
| **Builder** | Implements the spore in code |
| **Debugger** | Fixes failures without drifting from the spore |
| **Reviewer** | Checks each change for drift between intent, shape and behaviour that verify cannot see |
| **Convert** | Brings an existing codebase under a spore |

The instructions are plain markdown, so they work with any agent tool that reads an instructions file.

---

## Getting started

```
sporecaster init --new --language golang        # a new project: golang or rails
sporecaster init --existing --language rails    # an existing codebase
sporecaster verify
sporecaster inspect                             # web view at http://127.0.0.1:7171
```

`init` writes the files your project owns — `spore.md`, `spore.yaml`, `progress.md` — only when they are missing, and never writes your agent files: it prints the sentence to add, or says which file already has it. The templates leave `{{placeholders}}`, and `verify` lists every one still to fill in. Everything else goes under `.sporecaster/`, which belongs to sporecaster:

```
.sporecaster/
  README.md      every agent reads this first: the rules, the words, the commands, which agent for which task
  method.md      the reasoning, read by the agents that shape or review the spore
  reference.md   the format of spore.md and of spore.yaml for your project's language
  agents/        architect, builder, debugger, reviewer (and convert while converting)
```

```
sporecaster init --update    # refresh .sporecaster/ after upgrading sporecaster
```

Verify reads the code through the language's own toolchain, the way a build does, so it needs what building the project needs — for Go, the `go` command; for Rails, Ruby and the app's bundle, since it boots the app in its test environment.

In this repo, the shipped files live in `assets/`; the repo's own `.sporecaster/` is generated from them.

---

## Status

Early and experimental. Go is supported. Rails links the app's own records to `spore.md`: every model named under *Components*, every route served by a feature, every gem listed under *Dependencies*; what it does not check yet belongs in `spore.md`.

---

## Roadmap

- **Feature tests** — verify that every feature in `spore.md` is referenced by at least one test.
- **Flow checks** — verify that a flow's package sequence is consistent with the import graph; generate integration test stubs from flows.
- **Rails support** — background jobs, mailers and the controllers' authentication guards, after the routes, models and gems that are checked today. Views stay in `spore.md`.
- **Go dependencies** — the modules `go.mod` requires, checked against *Dependencies* in `spore.md` like Rails's gems.

---

*Cast the spore. Grow the codebase.*
