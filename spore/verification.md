# verification

## Intent

A developer, or an agent after each change, needs to know one thing: does
the code still agree with the spore? Verification answers this question.
Where the code and the spore disagree, it says where. It reports the
differences level by level, from the top down, so the reader repairs the
first level that is wrong.

**Non-goals.** Verification does not check what the code does when it
runs. Tests do that. It repairs nothing. It only reports.

## Components

Verification has three steps. First it reads `spore.yaml`. Then it runs
the checks. Then it prints the report.

`loader` reads `spore.yaml` from the disk. It gives the other packages a
`*spore.Spore`, the spore as Go data. It refuses a `spore.yaml` that is
not correct, and it reports all problems together. It refuses a file
that has:

- a field that sporecaster does not define. If an earlier version of
  sporecaster used the field, the message tells where the fact goes now;
- no `app` or no `language`;
- the same package two times, or a kind of package that it does not
  know;
- a command channel with commands, but no package to look for them in;
- a name that does not refer to a declared package;
- a section that the checks for the language do not use.

The loader knows which sections each language has, and how each language
spells names. What the sections mean is the business of each language's
checks.

`verify` runs the checks and prints the report. It defines `Checker`, the
interface that the checks for each language must have. A new language
adds a new `Checker`. `verify` runs a `Checker`, sorts its results by
zoom level, and prints them. Above each level, it prints the `Checker`'s
own description of that level. `verify` knows nothing about any
language. It has four implementations:

- `verify/intent` checks the links between `spore.md` and `spore.yaml`.
  This is zoom level 0. It is the same for all languages, and it always
  runs. A project without `spore.md` fails it.
- `verify/featuretest` links each feature to its tests. A test names the
  feature that it checks in a comment that starts with `feature:`. The Go
  checks and the Rails checks both use this package at level 2. Each
  gives it the test files and the comment sign of its language.
- `verify/golang` compares Go code with `spore.yaml`, in three levels:
  - level 1, the skeleton: does each part exist?
  - level 2, the connections: how do the parts use each other?
  - level 3, the contracts: what does each part offer to the others?

  It loads the code one time, through the `go` command, with the type of
  every value. So it sees what `go build` sees. For example, build tags
  count, and it knows which function a call reaches.
- `verify/rails` checks a Rails app. It starts the app with
  `bin/rails runner` in the test environment. Then it asks Rails what
  routes, models and classes the app has. It reads `db/schema.rb` as a
  file. Through `verify/intent`, it links what the app records about
  itself to `spore.md`:
  - each model, and each class in the directories that the app added
    under `app/`, to *Components*;
  - each route, also the routes that the app adds inside engines, to the
    feature that serves it.

  It also checks problems that Rails finds only when a request fails:
  tables without a model, associations that are not correct, and routes
  to actions that do not exist.

## Features

### verify-project: Verify a project against its spore

This is the main loop of sporecaster. The developer, or an agent after
each change, runs verify. Verify tells them whether the code and the
spore still agree.

**Flow.** The developer types `sporecaster verify [path]`. Verify reads
`spore.yaml`. The default is `./spore.yaml`. A directory as the path
means the `spore.yaml` in that directory. In a spore with areas, verify
also reads the area files next to it. Then it runs the checks for
`spore.md` and the checks for the language, on the directory where the
spore is. It prints every check, sorted by zoom level. Under each failed
check, it lists the problems.

**Acceptance criteria.**

*The report*

- When the spore and the code agree, verify prints each check as `ok`.
  The last line is `spore verified: all checks passed`, and the exit code
  is 0.
- When a check fails, verify prints `FAIL`, with each problem under it.
  The last line is `spore verification failed`, and the exit code is 1.
- When the path is a spore in another directory, or that directory,
  verify checks the project there. It does not matter where verify runs
  from.

*Reading `spore.yaml`*

- Verify does not run the checks, and the exit code is 1, when
  `spore.yaml`:
  - cannot be read;
  - has a field that sporecaster does not define;
  - has no `app` or no `language`;
  - names a package that it does not declare.

  It prints each such problem to the error output.
- An earlier format of `spore.yaml` had the fields `core`, `go_package`,
  `intent` and `architecture`. When a spore has one of them, the problem
  gives its line. It tells where the fact goes now, from the old values.
  The error also says that `init --update` installs the reference for the
  current format.
- A Rails spore can have only `app`, `description` and `language`. Any
  other section stops the load. The problem tells where the fact goes
  instead. An earlier format had `models`, `dependencies` and `routes`.
  For these, the problem says that the app's own files now record them.
- In a spore with areas, verify reads each `spore/<area>.yaml` into the
  one spore. It marks each package, command and flow with its area. An
  area can add commands to a channel that another file declares. For
  this, it gives the channel's name and nothing more. The spore does not
  load when an area file:
  - sets the app's own fields;
  - declares a channel that another file already declares;
  - exists in a Rails spore.

*Level 0: `spore.md` and its links*

- When the directory has no `spore.md`, level 0 fails with one problem
  that says so. The exit code is 1.
- Level 0 fails when:
  - `spore.md` does not have a section that it needs;
  - a package is not named under *Components*;
  - a command or a flow names a feature that `spore.md` does not have.
