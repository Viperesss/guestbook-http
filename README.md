# Guestbook (Go)

A simple web application “Guestbook” written in Go using only the standard library.

The project implements a basic HTTP server, form handling, and file-based storage without any third-party dependencies.

---

## Features

* View guestbook entries
* Add new entries via an HTML form
* Store data in a text file
* Use HTML templates (`html/template`)
* Handle HTTP requests with `net/http`

---

## Project Structure

```
.
├── main.go
├── handler/
│   ├── handler.go
├── utils/
│   ├── utils.go
├── view.html
├── new.html
└── signatures.txt
```

---

## Run the Project

1. Clone the repository:

```bash
git clone https://github.com/Viperesss/guestbook-http.git
cd guestbook-http
```

2. Run the server:

```bash
go run main.go
```

3. Open in your browser:

```
http://localhost:8080/guestbook
```

---

## How It Works

* `ViewHandler` — renders the list of entries
* `NewHandler` — displays the form to add a new entry
* `CreateHandler` — handles POST requests and saves data to a file
* `utils` — helper functions for file operations and error handling

---

## Current Limitations

This is a learning project and includes several simplifications:

* No proper HTTP-level error handling (uses `log.Fatal`)
* No protection against concurrent file writes
* No input validation
* No middleware (logging, recover, etc.)
* No layered architecture (service/repository)

---

## Planned Improvements

The project will be gradually improved:

* [x] Remove `log.Fatal` from handlers
* [x] Add proper error handling (`http.Error`)
* [ ] Implement middleware (recover, logging)
* [x] Add synchronization for writes (mutex)
* [x] Validate user input
* [ ] Enforce HTTP methods (GET/POST)
* [ ] Refactor project structure (clean architecture)
* [ ] Graceful shutdown
* [ ] Structured logging (zap/logrus)
* [ ] Switch to a router (chi/gin)
* [ ] Replace file storage with a database (SQLite/PostgreSQL)

---

## Tech Stack

* Go (standard library)
* net/http
* html/template

---

## Notes

Initially implemented following *Head First Go*, then iteratively improved with a focus on real-world backend practices.