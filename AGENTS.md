# Agent instructions — sporecaster repo

## Building and checking

```
go build -o sporecaster ./cmd/sporecaster   # the binary is git-ignored
go vet ./...
go test ./...
go run ./cmd/sporecaster verify
```

All four must pass before a change is done.

## Working on sporecaster itself

- `assets/` is what sporecaster ships into other projects. `assets/sporecaster/`
  becomes their `.sporecaster/`; `assets/reference/<language>.md` becomes
  their `.sporecaster/reference.md`; `assets/templates/` seeds `spore.md`,
  `spore.yaml` and the block in `AGENTS.md`.
- This repo's own `.sporecaster/` is generated from `assets/`. Never edit it:
  edit `assets/`, then run `go run ./cmd/sporecaster init --update`. A test
  fails while the two differ.
- A new or renamed `spore.yaml` field touches four places in the same change:
  `internal/spore/spore.go`, `assets/reference/<language>.md`, the
  `spore.yaml` template, and this repo's own `spore.yaml`.
- A new check belongs in the file for its zoom level, and its description in
  `verify.go` must say what the level now checks.

<!-- sporecaster -->
This project uses sporecaster: its spec is `spore.md` (intent) and `spore.yaml` (shape). Before any change, read `.sporecaster/README.md` and follow it.
<!-- /sporecaster -->
