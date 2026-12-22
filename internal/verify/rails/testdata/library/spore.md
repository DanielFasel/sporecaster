# library

## Intent

Lends a small library's books to its members, and tells the library's other
systems what it holds. It is for the librarians who record loans, and for
the systems that list the catalogue.

**Non-goals.** No fines, no reservations, no member accounts.

## Components

A Rails app, JSON only. The data is four models: `Author` and `Book` make
the catalogue; `Member` and `Loan` record who has what. Controllers follow
the routes and hold no rules of their own; `Loans` holds the lending rules,
such as when a loan is due. Rails records the routes, models
and schema itself; each feature below says which routes it serves.

## Features

### browse-catalogue: Browse the catalogue

Lists books and authors, and shows one of each.

**Serves.** `books#index`, `books#show`, `authors#index`, `authors#show`

**Acceptance criteria.**
- Given books, `GET /books` lists them as JSON.

### manage-catalogue: Add a book

**Serves.** `books#create`

**Acceptance criteria.**
- Given a title and an author, `POST /books` adds the book.

### lend-book: Lend a book

**Serves.** `loans#create`

**Acceptance criteria.**
- Given a member and a due date, `POST /books/:book_id/loans` records a loan.

### catalogue-api: Catalogue for other systems

**Serves.** `api/books#index`

**Acceptance criteria.**
- `GET /api/books` lists each book's id and title.

### loan-report: Loan report

The admin screen counting loans, inside the admin engine.

**Serves.** `Kit::Engine`, `reports#index`

**Acceptance criteria.**
- `GET /admin/reports` answers the number of loans.

### health-check: Health check

**Serves.** `health#show`

**Acceptance criteria.**
- `GET /health` answers 200 while the app runs.

## Dependencies

- `rails`, `propshaft`, `puma`, `sqlite3`, `debug`, `tzinfo-data` — what
  Rails generates for a new JSON app, kept as generated.
- `pagy` — paginates the catalogue; lighter than kaminari.

## Decisions

- **JSON only.** The library's own front end is another system. Rejected:
  server-rendered pages, which nobody here would maintain.
