# setup

## Intent

Puts sporecaster into a project and keeps what it ships there current:
the templates the project's own files start from, `.sporecaster/`, and
the instructions agents follow.

**Non-goals.** It never overwrites a file the project owns, and never
edits the project's agent file.

## Components

`scaffold` writes what `init` puts into a project, in three modes — new,
existing, update — and keeps the project's files and sporecaster's apart:
it writes `spore.md`, `spore.yaml` and `progress.md` only when they are
missing, never writes an agent file — it prints the sentence that points
agents to the guidance — and replaces `.sporecaster/` wholesale on
update. It is the only code here that deletes
files.

`assets` embeds everything `init` writes into a project. Its
`sporecaster/` directory mirrors a project's `.sporecaster/`, and its
`ToolFiles` function is the one definition of what that directory holds,
used by `init` and by the test that keeps this repo's own copy current. It
also holds the reference — a part every language shares and a part per
language, joined into a project's `reference.md` — and the templates for
`spore.md`, `spore.yaml` and `progress.md`, and the sentence `init` prints
for the project's agent file. It lives at the module root rather
than under `internal/` so that the files it embeds sit next to it.

## Features

### init-project: Start, adopt or refresh a project

A project owns `spore.md`, `spore.yaml`, `progress.md` and its agent files
(`AGENTS.md`, `CLAUDE.md` or whatever its tools read). Sporecaster owns
`.sporecaster/` — `README.md`, `method.md`, `reference.md` (the reference
for the project's language) and `agents/`. One sentence in the project's
agent file points to it; `init` prints the sentence, and the project adds
it.

**Flow.**
- `sporecaster init --new --language <lang>` writes the project files from
  templates and writes `.sporecaster/`.
- `--existing` does the same plus `.sporecaster/agents/convert.md`, which
  guides an agent through describing code that already exists.
- `--update` rewrites `.sporecaster/` from the current binary and removes
  files no longer shipped. It reads
  the language from `./spore.yaml` unless `--language` is given — only the
  language, so it works on a spore this version's loader rejects, and
  installs the reference that says how to fix it.

**Acceptance criteria.**
- Exactly one of `--new`, `--existing` and `--update` is required.
- `--language` is required for `--new` and `--existing`, and must be
  supported (today: `golang` and `rails`); otherwise the supported languages are
  listed and it exits 1.
- `spore.md`, `spore.yaml` and `progress.md` are written only when missing
  and never by `--update`.
- Init never writes an agent file. It prints the sentence that points
  agents to `.sporecaster/README.md`, or, when `AGENTS.md`, `CLAUDE.md`,
  `GEMINI.md` or `.github/copilot-instructions.md` already mentions that
  file, names it instead. Running init twice writes nothing the second
  time.
- `--update` rewrites `.sporecaster/agents/convert.md` only if it still
  exists, so a finished conversion stays finished.
- A spore straight from `init` fails zoom 0 for its template placeholders
  and for nothing else, so the first verify lists what to fill in.

### agent-guidance: Instructions for agents working in the project

Not a command: the agent files are a feature in their own right, because
they are how the spore reaches the agents. This feature has no
`spore.yaml` entry — it is the clearest example in this project of a part
`spore.md` covers alone.

Agents are reached in three steps, so each reads only what it needs.
The project's agent file — `AGENTS.md`, `CLAUDE.md` or whichever its tools
read — carries one sentence pointing to `.sporecaster/README.md`. That README — short, read by every agent — holds
the rules, the words, the commands and which instructions to follow for
which task. `reference.md` holds the format of both files, and
`method.md` the reasoning, read by the agents that shape or review the
spore:

- **Architect** shapes the spore, zoom level by zoom level, starting from
  intent.
- **Builder** implements one part at a time against `spore.yaml` and
  the feature's acceptance criteria in `spore.md`.
- **Debugger** fixes failures without drifting from the spore.
- **Reviewer** checks every change for drift between intent, shape and
  behaviour that verify cannot see.
- **Convert** brings an existing codebase under a spore, then is deleted.

**Acceptance criteria.**
- Each agent tells the reader which files to read first and what it must
  not change.
- The agents use the words defined in `.sporecaster/README.md` and agree
  with it on where each kind of fact lives. They are written for every
  language: they say *part*, and each language's reference part says what
  a part is and what to fill in at each zoom level, so a language is added
  by adding its reference part, not by branching every agent file.
- Each piece of guidance has one home: the rules and the words in
  `README.md`, the reasons in `method.md`, the formats in `reference.md`,
  the progress sections in the `progress.md` template. An agent file adds
  only what its role needs and points to the rest.
- The reference shows every field `spore.yaml` can hold, and every example
  in it is a valid spore.

## Decisions

- **Agents say *part*.** The agent files and the shared reference are
  written once for every language; a part is a package in Go and a model
  in Rails, and the language's reference part lists what to fill in at
  each zoom level. Rejected: Go wording with "in Rails, instead" branches
  and a note to read *model* for *package*, which grows a branch in every
  file with each language.
- **Agents stay tool-neutral, found through the project's agent file.**
  Rejected: shipping them as one tool's subagents, which would tie the
  method to that tool.
- **The agent file gets one sentence, and the project places it.** `init`
  prints the sentence that points agents to `.sporecaster/README.md`, where
  everything else lives, and never writes an agent file. Rejected: writing
  a full `AGENTS.md`, which clashes with the project's own content and
  cannot be updated; and appending a marked block automatically, which
  edits a file the project owns, and may edit the wrong one — tools read
  `AGENTS.md`, `CLAUDE.md` or others.
- **This repo is set up by `init` like any other project.** Its
  `.sporecaster/` is generated from `assets/` and committed, and a test
  fails when they differ. Rejected: pointing this repo's agents at
  `assets/` directly, which would stop it testing what users get.
- **Project files and sporecaster files are kept apart.** The project's
  files are never overwritten; `.sporecaster/` is replaced by
  `init --update`. Rejected: writing everything into the project root,
  where shipped guidance could never be updated without clobbering the
  user's edits.
- **Each piece of guidance has one home.** Rules every agent needs live in
  `README.md`, reasons in `method.md`, formats in `reference.md`; agent
  files add only what their role needs. Tests hold the reference to the
  model. Rejected: restating the rules in every agent file, which left five
  copies of the one-home rule to drift apart — the drift the spore exists
  to prevent, in its own guidance.
- **Templates leave placeholders verify can see.** Rejected: plain
  example text, which passed zoom 0 untouched, so neither verify nor the
  architect could tell a spore nobody had written from a real one.
- **A conversion writes both halves in step, starting from intent.** The
  convert agent drafts `spore.md` first and names each package and command
  there in the pass that declares it in `spore.yaml`, so zoom 0 never fails
  for anything the agent could have written — at most for the intent
  questions waiting on the user. Rejected: mapping `spore.yaml` first and writing `spore.md`
  last, which needed zoom 0 switched off, contradicted fixing the lowest
  level first, and produced shape changes with no intent change; and a
  `--zoom` flag for verify, new surface that becomes an opt-out when a
  partial run passes.
