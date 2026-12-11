# LessonHub

LessonHub is a SaaS platform for private tutors: manage students, schedule lessons,
track attendance, payments and lesson subscriptions — all in one place.

> **Status:** early development. The application foundation is in place
> (configuration, database connection and migrations, HTTP server with graceful shutdown);
> business features are coming next.

## Tech stack

- **Go** — backend, standard library `net/http`, `log/slog`
- **PostgreSQL 17** — database, accessed via [pgx](https://github.com/jackc/pgx)
- **goose** — database migrations
- **Docker Compose** — local database

## Requirements

- [Go](https://go.dev/dl/) 1.26+
- [Docker](https://www.docker.com/) with Docker Compose
- [goose](https://github.com/pressly/goose) — migration tool:

  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

- `make` — preinstalled on most Linux and macOS systems. On Windows:

  ```powershell
  winget install ezwinports.make
  ```

## Quick start

1. Clone the repository:

   ```bash
   git clone https://github.com/Keyrozenxz/lessonhub.git
   cd lessonhub
   ```

2. Create a local environment file from the template:

   ```bash
   cp .env.example .env
   ```

   On Windows PowerShell: `Copy-Item .env.example .env`

3. Start PostgreSQL:

   ```bash
   make db-up
   ```

4. Apply database migrations:

   ```bash
   make migrate-up
   ```

5. Run the API:

   ```bash
   make run
   ```

6. Check that it works:

   ```bash
   curl http://localhost:8080/health
   ```

   Expected response: `{"status":"ok"}`

Press `Ctrl+C` to stop the server gracefully.

## Make commands

| Command                              | Description                                  |
|--------------------------------------|----------------------------------------------|
| `make run`                           | Run the API                                  |
| `make build`                         | Build the binary into `bin/api.exe`          |
| `make db-up`                         | Start PostgreSQL in Docker                   |
| `make db-down`                       | Stop PostgreSQL                              |
| `make migrate-up`                    | Apply all pending migrations                 |
| `make migrate-down`                  | Roll back the last applied migration         |
| `make migrate-status`                | Show which migrations are applied            |
| `make migrate-create name=<name>`    | Create a new SQL migration file              |

Example: `make migrate-create name=create_students`

## Configuration

The application is configured via environment variables. For local development
they are loaded from the `.env` file; in other environments, set them directly.
All variables are required.

| Variable      | Description                | Example        |
|---------------|----------------------------|----------------|
| `DB_HOST`     | PostgreSQL host            | `localhost`    |
| `DB_PORT`     | PostgreSQL port            | `5433`         |
| `DB_USER`     | PostgreSQL user            | `lessonhub`    |
| `DB_PASSWORD` | PostgreSQL password        | `dev_password` |
| `DB_NAME`     | PostgreSQL database name   | `lessonhub`    |
| `HTTP_ADDR`   | HTTP server listen address | `:8080`        |

The migration tool reads its own variables from the same `.env` file:

| Variable              | Description                     | Example                                                                     |
|-----------------------|---------------------------------|-----------------------------------------------------------------------------|
| `GOOSE_DRIVER`        | Database driver                 | `postgres`                                                                  |
| `GOOSE_DBSTRING`      | Database connection string      | `postgres://lessonhub:dev_password@localhost:5433/lessonhub?sslmode=disable` |
| `GOOSE_MIGRATION_DIR` | Directory with migration files  | `./migrations`                                                              |

> **Why port 5433?** The Docker container exposes PostgreSQL on host port `5433`
> instead of the default `5432` to avoid conflicts with a locally installed PostgreSQL.

## Project structure

```
cmd/api/                 application entry point: wiring and startup
internal/config/         loading configuration from environment
internal/database/       PostgreSQL connection pool
internal/transport/http/ HTTP server and routing
migrations/              SQL database migrations (goose)
```