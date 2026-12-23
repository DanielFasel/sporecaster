# sporecaster

## Intent

AI agents write code fast. Each change can look correct on its own. But
over many changes, the design of the code drifts away from what its
author planned. Nobody decides this drift. It accumulates.

Sporecaster stops this drift. It gives a project a written design, the
**spore**. It checks that the code still agrees with the spore. And it
gives agents instructions that tell them to read the spore before they
change anything.

Sporecaster is for developers who build software with AI agents. It helps
them keep the design as something they decided.

**Non-goals.**
- Sporecaster does not check what the code does when it runs. Tests do
  that. Sporecaster checks the structure of the code, and the links
  between the two files of the spore.
- Sporecaster does not write code. Agents write code from the spore.
  Sporecaster tells the agents and the developer when the code and the
  spore no longer agree.
- Sporecaster does not run agents, and it does not need one specific
  agent tool. Its instructions for agents are plain Markdown files. Any
  agent tool that reads an instruction file can use them.

## Terminology

These words have one meaning in all of this spore.

- **Spore** — the written design of a project. It has two files:
  - `spore.md` holds the **intent**: what the app is for, what it does
    for its users, and why it was built this way. People read it.
  - `spore.yaml` holds the **shape**: the parts of the code, how they
    connect, and what each part offers to the others. Sporecaster reads
    it and compares it with the code.
- **Verify** — the command that compares the code with the spore. It
  reports each difference it finds.
- **Zoom level** — the depth of a check. Verify checks in four levels,
  from the top down. Level 0 checks the intent: does `spore.md` agree
  with `spore.yaml`? Levels 1 to 3 check the code: first that each part
  exists, then how the parts connect, then the detail of what each part
  offers.
- **Package** — a part of a Go program: a directory of code with its own
  name. Other packages use it by name. In Go, the parts in `spore.yaml`
  are packages.
- **Feature** — something a user would notice if it stopped working. Each
  feature has a heading in `spore.md` with a short, fixed name, its id.
- **Area** — a part of the product with its own pair of spore files. A
  large spore is divided into areas, so an agent reads only the parts it
  needs.

## Components

Sporecaster is one program, a command-line tool. Its code is divided into
three areas, and two packages that all areas use. `spore.yaml` describes
every part of the code.

`sporecaster` is where the program starts. It reads the command and its
options from the command line. Then it selects the checks for the
project's programming language, adds the checks for `spore.md`, and
starts the command. It does no other work. It is the only package that
stops the program. All other packages return an error, and let
`sporecaster` decide.

`spore` holds the words that the other packages share. It describes, as Go
types, each field that `spore.yaml` can contain. It also describes
`Result`, the result of one check. It has no logic, and it uses no other
package. All other packages use `spore`, and not each other. So the
connections between packages form a star, not a web. The inspection page
receives its data in the same form.

## Areas

- `verification` — reads a spore and compares a project's code with it:
  the reader for `spore.yaml`, the report, and the checks for `spore.md`,
  for Go and for Rails.
- `inspection` — a web page on the developer's own computer. It shows the
  spore as a drawing, with the results of the checks.
- `setup` — what the `init` command puts into a project: the templates,
  the guidance, and the instructions for agents.

## Dependencies

- `gopkg.in/yaml.v3` — reads `spore.yaml`. It gives the line number of
  each value, and it can refuse fields that sporecaster does not know.

## Decisions

- **The spore and the code agree at all times. When they disagree, look
  at the spore first.** Work starts with the spore, and the code follows
  it. When the two disagree, check from the top down: first `spore.md`,
  then `spore.yaml`, then the code. Fix the first level that is wrong.
  Either side can be wrong. But only a person can decide that the spore
  is wrong. That decision is recorded here.
  Rejected:
  - The code is always wrong. Then a mistake in the spore becomes a
    mistake in the code.
  - The spore always changes to match the code. Then the spore is only a
    copy of the code, and it checks nothing.
  - Documentation written after the code. It is always out of date.
- **Each fact has one home, in one of the two files.** `spore.yaml` holds
  the shape. `spore.md` holds the intent and the behaviour.
  Rejected: flows and descriptions only in `spore.yaml`. A flow as a list
  of packages does not fit frameworks such as Rails, which decide the
  path themselves. And nobody reviews descriptions in a YAML file, so
  they go out of date.
- **A large spore is divided into areas.** Each area has its own
  `spore/<area>.md`. Where the language declares shape in `spore.yaml`,
  the area also has `spore/<area>.yaml`. The root files list the areas
  and keep what all areas share. Verify reads all the files as one spore.
  So the checks for each language do not need to know about areas. Level
  0 checks that each area describes its own parts and features. An agent
  reads the root files and the areas that its change touches.
  Rejected:
  - One `spore.md` that grows without limit. Every agent reads all of it
    before every change.
  - Areas by layer, such as "storage" or "interface". Every feature
    crosses every layer.
  - An area `spore.yaml` for Rails. A Rails spore declares no shape in
    `spore.yaml`.
