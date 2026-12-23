# The sporecaster method

Why the method works the way it does — for the architect, reviewer and
convert agents, and for people who want the reasoning. It assumes
`README.md` (the rules and the words) and leaves the formats to
`reference.md`.

## Why a spore

Working with AI on a codebase, the code and the intent behind it drift
apart. One prompt produces a structure the AI then forgets; a second,
written two weeks later, quietly reshapes it. Every change is reasonable in
isolation, and the design still erodes until nobody, human or AI, has a
clear picture of what the codebase is.

The spore makes the design an explicit artifact that people and agents read
and edit directly. A change to the program starts as a change to the spore,
and the code is built from it. The code stops being the only record of the
intent behind it.

## Which side is wrong

Spore and code are meant to agree at every moment, so a disagreement says
that one of them is wrong — not which. Building runs from the spore to the
code, but that does not make the spore right: a requirement misread, a
contract that turned out unworkable, a decision overtaken by what the code
taught. Fixing the code to match such a spore only moves the mistake into
the code.

So the check runs from the top down, and the fix goes where the mistake is.
Intent comes first because everything below is derived from it: a wrong
feature makes its contracts and its code wrong with it, and fixing those
first is wasted work. Then the shape, then the code.

The one asymmetry is who decides. Fixing code to match a spore that is
right is routine; any agent may do it. Deciding that the spore is wrong is
a change of intent or of a contract, so a person makes it and *Decisions*
records why. Without that, keeping the two aligned turns into editing
`spore.yaml` until verify passes, and the spore becomes a mirror of the
code instead of a check on it.

## Two halves

`spore.yaml` is where shape is decided, `spore.md` where intent and
behaviour are. When the two disagree with each other — `spore.md` describes
a component that `spore.yaml` lays out differently — neither wins silently.
That is a bug in the spore, fixed in the spore before any code changes.

Each fact has one home because a fact written twice will disagree with
itself eventually. That is why `description` fields in `spore.yaml` stay
to one line that identifies a part: why it exists and how it fits is
`spore.md`'s to say.

Regeneration depends on `spore.yaml` capturing enough that regenerating the
code gives something functionally equivalent, and that *two independent
regenerations* give essentially the same code — otherwise every
regeneration causes churn, and churn destroys trust in the loop. Be honest
about where that ends: it holds only for what `spore.yaml` covers. Code
written from `spore.md` alone — a page, a business rule — differs between
generations. That is acceptable when acceptance criteria and tests pin the
behaviour that matters, not when the whole system is presented as
regenerable.

## What belongs in the spore

The first question of the one-home table — would a reviewer notice or care
if it changed silently between two regenerations? — is what keeps the
spore small. A part's name, its public contract — functions and their
signatures, a model's fields — the types that cross between parts, the
error values callers depend on, how the parts connect, the lifecycle of
long-running goroutines, the entry points — and what a feature does for
its user, and why a component exists. All of these pass.

Function bodies, local variable names, how helper code is organised, the
wording of an error message, the style of a loop: none of these matter to a
reviewer. Pinning them turns the spore into pseudocode. The point is *what
contracts the code upholds* and *what it is for*, not *how* it works; the
builder is expected to make reasonable local decisions.

## Choosing the mix, per component

Apply the one-home table **per component, not per project**, and record the
choice under *Components* in `spore.md`. Components tend to fall into one of
three kinds:

- **Shape-heavy** — libraries, central packages with contracts other code
  depends on, concurrency, anything whose shape is the point. Go packages
  usually land here.
- **Intent-heavy, thin shape** — convention-driven frameworks such as
  Rails, where the import graph says little because everything can reach
  everything, and the framework already records the shape that matters in
  files of its own: routes, models, the schema. Copying those into
  `spore.yaml` would make a second record to keep in step; verify reads
  the framework's record instead and links it to `spore.md`, which carries
  the behaviour.
- **Intent only** — user interface pages, product rules, workflows the
  framework dictates. A `spore.yaml` entry would restate the framework or
  turn into pseudocode.