- A placeholder is a gap that a template leaves, written in double
  braces. Level 0 fails for each placeholder in `spore.md` outside code,
  and in the app's `description`. It lists each one.
- A seed is a file that is not finished. A file is a seed when
  `Status: **seed**` is under its title. The placeholders of a seed do
  not make verify fail. Verify lists them as open questions, and the exit
  code is 0.
- The last line of the run counts the open questions:
  `spore verified: all checks passed, 3 left open (listed above)`.
- When the root file is a seed, it also covers a placeholder in the
  app's `description`.
- A seed with no placeholder is finished. Level 0 fails until its Status
  line is removed.
- Seed is the only status. Level 0 fails for any other status, and names
  the line.
- A seed covers only its own placeholders. The placeholders of other
  files still fail.
- A feature can have a `**Superseded by**` line. Level 0 fails unless
  that line names, in backticks, a feature that:
  - is declared in a file of the spore;
  - is not the same feature;
  - is not also superseded.

*Level 0 in a spore with areas*

- Level 0 fails when:
  - the list under `## Areas` in the root file does not agree with the
    files `spore/<area>.md`;
  - a `spore/<area>.yaml` has no `spore/<area>.md`;
  - a file does not have its sections. The root file needs Intent,
    Components and Areas. An area file needs Intent, Components and
    Features;
  - two files declare the same feature id;
  - a package is not named under *Components* of its own file;
  - a command or a flow names a feature of another area;
  - a file has a placeholder, and is not a seed;
  - two files list the same library.

*Level 2: features and tests*

- Level 2 fails for each feature that no test names in a `feature:`
  comment. In Go, the comment starts with `//` in a `_test.go` file. In
  Rails, it starts with `#` in `test/**/*_test.rb` or
  `spec/**/*_spec.rb`.
- Level 2 fails for a test that names a feature that `spore.md` does not
  have. The problem gives the file and the line.
- Verify does not read tests in `testdata`, in `vendor`, or in hidden
  directories.

*Go*

- A starting package is a package where a program starts. In Go, it is a
  `main` package, and the spore declares it with `kind: entry`. Level 1
  fails for a `main` package without `kind: entry`, and for a package
  with `kind: entry` that is not `main`. For `terminates_at`, only a
  starting package counts as `main`.
- A command channel lists commands. Verify looks for them in the package
  that the channel's `handled_by` names. Without `handled_by`, it looks
  in the only starting package. When there is neither, the spore does not
  load.
- A Go package in the module that `spore.yaml` does not declare fails
  level 1, which names its directory. It also fails level 2, which names
  each package that uses it.
- `error_handling.terminates_at` names the packages that may stop the
  program. Level 2 fails for each place where another package stops it
  through the standard library. The problem names the file, the line and
  the call. The calls are:
  - `os.Exit` and `syscall.Exit`;
  - `log.Fatal` and the other `log` functions that stop the program;
  - `flag.Parse`, `flag.CommandLine.Parse` and `flag.ExitOnError`.

  Verify does not report a panic. A library has no starting package. In
  a library, `terminates_at: main` means that no package may stop the
  program.

*Rails*

- Level 1 starts the app with `bin/rails runner`, in the test
  environment, with the bundle frozen. The bundle is the set of gems that
  the app uses. Frozen means that the start cannot change it.
- When the app does not start, level 1 fails with the app's own error,
  without its backtrace. It says that nothing else was checked. When the
  bundle is missing, it says to run `bundle install`.
- The start does not open a database connection.
- When Rails cannot resolve an association, verify reports it, and the
  start continues.
- When the app leaves a process running, verify does not wait for it
  after the start.
- When the start changes `Gemfile.lock`, verify puts the file back, and
  level 1 fails.
- Level 1 fails for each model that the app defines and *Components*
  does not name.
- Level 1 fails for each table in `db/schema.rb` that has no model. A
  join table, or a model that a gem defines, also counts as a model.
- An app can add its own directories under `app/`, such as
  `app/services`. Level 1 fails for each class in such a directory that
  *Components* does not name. A name of a namespace that holds the class
  also counts. Rails' own directories and `concerns` do not count.
- A feature lists the routes that it serves on its `**Serves.**` line.
  Level 2 fails for:
  - a route in the app's own files that no feature serves, or that two
    features serve;
  - an entry on a `**Serves.**` line that names no route of the app;
  - an entry that is not `controller#action`, the constant of a Rack app,
    or `METHOD /path`;
  - a route whose controller does not have its action.
- A feature that serves a PATCH route also serves its PUT twin.
- Verify counts the routes that a gem draws, for each gem. No feature
  needs to serve them.
- An app can mount an engine and add routes inside it, to its own
  controllers. Level 2 requires a feature to serve each such route by
  its `controller#action`. It also checks that the action exists.
- Level 2 fails for an association that Rails cannot resolve.
- Level 2 fails for a `belongs_to` whose foreign key is not a column of
  its table.
- Level 2 compares the gems under DEPENDENCIES in `Gemfile.lock` with the
  gems under *Dependencies* in `spore.md`, in both directions. It does
  not start the app for this.