- **A file that is not finished can say so: `Status: **seed**`.** A seed
  is a file that still has open questions. Each open question is a
  placeholder, a gap marked with double braces. Verify lists the
  placeholders of a seed, and does not fail. The placeholders decide the
  status: when no placeholder is left, verify fails until the Status line
  is removed. Seed is the only status. This idea comes from the living
  specs at Marfle. There, seed specs collect intent step by step, without
  a guess in place of a fact. Decided by Daniel, 2026-12-23.
  Rejected:
  - Fail on every placeholder. A converted project then stays red until
    its owner answers. Or an agent fills the gap with a guess.
  - A second status, "current". A file could keep it after it stops
    being true.
  - Excuse more than placeholders. Then the shape of a seed could drift.
- **Guardrails stand beside the acceptance criteria.** Acceptance criteria
  say what a feature does now. Guardrails say what no later change may
  break. Each guardrail states how much difference is acceptable. When it
  compares two things, it says which one is correct. A feature can have a
  `**Guardrails.**` paragraph. The app or an area can have one under
  *Intent*. Verify does not check guardrails. Tests that name the feature
  check them where possible. This idea comes from the regression
  guardrails of Marfle's living specs. Decided by Daniel, 2026-12-23.
  Rejected: guardrails as more acceptance criteria. An agent reads only
  the criteria it changes, and misses the others.
- **Constants are sorted by how safe they are to change.** A constant is
  a fixed number in the code, such as a time limit. A `**Constants.**`
  paragraph sorts them in three groups:
  - load-bearing: something depends on the value. The spore gives the
    value, and a change to it is a change to the spore.
  - incidental: another value would also work. The spore gives no value.
  - unvalidated: nobody knows why it has this value. The spore gives the
    value, and what would answer the question.

  This idea comes from Marfle's living-spec template. Decided by Daniel,
  2026-12-23.
  Rejected:
  - Sort them by where they are in the code. That says nothing about
    whether a value can change.
  - Leave them in the code only. There, an important value and a round
    number look the same.
- **The intent says where it came from.** Each decision names who made
  it, when, and where it was discussed. A seed says what it was written
  from. Before an agent writes a reason, it checks the reason against the
  code. Something that the code does not do is a question for a person.
  It is not a non-goal or a decision. This idea comes from Marfle's
  living specs: the reason for a feature is not in its code. Decided by
  Daniel, 2026-12-23.
  Rejected: add the names and dates to all old decisions at once. Each
  old entry gets them when it is next changed.
- **A spore can have a Terminology section.** It comes after *Intent*.
  It explains words that have more than one meaning in the project's
  field. Words that all areas use go in the root file. Words of one area
  go in that area's file. Verify does not check this section. This idea
  comes from Marfle's living specs. A quarter of them have such a
  section. Decided by Daniel, 2026-12-23.
- **A feature that will be replaced is marked, not deleted.** A
  `**Superseded by**` line names the new feature, and level 0 checks
  that name. The old feature stays until the new one is complete. This
  idea comes from Marfle's rule "deprecate, do not delete". Decided by
  Daniel, 2026-12-23.
  Rejected: a status for each feature, such as "deprecated" or
  "planned". Such a status describes the progress of the work, not the
  intent.
- **`spore.md` is written for the person who designs and maintains the
  app.** Their knowledge of code can be different from one person to the
  next. So agents write as teachers, in Simplified Technical English
  (ASD-STE100), and explain a difficult idea before they use it. Decided
  by Daniel, 2026-12-23.
- **Dependencies are intent, and they are listed in `spore.md`.** A
  dependency is a library that the app uses. The *Dependencies* section
  names each library and says why the app needs it. For a Rails app,
  verify compares this list with the app's `Gemfile`, in both
  directions. The list has its own section, so a name mentioned in
  passing does not count. In a large spore, each area lists its own
  libraries.
  Rejected:
  - A `dependencies` list in `spore.yaml`. It is only a copy of the
    `Gemfile`, without the reasons.
  - Review of `Gemfile` changes only. Then a library can arrive by
    accident.
- **"Spore" is the name of the complete design. The two files are
  `spore.md` and `spore.yaml`.**
  Rejected: the name `architecture.md` for the intent file. The word
  "architecture" already meant the shape, and readers did not know which
  file was meant.
- **The starting package passes on the work. Other packages do it.** The
  `init` command writes and deletes files in the user's project. It is
  the only command that does. This work is in the package `scaffold`,
  where tests can try it on a temporary directory.
  Rejected: the same work in `main`, where no test can reach it.
- **A failed check is data, not an error.** A failed check gives a
  `Result` with `OK: false`. An error means that the check could not run.
  So one run of verify reports every problem, and does not stop at the
  first one.
- **One package holds the shared types.** `spore` holds every type that
  two packages share. So `loader`, `verify` and the checks use `spore`,
  and not each other.
