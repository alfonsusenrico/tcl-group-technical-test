# TCL Group Technical Test Submission

This repository contains my updated solution for the Task Manager API technical test.

## Setup

Install dependencies:

```bash
go mod tidy
```

Run the server:

```bash
go run .
```

Run the tests:

```bash
go test ./...
go test -race ./...
```

The server runs at:

```text
http://localhost:3000
```

## Available Endpoints

- `GET /tasks`
- `GET /tasks/:id`
- `POST /tasks`
- `DELETE /tasks/:id`

## Issues Found

- `GET /tasks/:id` returned `200 OK` even when the ID was invalid or the task did not exist.
- `DELETE /tasks/:id` always returned success, even when no task was deleted.
- `POST /tasks` accepted invalid payloads such as malformed JSON, duplicate IDs, missing or empty titles, and unknown fields.
- Error responses were inconsistent. Some errors were returned as JSON, while others were returned as plain text.
- The in-memory task store was not safe for concurrent access. Running with `go test -race` showed data races.
- `main.go` ignored the server startup error.
- There were no tests covering the API behavior.

## Fixes Implemented

- Added validation for task IDs in route parameters.
- Returned `400 Bad Request` for invalid IDs.
- Returned `404 Not Found` for missing tasks.
- Returned `201 Created` for successful task creation.
- Returned `409 Conflict` when creating a task with a duplicate ID.
- Added stricter JSON parsing for `POST /tasks`.
- Rejected unknown fields in the request body.
- Required `Content-Type: application/json`.
- Required `id` to be a positive integer.
- Required `title` to be present and not empty after trimming whitespace.
- Added a centralized Fiber error handler so API errors now use a consistent JSON format.
- Updated the in-memory store to use `sync.RWMutex`.
- Returned copies of task data instead of exposing shared internal state directly.
- Added duplicate ID protection inside the store.
- Made delete operations report whether a task was actually found and removed.
- Added HTTP-level tests for the main API behavior.
- Added a concurrent store test for `go test -race`.

## Improvements

- Consistent error responses
- Input validation
