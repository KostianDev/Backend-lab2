# Backend KPI Lab 2

This repository contains the solution for *Server-Side Technologies – Lab 2*. The goal is to build and test a basic REST API for managing users, expense categories, and expense records without relying on an external database.

## Prerequisites

- Go 1.25.3 or newer. Install from [go.dev/dl](https://go.dev/dl/) and ensure `go` is available on your `PATH` (`go version`).
- Docker Engine for containerized workflows.
- Docker Compose plugin for running the service via Compose.

## Local development

```bash
# Fetch dependencies (optional if go.sum already present)
go mod tidy

# Run the service locally on the default port (8080)
go run ./src/cmd/app

# Execute automated unit tests
go test ./...
```

The service listens on port `8080` by default. Set `PORT` before running to use another port.

### Available endpoints

- `POST /user` – create a user (`{"name":"Alice"}`).
- `GET /users` – list all users.
- `GET /user/<user_id>` – fetch a single user.
- `DELETE /user/<user_id>` – delete a user.
- `POST /category` – create an expense category (`{"name":"Food"}`).
- `GET /category` – list all categories.
- `DELETE /category?id=<category_id>` – delete a category.
- `POST /record` – create an expense record (`{"user_id":1,"category_id":1,"amount":12.5}`).
- `GET /record` – filter records by `user_id` and/or `category_id`; at least one parameter is required.
- `GET /record/<record_id>` – fetch a single record.
- `DELETE /record/<record_id>` – delete a record.

### Example cURL session

```bash
# Create a user
curl -X POST http://localhost:8080/user \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice"}'

# Create a category
curl -X POST http://localhost:8080/category \
  -H 'Content-Type: application/json' \
  -d '{"name":"Food"}'

# Create an expense record
curl -X POST http://localhost:8080/record \
  -H 'Content-Type: application/json' \
  -d '{"user_id":1,"category_id":1,"amount":25.0}'

# List records by user
curl "http://localhost:8080/record?user_id=1"
```

## Docker workflow

```bash
# Build the container image
docker build -t lab2-expense-api:latest .

# Run the container
docker run --rm -p 8080:8080 lab2-expense-api:latest
```

## Docker Compose

```bash
# Build and start the service
docker compose up --build
```

The Compose configuration maps host port `8080` to the container service port and sets `GIN_MODE=release`.

## Troubleshooting

- Missing Go toolchain: install from [go.dev/dl](https://go.dev/dl/) and check `go version`.
- Port conflicts: set `PORT` to an available port before running (`PORT=9090 go run ./src/cmd/app`).
- Dependency issues: re-run `go mod tidy` to sync `go.sum`.
- Docker build failures: ensure the project structure matches (`src/cmd/app`), then rebuild with `docker compose build --no-cache` if necessary.
