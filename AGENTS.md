# Agent instructions — sporecaster

Sporecaster is built from its own spore:

- `spore.md` — the intent: what sporecaster is for, its components, its
  features with acceptance criteria, and the decisions behind them.
- `spore.yaml` — the shape: packages, public contracts, imports, entry
  points, flows. `sporecaster verify` checks the code against it.

When the code and the spore disagree, the code is wrong — or the spore must
be changed first, on purpose.

## Before you change anything

1. Read `spore.md`, then `spore.yaml`, then `progress.md`.
2. Read `assets/method.md` for the method and its glossary. Use its words
   with its meanings — in code, output, docs and commit messages.
3. Follow the agent instructions for the task. In this repo they are the
   source files in `assets/agents/` — there is no `.sporecaster/` copy:

   | Task | Instructions |
   |---|---|
   | Change the spore: a new feature, package or contract | `assets/agents/architect.md` |
   | Implement from the spore | `assets/agents/builder.md` |
   | Find and fix a failure | `assets/agents/debugger.md` |
   | Review a change | `assets/agents/reviewer.md` |

## Building and checking

```
go build -o sporecaster ./cmd/sporecaster   # the binary is git-ignored
go vet ./...
go test ./...
go run ./cmd/sporecaster verify
```

All four must pass before a change is done.

## Rules for this repo

- Everything under `assets/` is shipped into other people's projects.
  Changing it changes the product: keep the agents, the method, the
  reference and the templates consistent with each other.
- A new or renamed `spore.yaml` field touches four places in the same
  change: `internal/spore/spore.go`, `assets/reference/<language>.md`, the
  `spore.yaml` template, and this repo's own `spore.yaml`.
- A new check belongs in the file for its zoom level, and its description
  in `verify.go` must say what the level now checks.
- Do not change a public contract, an import or an entry point without
  changing `spore.yaml`; do not change user-visible behaviour without
  changing the feature in `spore.md`.
