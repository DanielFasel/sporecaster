# setup

## Intent

Before sporecaster can help a project, the project needs some files: its
own spore, and the guidance that tells agents how to work with it. The
setup area puts these files into a project. Later, when sporecaster
changes, it brings the guidance up to date.

Setup writes three kinds of file:

- the templates: first versions of the project's own files, for the
  project to fill in;
- `.sporecaster/`: a directory of guidance that belongs to sporecaster;
- the instructions that agents follow.

**Non-goals.** Setup never writes over a file that belongs to the
project. It never changes the project's agent file.

## Components

`scaffold` does the work of the `init` command. It has three modes:

- new: start a new project;
- existing: bring code that already exists under a spore;
- update: bring the guidance up to date.

`scaffold` keeps the project's files apart from sporecaster's. It writes
`spore.md`, `spore.yaml` and `progress.md` only when they do not exist.
It never writes an agent file. Instead, it prints the sentence that the
project adds to its agent file. In update mode, it replaces all of
`.sporecaster/`. It is the only code in sporecaster that deletes files.

`assets` holds a copy of every file that `init` writes, inside the
program itself. It contains:

- `sporecaster/`, the same files as a project's `.sporecaster/`. Its
  function `ToolFiles` is the one list of these files. `init` uses it, and
  so does the test that keeps this repository's own copy current.
- the reference, which describes the format of the two spore files. It
  has one part that all languages share, and one part for each language.
  `init` joins the shared part and the project's language into one
  `reference.md`.
- the templates for `spore.md`, `spore.yaml` and `progress.md`.
- the sentence that `init` prints for the project's agent file.

`assets` is at the top of the repository, not under `internal/`. Go can
include a file in the program only when the file is next to the code or
below it.

## Features

### init-project: Start, adopt or refresh a project

Some files belong to the project, and some belong to sporecaster.

- The project owns `spore.md`, `spore.yaml`, `progress.md`, and its agent
  file. An agent file is the file that the project's agent tools read
  first, for example `AGENTS.md` or `CLAUDE.md`.
- Sporecaster owns `.sporecaster/`. It holds `README.md`, `method.md`,
  `reference.md` with the reference for the project's language, and the
  directory `agents/`.

One sentence in the project's agent file tells agents to read
`.sporecaster/README.md`. `init` prints this sentence, and the project
adds it.

**Flow.**
- `sporecaster init --new --language <lang>` writes the project's files
  from the templates, and writes `.sporecaster/`.
- `--existing` does the same. It also writes
  `.sporecaster/agents/convert.md`. This file guides an agent while it
  describes code that already exists.
- `--update` writes `.sporecaster/` again from the current version of
  sporecaster. It removes files that sporecaster no longer ships. It reads
  the language from `./spore.yaml`, unless `--language` gives it. It reads
  only the language. So it works even when this version cannot load the
  spore, and it installs the reference that tells how to correct it.

**Acceptance criteria.**
- The command needs exactly one of `--new`, `--existing` and `--update`.
- `--new` and `--existing` need `--language`. The language must be one
  that sporecaster supports: today `golang` or `rails`. If not, the
  command lists the supported languages and exits with code 1.
- `init` writes `spore.md`, `spore.yaml` and `progress.md` only when they
  do not exist. `--update` never writes them.
- `init` never writes an agent file. It prints the sentence that tells
  agents to read `.sporecaster/README.md`. If `AGENTS.md`, `CLAUDE.md`,
  `GEMINI.md` or `.github/copilot-instructions.md` already mentions that
  file, `init` names that file instead.
- When `init` runs a second time, it writes nothing.
- `--update` writes `.sporecaster/agents/convert.md` only if the file
  still exists. So a conversion that is finished stays finished.
- On a spore that `init` has just written, level 0 fails for the
  placeholders of the templates, and for nothing else. So the first run
  of verify lists what to fill in.

### agent-guidance: Instructions for agents working in the project

This feature is not a command. The instructions for agents are a feature
because they are how the spore reaches the agents. The feature has no
entry in `spore.yaml`. It is the clearest example in this project of a
part that only `spore.md` describes.

Agents find their instructions in three steps. So each agent reads only
what it needs:

1. The project's agent file has one sentence. It tells the agent to read
   `.sporecaster/README.md`.
