# library

## Intent

Lends a small library's books to its members, and tells the library's other
systems what it holds. It is for the librarians who record loans, and for
the systems that list the catalogue.

**Non-goals.** No fines, no reservations, no member accounts.

## Components

A Rails app, JSON only. The data is four models: `Author` and `Book` make
the catalogue; `Member` and `Loan` record who has what. Controllers follow
the routes and hold no rules of their own; spore.yaml covers the routes and
the models, and this file alone covers what the controllers do.

## Features

### browse-catalogue: Browse the catalogue

Lists books and authors, and shows one of each.

**Acceptance criteria.**
- Given books, `GET /books` lists them as JSON.

### manage-catalogue: Add a book

**Acceptance criteria.**
- Given a title and an author, `POST /books` adds the book.

### lend-book: Lend a book

**Acceptance criteria.**
- Given a member and a due date, `POST /books/:book_id/loans` records a loan.

### catalogue-api: Catalogue for other systems

**Acceptance criteria.**
- `GET /api/books` lists each book's id and title.

### health-check: Health check

**Acceptance criteria.**
- `GET /health` answers 200 while the app runs.

## Decisions

- **JSON only.** The library's own front end is another system. Rejected:
  server-rendered pages, which nobody here would maintain.