When in doubt, start in `spore.md`, and promote a fact to `spore.yaml` once
its shape has settled and a check for it would catch a real mistake.
Promoted too early, a moving shape turns every change into churn.

**A record the framework keeps is not copied.** When the framework writes
a fact down in a file of its own — a route table, a schema — that file is
the fact's one home, and verify links it to `spore.md` instead of
comparing it with a copy. A copy is a second record that only verify keeps
honest, and every change then means editing both. What the framework does
not record — which feature a route serves, what a model is for — is what
the spore adds.

**The spore is the project's only spec.** Once a project uses
sporecaster, its intent and structure are written in the spore and nowhere
else: feature write-ups, file maps, architecture notes and drawings of the
schema move into `spore.md` — or into nothing, when the code or the
framework already records them — and are deleted. Rules the code must
follow, such as "live updates are page refreshes, never custom channels",
are Decisions. The file agents read their instructions from points to
`.sporecaster/README.md`, and keeps only what is not about this project's
intent: how to run things, how to behave in this workspace. Two records of
the same intent drift, and an agent cannot tell which one is current.

## Three layers of verification

- **Shape** — `sporecaster verify` confirms the code matches `spore.yaml`.
  Green means the shape is intact, not that the code works: two parts
  with identical signatures can behave completely differently.
- **Intent** — `spore.md` says what the system and each part is *for*. No
  script can check that `eval` computes the right value; this layer rests
  on review. It rots fastest, which is why it is a first-class file and why
  its links to `spore.yaml` are checked.
- **Behaviour** — tests confirm the code does what `spore.md` says. The
  acceptance criteria under each feature are their source, and each test
  names the feature it checks, so verify can see that no feature is left
  without one. Whether the test checks the right thing rests on review.

A component is complete when all three hold.

## Who spore.md is written for

The person who can tell whether the intent is right is the person who
designs and maintains the app. Their knowledge of code can vary. If they
cannot follow
`spore.md`, they cannot review it. Then the top of the top-down check is
missing, and every level below rests on text nobody checked.

Agents write densely by default. They pack a sentence with clauses,
dashes and identifiers, because that is short and complete. It is also
very hard to review. A reviewer has to unpack every sentence before they
can judge it, and after the tenth such change they stop judging. So
`spore.md` is written to teach, in Simplified Technical English. It is
longer, and each sentence can be checked on its own.

## Why spore.md is shaped as it is

Features are the backbone, not pages, because every kind of software has
features and only some have pages. A web app may still group its features
by page inside the features section.

Non-goals stop scope creep as well as goals do: they are what stops an agent
from building, helpfully, the thing nobody wanted.

Guardrails sit beside the acceptance criteria because the two answer
different questions. Acceptance criteria describe what the feature does
today, and change when the feature does. A guardrail is what must survive
every change — the next refactor, a port to another store, an optimisation
— and an agent making that change reads the criteria it is changing, not
the ones it is not. Written as an absolute, a guardrail fails the first
time the design meets reality and gets deleted, so it carries a tolerance.
Written as a comparison without saying which side is right, it turns a
reviewer into a defender of whatever existed first.

Constants are grouped by how safe they are to change because that is the
one thing the code cannot say. `64` in the source looks the same whether a
customer depends on it or someone typed a round number; an agent asked to
make things faster will change either. Writing a load-bearing value in the
spore makes a silent change to it visible in review. Naming an incidental
one gives the next reader permission. Admitting an unvalidated one turns a
value everyone was afraid to touch into a question someone can answer.

Terminology is optional and goes first when it exists, because an
overloaded word misleads silently: a reader who brings their own meaning
of *trip* or *account* to a feature reads every sentence correctly and
understands it wrongly. Agents are especially prone to this, since they
bring the most common meaning of every word.

A feature being replaced is marked, not deleted, because the code still
does what it says until the replacement lands. Deleting it early leaves
behaviour the spore no longer describes; keeping it unmarked leaves two
features that seem to promise opposite things, with nothing to say which
one is on its way out.

Decisions get a section of their own because code records *what* was chosen
and never *why*, and the why disappears fastest when agents make the
changes. Without it, the next person or agent cannot tell a deliberate
constraint from an accident.

