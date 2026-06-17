# User Age API

Go + Fiber REST API for managing users with dynamically calculated age.

## Stack
- GoFiber (HTTP framework)
- PostgreSQL + SQLC (DB layer)
- go-playground/validator (input validation)
- Uber Zap (logging)

## Setup

1. Start Postgres (or use docker-compose):
docker-compose up -d db

2. Run migration:
psql "$DB_DSN" -f db/migrations/000001_create_users.up.sql

3. (Optional) Regenerate sqlc code after editing db/queries/users.sql:
sqlc generate

4. Run the server:
go run ./cmd/server

   Or with Docker:
docker-compose up --build

Server runs on `:3000` by default. Override with `PORT` and `DB_DSN` env vars.

## Endpoints

| Method | Path        | Description          |
|--------|-------------|----------------------|
| POST   | /users      | Create user          |
| GET    | /users      | List users (paginated, ?page=&page_size=) |
| GET    | /users/:id  | Get user (with age)  |
| PUT    | /users/:id  | Update user          |
| DELETE | /users/:id  | Delete user          |

## Tests
go test ./...