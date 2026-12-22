
---

## Rails

How `spore.yaml` maps onto a Rails app, and what verify checks. Rails
support is being built: until every check below has landed, verify fails a
Rails spore with "not implemented" rather than pass over it.

Verify boots the app through `bin/rails runner` in the test environment —
with the bundle frozen, so it never rewrites `Gemfile.lock` — and asks Rails
what it drew and defined. It reads `db/schema.rb` and `Gemfile.lock` as
files, and connects to no database. It needs what running the app's tests
needs: Ruby, and the app's bundle installed.

A Rails spore has no `packages`, `goroutines`, `internal_channels`,
`error_handling` or cli channels, and its flows have no steps: Rails decides
the path a request takes. Controllers, service objects, jobs and rake tasks
are described in `spore.md` until their checks exist.

### What Rails fixes, and the spore does not restate

- `(.:format)` on a route, and the PUT that `resources` draws beside every
  PATCH with the same path and handler.
- Routes that gems draw, such as Active Storage's or Devise's, and mounted
  engines' own routes.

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

A handler is `controller#action`. A mounted app is written `method: ANY`,
with the mounted constant as its handler. Controllers are not declared:
checking every route both ways covers every controller that serves one.

### Flows

A Rails flow has a trigger, an outcome and its feature, and no steps:

```yaml
flows:
  - name: lend-book
    feature: lend-book
    trigger: POST /books/:book_id/loans from the book's page
    outcome: a loan of the book to the member; the book's page shows it as lent
```
