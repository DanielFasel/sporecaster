
---

## Rails

How `spore.yaml` maps onto a Rails app, and what verify checks. This first
slice covers the gems, the models with their relations and fields, and the
routes; jobs, mailers and the controllers' authentication guards come
later, and until then belong in `spore.md`.

Verify boots the app through `bin/rails runner` in the test environment —
with the bundle frozen, so it does not rewrite `Gemfile.lock` — and asks
Rails what it drew and defined. It reads `db/schema.rb` and `Gemfile.lock`
as files, and opens no database connection of its own: what the app opens
while it boots is the app's. Should the app's `.bundle/config` unfreeze the
bundle and the boot change `Gemfile.lock`, verify puts it back and fails.
It needs what running the app's tests needs: Ruby, and the app's bundle
installed.

The **parts** of a Rails spore are its models. It has no `packages`,
`goroutines`, `internal_channels`, `error_handling`, cli channels or
`flows`. Rails decides the path a request takes, so a feature's Flow in
`spore.md` describes it, and the app's own integration or system tests
check it; a flow in `spore.yaml` would only say it a second time.
Controllers, service objects, jobs and rake tasks are described in
`spore.md` until their checks exist.

### By zoom level

| Level | Fill in | Verify checks |
|---|---|---|
| 1 skeleton | each model's `name` under `models` | the app boots; the models are the app's, both ways; every table has its model |
| 2 connections | each model's `relations`; `dependencies`; every route the app's own files draw, under an `http` channel, with its `feature:` | relations, gems and routes, both ways |
| 3 contracts | each model's `fields` | the columns of its table, both ways |

### Bringing an existing app in

Zoom 1 fails until the app boots, so install its bundle first. Many routes
share a feature; a route that serves none points to a feature `spore.md`
does not have yet — draft it, and add it to the questions for the user.

### What Rails fixes, and the spore does not restate

- A model's `id`, `created_at` and `updated_at`, and each `belongs_to`'s
  foreign key column.
- A relation's target model when its name implies it: `has_many :books`
  is a `Book`.
- Models that gems define, such as Active Storage's, and their tables.
- `(.:format)` on a route, and the PUT that `resources` draws beside every
  PATCH with the same path and handler.
- Routes that gems draw, such as Active Storage's or Devise's, and mounted
  engines' own routes.

### Models

Every Active Record model the app defines, with its fields and its
relations, each list complete — an empty one means none:

```yaml
models:
  - name: Book
    fields:
      - { name: title, type: string }
      - { name: published_on, type: date }
    relations:
      - { name: author, kind: belongs_to }
      - { name: loans,  kind: has_many }
      - { name: readers, kind: has_many, through: loans, model: Member }
```

- **`fields`** are the columns of the model's table in `db/schema.rb`, by
  name and by the type the schema writes (`string`, `text`, `integer`,
  `date`, `datetime`, `boolean` …), compared both ways at zoom 3. A primary
  key other than `id` is a field like any other; a column `t.column` writes
  with its SQL type, such as MySQL's `enum('a','b')`, has the type's first
  word. Column options, indexes and constraints are left to `spore.md` and
  tests.
- **`relations`** are the model's associations as its code declares them:
  `kind` is the macro (`belongs_to`, `has_many`, `has_one`,
  `has_and_belongs_to_many`, `has_one_attached`, `has_many_attached`,
  `has_rich_text`); `model` the target, written only when the name does not
  imply it, and never for the last three, whose model is Rails's own;
  `through` the relation a `has_many :through` goes through. A composite
  primary key that only the database knows is not checked against the
  associations that use it.

Zoom 2 compares each declared model's relations with its associations, both
ways, on name, kind, target and `through`; fails a relation Rails itself
finds invalid; and checks that each `belongs_to`'s foreign key is a column
of the table. Polymorphic associations cannot be declared yet, and say so.

Zoom 1 checks that the declared models are exactly the models the app
defines, both ways, and that every table `db/schema.rb` creates belongs to a
declared model, a `has_and_belongs_to_many` join table, or a gem's model.
Zoom 0 checks that every model is named under Components in `spore.md`.
An app that keeps `db/structure.sql` instead of `db/schema.rb`, or uses
several databases, is told that verify does not read it yet.

### Dependencies

The gems the `Gemfile` names, by name, as `Gemfile.lock` lists them under
DEPENDENCIES. Their versions and groups stay in the `Gemfile`, and why a gem
is there is a Decision in `spore.md`:

```yaml
dependencies:
  - pagy                     # added to the defaults: catalogue pagination
  - propshaft
  - puma
  - rails
  - sqlite3
```

Checked both ways at zoom 2, from the file alone: a gem in the `Gemfile`
but not declared fails, and so does a declared gem the `Gemfile` does not
name. Adding a gem is a decision — Devise or Sidekiq bring routes, models
and whole processes with them — so it goes through the spore. The gems
those gems depend on are not declared.

### Routes

The app's ways in over HTTP, one line per route, written as
`bin/rails routes` prints them:

```yaml
external_channels:
  - name: web
    type: http
    description: The pages members and librarians use.
    routes:
      - { method: GET,  path: /books,                handler: books#index,  feature: browse-catalogue }
      - { method: POST, path: /books/:book_id/loans, handler: loans#create, feature: lend-book }
  - name: api
    type: http
    description: Read-only JSON for other systems.
    routes:
      - { method: GET, path: /api/books, handler: api/books#index, feature: catalogue-api }
```

A handler is `controller#action`, or the constant of the Rack app the route
mounts or points to. A route that answers every method — `via: :all`, and a
mount that names no verbs — is written `method: ANY`. Controllers are not
declared: checking every route both ways covers every controller that
serves one.

Zoom 2 compares the routes the app's own files draw with the declared ones,
both ways, on method, path and handler, and checks that each controller has
its action. A route drawn by a gem is counted, per gem, and not compared; a
route whose source Rails cannot tell counts as the app's. A redirect cannot
be declared yet, nor can a route to a block or lambda, which has no name to
write: each fails with a direction.