## Dependencies

- `golang.org/x/tools` — loads the code of the checked module with the
  type of every value (go/packages). So the Go checks see what
  `go build` sees.

## Decisions

- **A Rails spore has no flows.** Rails decides the path that a request
  takes. So a flow in `spore.yaml` could hold only a trigger and a
  result. That is the feature's Flow in `spore.md` a second time, next to
  the app's own test that already checks it. The loader refuses the
  section.
  Rejected:
  - Flows with only a trigger and a result. They are text in YAML that
    nothing checks.
  - A check of each flow's trigger against the routes. The `**Serves.**`
    line of each feature already links these two.
- **A Rails app's own files are its shape.** `config/routes.rb`, the
  model files and `db/schema.rb` already record the routes, associations
  and columns. So the spore does not copy them. Verify reads them from
  the running app and links them to `spore.md`. Each model must be named
  under *Components*. Each route must be on a feature's `**Serves.**`
  line. A Rails `spore.yaml` names the app, and nothing more.
  Rejected: gems, models with their fields and relations, and routes in
  `spore.yaml`, checked in both directions. That is a second record of
  everything. Its only new facts were the links from routes to features.
  It also needed "leave it out" rules, only to manage the copy.
- **Starting packages are packages.** In Go, a program starts in its
  `main` package. The spore declares it under `packages` with
  `kind: entry`, like every other package. A module can have several:
  one for each program that it builds. A library has none. A command
  channel names the package that handles its commands, unless there is
  exactly one starting package.
  Rejected:
  - A separate `core` section. It repeated the package model, and it
    allowed only one `main` package. So a module with a second program
    could not pass verify.
  - `core:` as a second name for the same thing. That is two spellings of
    one fact.
  - A `migrate` command. It adds a permanent command for a one-line
    change that the loader can describe.
- **The loader knows the sections of each language.** When the checks
  for a language do not use a section of `spore.yaml`, the loader refuses
  it. The message tells where that fact goes instead. So Rails spores
  declare no packages.
  Rejected: all sections for all languages. Then verify passed facts
  that nothing compared with the code.
- **A spore that is not correct is an error, not a failed check.** The
  loader refuses unknown fields, and names that refer to nothing. It
  reports all of them together, before any check runs. So each check can
  trust every name that it gets.
  Rejected:
  - Ignore unknown fields. Then a field with a spelling mistake, such as
    `stoped_by`, switched a check off without a message.
  - Report them as results of checks. Then every check had to handle
    names that refer to nothing.
- **The checks of `spore.md` always run, and they go in one direction.**
  `spore.md` is half of every spore. So its name is fixed, and a project
  without it fails level 0. Each package must appear in `spore.md`. But
  not each part of `spore.md` must appear in `spore.yaml`. A project uses
  parts and features that only `spore.md` describes, for what
  `spore.yaml` does not cover.
  Rejected:
  - An `intent` field to switch the checks on. One line in a comment
    switched level 0 off without a message. Then verify passed an empty
    template. The field also gave the file name a second home, which
    nothing else used.
  - Run level 0 only when `spore.md` exists. Then deleting the file
    switches the checks off without a message.
- **The spore declares every package that the code has.** Verify fails
  for a Go package that `spore.yaml` does not name, even when no other
  package uses it.
  Rejected: check only the packages that the spore declares. Then an
  agent could add a package, use it, and verify still passed. That is the
  drift that sporecaster exists to catch.
- **`terminates_at` covers the ways that the standard library stops the
  program. It does not cover panics.** Verify finds each call by its
  type, like every call that it checks. It compares the full name. So a
  flag set that returns its errors is not taken for `flag.Parse`.
  Rejected:
  - Only `os.Exit`. Then `log.Fatal` passed, although the spore said that
    it must not.
  - Follow calls into other modules. Then most packages in this
    repository failed because of `fmt.Errorf`, and nothing could stop
    that.
  - A list of calls in `spore.yaml`. That configures the check. It does
    not describe the app.
  - Count panics. A caller can recover from a panic, and functions whose
    names start with Must use panics for bugs.
- **Contracts are compared as source code. Relations are decided by
  type.** A contract is what a part offers to the others, such as a
  function and its parameters. Verify compares signatures, fields and
  types as `spore.yaml` writes them in Go, without the names of
  parameters. Those names are not part of a contract. The Go type
  checker answers these questions: does a type implement an interface?
  Which function does a call reach? Which channel does a statement use?
  Rejected:
  - Compare the printed syntax. Then a new parameter name was a change of
    contract, and each generic type printed as `?`.
  - Require the line `var _ I = T{}` for `implements`. It forces an
    import that the rules for connections can forbid. This repository's
    own checks could not use it.
- **Each check describes its own levels.** The heading of a zoom level in
  the report comes from the check that ran there. So it says what was
  checked, in the project's language.
  Rejected: one description of the levels in `verify`. Then each
  language showed the checks of Go.
- **A check fails for what it does not check yet. It does not pass.** A
  check with no checks, such as the Rails checks before their first
  part, would report success for code that nobody looked at. For the
  same reason, the loader refuses a section that no check reads.
