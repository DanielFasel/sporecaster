# Agent instructions — sporecaster repo

## Building and checking

```
go build -o sporecaster ./cmd/sporecaster   # the binary is git-ignored
go vet ./...
go test -race ./...
go run ./cmd/sporecaster verify
```

All four must pass before a change is done. `-race` needs cgo and a C
compiler; some tests prove nothing without it.

The Rails checker's tests boot `internal/verify/rails/testdata/library`, a
small Rails app, and need Ruby and that app's bundle; without them they skip
and say so, and with `SPORECASTER_REQUIRE_RAILS=1` they fail instead. On a
Debian-based machine:

```
sudo apt-get install ruby-full build-essential libsqlite3-dev libyaml-dev
export GEM_HOME="$HOME/.gem" PATH="$HOME/.gem/bin:$PATH"   # also in your shell profile
gem install bundler
(cd internal/verify/rails/testdata/library && bundle install)
```

## Working on sporecaster itself

- `assets/` is what sporecaster ships into other projects. `assets/sporecaster/`
  becomes their `.sporecaster/`; `assets/reference/<language>.md` becomes
  their `.sporecaster/reference.md`; `assets/templates/` seeds `spore.md`,
  `spore.yaml` and `progress.md`, and holds the sentence `init` prints for
  a project's agent file.
- This repo's own `.sporecaster/` is generated from `assets/`. Never edit it:
  edit `assets/`, then run `go run ./cmd/sporecaster init --update`. A test
  fails while the two differ.
- A new or renamed `spore.yaml` field goes into `internal/spore/spore.go`
  and the reference in the same change — `assets/reference/common.md` if
  every language has it, `assets/reference/<language>.md` if not. A test
  fails until the reference shows every field and every example in it
  decodes. Add it to the `spore.yaml` template only if every new project
  needs it. A removed or renamed field also gets an entry in the loader's
  `retired` table, so an old spore fails with directions to the new form.
- `lessons.md` is the log of episodes the guidance learned from; when a
  change to `assets/` comes from one, add or update its entry and say
  where it was folded in.
- Each piece of shipped guidance has one home: rules and words in
  `assets/sporecaster/README.md`, reasons in `method.md`, formats in the
  reference, the progress sections in `assets/templates/progress.md`. An
  agent file adds only what its role needs and points to the rest.
- A new check belongs in the file for its zoom level, and its checker's
  `Describe` must say what the level now checks. `verify` stays
  language-neutral. A Go check gets a case in the Go checker's tests —
  `internal/verify/golang/checker_test.go`, or a file of its own such as
  `exits_test.go`: break the `testdata/calc` fixture in one way and expect
  the issue.

This project uses sporecaster: its spec is `spore.md` (intent) and `spore.yaml` (shape). Before any change, read `.sporecaster/README.md` and follow it.