2. That README is short, and every agent reads it. It gives the rules,
   the words, the commands, and which instructions to follow for which
   task.
3. `reference.md` gives the format of the two spore files. `method.md`
   gives the reasons for the method. The agents that design or review the
   spore read them.

There are five agents:

- The **architect** designs the spore, one zoom level at a time,
  starting from the intent.
- The **builder** writes the code for one part at a time. It follows
  `spore.yaml`, and the acceptance criteria of the feature in `spore.md`.
- The **debugger** repairs failures, and keeps the code in line with the
  spore.
- The **reviewer** checks each change. It looks for differences between
  intent, shape and behaviour that verify cannot see.
- The **convert** agent brings existing code under a spore. When the work
  is done, its file is deleted.

**Acceptance criteria.**
- Each agent file tells the agent which files to read first, and what it
  must not change.
- The agent files use the words that `.sporecaster/README.md` defines.
  They agree with it about where each kind of fact goes.
- The agent files are the same for every language. They say *part* for
  a unit of code. Each language's part of the reference says what a part
  is in that language, and what to write at each zoom level. So a new
  language needs only a new part of the reference, not a change to every
  agent file.
- Each piece of guidance has one home:
  - the rules and the words in `README.md`;
  - the reasons in `method.md`;
  - the formats in `reference.md`;
  - the sections of the progress file in the `progress.md` template.

  An agent file adds only what its role needs, and points to the rest.
- The reference shows every field that `spore.yaml` can hold. Every
  example in it is a valid spore.

## Decisions

- **Agents say *part*.** The agent files and the shared reference are
  written once, for all languages. A part is a package in Go, and a model
  or a class in Rails. The reference part of each language lists what to
  write at each zoom level.
  Rejected: Go words, with "in Rails, do this instead" in each file, and
  a note to read *model* for *package*. Each new language would add a
  branch to every file.
- **Agents do not depend on one agent tool.** The project's agent file
  tells them where their instructions are.
  Rejected: instructions in the special format of one tool. That ties the
  method to that tool.
- **The agent file gets one sentence, and the project puts it there.**
  `init` prints the sentence. The sentence tells agents to read
  `.sporecaster/README.md`, where everything else is. `init` never writes
  an agent file.
  Rejected:
  - A complete `AGENTS.md`. It conflicts with the project's own content,
    and it cannot be updated.
  - A marked block that `init` adds by itself. It changes a file that
    the project owns. It can also change the wrong file, because tools
    read different files: `AGENTS.md`, `CLAUDE.md` or others.
- **`init` sets up this repository like any other project.** Its
  `.sporecaster/` comes from `assets/`, and is kept in the repository. A
  test fails when the two are different.
  Rejected: agents in this repository read `assets/` directly. Then this
  repository would not test what users get.
- **The project's files and sporecaster's files stay apart.** `init`
  never writes over the project's files. `init --update` replaces
  `.sporecaster/`.
  Rejected: all files in the root of the project. Then sporecaster could
  not update its guidance without writing over the user's changes.
- **Each piece of guidance has one home.** The rules that every agent
  needs are in `README.md`. The reasons are in `method.md`. The formats
  are in `reference.md`. Each agent file adds only what its role needs.
  Tests check that the reference agrees with the code.
  Rejected: the rules again in every agent file. Then five copies of the
  one-home rule drifted apart. That is the drift that the spore exists to
  stop, in its own guidance.
- **The templates leave placeholders that verify can see.**
  Rejected: example text without placeholders. It passed level 0
  unchanged. So neither verify nor the architect could tell an unwritten
  spore from a real one.
- **A conversion writes the two files together, starting from the
  intent.** The convert agent writes `spore.md` first, as a seed. Each
  time it declares a package or a command in `spore.yaml`, it names it in
  `spore.md` in the same step. So level 0 never fails for something the
  agent could write. The only gaps left are the questions for the user,
  and the seed lists them without failing.
  Rejected:
  - `spore.yaml` first and `spore.md` last. Level 0 had to be switched
    off. That contradicts the rule to fix the lowest level first. And it
    gave changes to the shape with no change to the intent.
  - A `--zoom` option for verify. It is a new option, and it lets a
    partial run pass.