Dependencies get a section of their own because each library is a choice
someone made, and one added without a reason is an accident waiting to be
built on. Listing them with their reasons makes adding one a visible
change to the intent, not a line in a lock file.

The template leaves placeholders verify can see, so a spore nobody has
written yet never passes for one that someone has.

A seed is the exception that keeps that rule honest. Some intent cannot be
written in one sitting: a spore drafted from existing code knows what the
code does but not what it is for, and an area split off early may know its
features before its boundaries. Forcing every placeholder out before
verify passes invites a plausible guess, and a guess written as intent is
worse than a question, because the next reader trusts it. So a file may
say it is a seed: its placeholders stay, visible as open questions in
every verify run, while everything else is checked as usual. The status is
read off the placeholders rather than kept up by hand, so a seed cannot
quietly become finished, and a finished file cannot stay a seed. The
sentence after the status says where the content came from, so the next
reader knows how far to trust it.

## Where intent comes from

The code says what the system does. Why it does it — who asked, what they
were trying to achieve, what was tried first — lives in the issue that
asked, the pull request that argued it, the conversation that settled it,
or with the person who built it. So the spore says where its intent came
from: a decision names who made it and when, and a seed's status line says
what its content was drafted from. A reader can then tell a reason someone
gave from a reason someone inferred.

**A stated reason is checked like code.** A wrong reason on correct
behaviour does lasting harm, because the next reader trusts it instead of
working it out again. Before writing why something is so, read the code,
run it or measure it; where the reason is a choice rather than a fact,
say whose.

**An absence is a gap until a person calls it a choice.** Reading intent
off existing code, every missing check, field or case looks deliberate,
because the code cannot say otherwise. Writing one up as a Non-goal or a
Decision turns an accident into policy. Write it as a question instead —
a placeholder in a seed, or an open question in `progress.md` — and let
the person who knows decide.

## Flows

A flow's behaviour lives in `spore.md`, under its feature: the trigger,
what the user sees, the edge cases, the acceptance criteria. This works for
any software — a CLI, a page, an event handler. Its test lives in the
project's own test framework: trigger the action, assert the outcome.

`spore.yaml` adds a flow only where it can check something the test does
not: in Go, the packages that handle it in order, when packages genuinely
pass work along — a pipeline, a command that loads, checks and reports.
Where the framework decides the path, as in Rails, where a controller can
always reach a model, a sequence proves nothing, and `spore.yaml` has no
flows: writing one would describe the same behaviour a second time, next
to the test that already checks it.

## Splitting into areas

A spore is read before every change, so its length is a cost every agent
pays. Once `spore.md` no longer reads in one sitting, split it by area of
the product — lending, catalogue, billing — not by layer: an area is what
a change usually stays inside, so an agent reads the root and one area.
The root keeps what every area needs: the app's intent, the shared
components, the features that cross areas, the app-wide decisions. A
feature or a library that two areas need belongs in the root; that it
does not fit one area is the signal.

Split late rather than early. Areas drawn before the product has shown
where its seams are get redrawn, and every redraw moves features between
files.

## Keeping the halves linked

Zoom 0 checks that the halves still point at each other, not that the prose
is true. Review covers the rest: a shape change should nearly always come
with a `spore.md` change in the same commit — a new command extends a
feature, a new part gets a sentence under *Components*. A shape diff
with no intent diff is the clearest sign of drift. `agents/reviewer.md`
lists what to check on every change and why.

## Evolving the format

Neither file's format is a fixed standard, and neither is this method.
When working with a spore teaches something general — a rule that was
missing, one that misled — note it under *Lessons* in `progress.md`, with
what happened. Lessons are carried to sporecaster and folded into the
guidance every project receives; the episode, not just the rule, is what
lets the next person judge whether the rule fits.

Within a project, hold the principles tightly and the format loosely: when
a new kind of fact matters — state machines, schedules, configuration
schemas — add a section; when a section is only ever filled with
placeholders, remove it. The test stays the same: does the
spore let an agent or a new contributor change the system safely, does
regenerating from it give essentially the code that exists, and does verify
catch it when they diverge?
