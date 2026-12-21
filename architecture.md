# sporecaster — architecture

## Intent

Sporecaster keeps an AI-assisted codebase from eroding. It gives a project a
living spec in two halves — `architecture.md` for intent and behaviour,
`spore.yaml` for shape — checks that the code still matches the shape, and
ships agent instructions that make the spec the first thing every agent
reads.

It is for developers who build with AI agents and want the architecture to
stay something they decided, rather than something that accumulated.

**Non-goals.**
- It does not check behaviour. Verify checks shape and the links between
  the two halves of the spec; tests check behaviour.
- It does not generate code. Agents generate code from the spec;
  sporecaster tells them, and the human, when the result has drifted.
- It does not run agents. It ships their instructions as markdown files.

## Components

Sporecaster is a single CLI binary. The spore covers every part of it.

`sporecaster` is the entry point. It parses the subcommand, selects the
language checker for the spore's `language`, combines it with the
architecture checker, and dispatches. It is the only package allowed to
call `os.Exit`; everything else returns errors.

`spore` is the shared vocabulary: every struct that represents a parsed spec
field, and `Result`, the output of a check. It has no logic and no imports.
Every other package depends on it rather than on each other, which keeps
the dependency graph a star rather than a web. Its JSON tags make it the
wire format for the visualiser as well.

`loader` turns a `spore.yaml` on disk into a `*spore.Spore` and rejects
files missing required fields. It knows nothing about what the spec means.

`verify` owns the `Checker` interface — the extension point for new
languages — and the report: it runs a checker, groups results by zoom
level, and prints them. Its implementations:

- `verify/architecture` checks the architecture document against the spore
  (zoom 0, intent). It is language-independent and does nothing unless the
  spore names a document.
- `verify/golang` checks Go code against the spore, organised by zoom:
  skeleton (1), connections (2), exports (3).
- `verify/rails` satisfies the interface and checks nothing yet.

`visualizer` and `visualizer/server` serve a local web page that draws
the packages, their imports, exports and flows, coloured by the latest
verification results.

`assets` embeds everything `init` writes into a project: the spore and
architecture templates, `about_spore.md`, and the agent instructions. It
lives at the module root rather than under `internal/` so that the files
it embeds sit next to it.

## Features

### verify-project: Verify a project against its spec

The core loop. The developer, or an agent after each change, runs verify
to learn whether the code and the spec still agree.

**Flow.** `sporecaster verify [path]` reads the spore (default
`./spore.yaml`), runs the architecture checks and the language checks
against the current directory, and prints every check grouped by zoom
level, with the issues under each failure.

**Acceptance criteria.**
- Given a spore and code that agree, verify prints every check as `ok`,
  ends with `spore verified: all checks passed`, and exits 0.
- Given any failing check, verify prints `FAIL` with each issue beneath
  it, ends with `spore verification failed`, and exits 1.
- Given a spore that cannot be read or lacks `app` or `language`, verify
  prints the error to stderr and exits 1 without running checks.
- Given a spore without `architecture`, no zoom 0 checks are reported.
- Given a spore with `architecture`, zoom 0 fails when the document lacks
  a required section, a package is not named under *Components*, or a
  command, route or flow names no declared feature.

### inspect-project: Explore the spec visually

**Flow.** `sporecaster inspect [path]` loads the spore, runs the same
checks as verify, and serves a page at `http://localhost:7171` showing the
package graph. Selecting a package shows its exports and verification
issues; selecting a flow highlights its packages in order.

**Acceptance criteria.**
- The page loads with every spore package drawn, coloured pass or fail
  from the current verification results.
- A failing verification does not prevent the page from being served.
- The command blocks until interrupted.

### init-project: Start or adopt a project

**Flow.** `sporecaster init --new --language <lang>` writes a starter
`spore.yaml`, `architecture.md`, `about_spore.md`, the base agents
(architect, builder, debugger, reviewer), the language reference and a
`progress.md`. `--existing` writes the same plus `agents/convert.md`,
which guides an agent through describing code that already exists.

**Acceptance criteria.**
- Exactly one of `--new` and `--existing` is required; both, or neither,
  is an error.
- `--language` is required and must be a supported language (today:
  `golang`); otherwise the supported languages are listed and it exits 1.
- A file that already exists is never overwritten; it is reported as
  skipped.

### agent-guidance: Instructions for agents working in the project

Not a command: the agent files `init` writes are a feature in their own
right, because they are how the spec reaches the agents. This feature has
no spore entry — it is the clearest example in this project of a part the
document covers alone.

- **Architect** shapes the spec, zoom level by zoom level, starting from
  intent.
- **Builder** implements one package at a time against the spec and the
  feature's acceptance criteria.
- **Debugger** fixes failures without drifting from the spec.
- **Reviewer** checks every change for drift between intent, shape and
  behaviour that verify cannot see.
- **Convert** brings an existing codebase under the spec.

**Acceptance criteria.**
- Each agent tells the reader which files to read first and what it must
  not change.
- The agents agree with `about_spore.md` on where each kind of fact lives.

## Decisions

- **The spec is authoritative; the code is derived.** When they disagree,
  the code is wrong. Rejected: documentation that trails the code, which
  goes stale by construction.
- **Two halves, each authoritative for different things.** `spore.yaml`
  wins on shape, `architecture.md` on intent and behaviour, and each fact
  has one home. Rejected: putting flows and descriptions only in the
  spore — package-sequence flows do not fit convention-driven frameworks
  such as Rails, and `description` strings in YAML rot unreviewed.
- **Check failures are data, not errors.** A failing check is a `Result`
  with `OK: false`; errors are reserved for setup failures. This lets one
  run report every problem instead of stopping at the first.
- **The architecture checks are opt-in and one-directional.** They run
  only when the spore names a document, so existing spores keep working.
  Every spore package must appear in the document, but not the reverse,
  because document-only components and features are how a mixed project
  records the parts the spore does not cover.
- **One shared type package.** `spore` holds every shared type so that
  `loader`, `verify` and the checkers depend on it and not on each other.
