
---

## Rails

A Rails app already records its own shape: `config/routes.rb` draws the
routes, the model classes declare their associations, `db/schema.rb` lists
the tables and columns, and the `Gemfile` names the gems. The spore copies
none of it. Verify reads those records from the app itself and checks that
they link up with `spore.md`: every model is named under *Components*,
every route is served by a feature, and every gem is listed under
*Dependencies*.

So a Rails `spore.yaml` holds only what names the app:

```yaml
app: library
description: Lends a small library's books to its members.
language: rails
```

The loader rejects every other section, with directions: `packages`,
`goroutines`, `internal_channels`, `error_handling`, `external_channels`
and `flows`. Rails decides the path a request takes, so a feature's Flow in
`spore.md` describes it, and the app's own integration or system tests
check it. Controllers, service objects, jobs and rake tasks are described
in `spore.md`.

The **parts** of a Rails app are its models. Their contract — fields and
associations — is the model files and `db/schema.rb`; `spore.md` says what
each model is for.

### How verify reads the app

Verify boots the app through `bin/rails runner` in the test environment —
with the bundle frozen, so it does not rewrite `Gemfile.lock` — and asks
Rails what it drew and defined. It reads `db/schema.rb` as a file, and
opens no database connection of its own: what the app opens while it boots
is the app's. Should the app's `.bundle/config` unfreeze the bundle and the
boot change `Gemfile.lock`, verify puts it back and fails. It needs what
running the app's tests needs: Ruby, and the app's bundle installed. Until
the app boots, nothing else is checked, and verify says so.

### Models, under Components

Every Active Record model the app defines is named in backticks under
*Components* in `spore.md`, with what it is for:

```markdown
## Components

The data is four models: `Author` and `Book` make the catalogue; `Member`
and `Loan` record who has what.
```

Models a gem defines, such as Active Storage's, are not named. Zoom 1 also
checks that every table in `db/schema.rb` belongs to a model, to a
`has_and_belongs_to_many` join table, or to a gem's model: a table nothing
accounts for is data no model reaches. Zoom 2 checks that every
association is one Rails can resolve, and that each `belongs_to`'s foreign
key is a column of its table — Rails checks neither until the association
is used.

An app that keeps `db/structure.sql` instead of `db/schema.rb`, or uses
several databases, is told that verify does not read it yet.

### Routes, on each feature's Serves line

Each feature lists the routes it serves on a `**Serves.**` line, under its
heading in `spore.md`:

```markdown
### browse-catalogue: Browse the catalogue

Lists books and authors, and shows one of each.

**Serves.** `books#index`, `books#show`, `authors#index`, `authors#show`
```

An entry names routes in one of three ways:

- `controller#action`, as `bin/rails routes` prints it — every route that
  reaches the action, so `root "books#index"` and `GET /books` are one
  entry;
- the constant of a Rack app a route mounts or points to, such as
  `MissionControl::Jobs::Engine`;
- `METHOD /path`, for a route with neither — a redirect, or a block:
  `GET /old-books`. `ANY` names a route that answers every method.

Zoom 2 checks both ways: every route the app's own files draw is served by
exactly one feature, and every entry names a route the app draws. Serving
the PATCH that `resources` draws serves the PUT beside it. A route a gem
draws, such as Devise's, is counted per gem and need not be served; a
feature may still name it. Zoom 2 also checks that every route's
controller has its action, which Rails checks only when the route is
requested.

### By zoom level

| Level | Write | Verify checks |
|---|---|---|
| 1 skeleton | each model, named under *Components* in `spore.md` | the app boots; every model it defines is named; every table has its model |
| 2 connections | a `**Serves.**` line on each feature that has routes; every gem, under *Dependencies* | every route served by one feature, both ways; every action defined; every association valid, with its foreign key; the gems, both ways |
| 3 contracts | nothing: the model files and `db/schema.rb` are the contract | — |

### Areas

A Rails area is `spore/<area>.md` alone: Rails records the shape, so there
is no area `spore.yaml`, and the loader rejects one. Verify reads every
file as one: a model may be named under the *Components* of whichever
file describes it, a route served from any feature's `**Serves.**` line,
and a gem listed under the *Dependencies* of one file.

### Bringing an existing app in

Zoom 1 fails until the app boots, so install its bundle first. Many routes
share a feature; a route that serves none points to a feature `spore.md`
does not have yet — draft it, and add it to the questions for the user.

### Gems, under Dependencies

Every gem the `Gemfile` names is listed under *Dependencies* in
`spore.md`, with why it is there:

```markdown
## Dependencies

- `rails`, `propshaft`, `puma`, `sqlite3`, `debug`, `tzinfo-data` — what
  Rails generates for a new JSON app, kept as generated.
- `pagy` — paginates the catalogue; lighter than kaminari.
```

Zoom 2 compares the list with the gems `Gemfile.lock` lists under
DEPENDENCIES, both ways, from the files alone, so it runs even when the
app does not boot: a gem in the `Gemfile` but not listed fails, and so
does a listed gem the `Gemfile` no longer names. Versions and groups stay
in the `Gemfile`, and the gems those gems depend on are not listed. A gem
that brings routes, models or whole processes with it — Devise, Sidekiq —
also earns a Decision.
