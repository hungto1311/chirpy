# Chirpy Conventions

Quick reference for keeping changes consistent and easy to maintain as Chirpy grows.

## Project Structure

- `main.go` — bootstrap only: load `.env`, connect to PostgreSQL (`DB_URL`), read `PLATFORM`, construct `api.NewConfig(...)`, and start `http.Server` on `:8080`.
- `internal/api/` — HTTP layer, grouped by responsibility/domain:
  - `api.go` — `Config` struct, `NewConfig`, and `Routes()` (route registration + `/app/` file server).
  - `json.go` — `respondWithJSON` and `respondWithError` helpers (returns `{"error": "..."}` and logs `>= 500` responses).
  - `middleware.go` — HTTP middleware (e.g., `middlewareMetricsInc`).
  - `health.go` — readiness check (`GET /api/healthz`).
  - `admin.go` — admin endpoints (`GET /admin/metrics`, `POST /admin/reset`).
  - `users.go` — user response struct and handlers (`POST /api/users`).
  - `chirps.go` — chirp response struct, validation helpers, and handlers (`POST /api/chirps`).
- `internal/database/` — `sqlc`-generated PostgreSQL query code. **Do not edit manually**; regenerate from `sql/`.
- `sql/schema/` — sequential `goose` migrations with `-- +goose Up` and `-- +goose Down` (e.g., `001_users.sql`, `002_chirps.sql`).
- `sql/queries/` — `sqlc` query files annotated with `-- name: <Name> :<cardinality>` (e.g., `users.sql`, `chirps.sql`).
- `sqlc.yaml` — `sqlc` config mapping `sql/schema` and `sql/queries` (PostgreSQL) to `internal/database`.
- New non-HTTP packages — place reusable logic under `internal/<package>/` (e.g., `internal/auth/` for password hashing and token helpers) instead of putting it in `internal/api/`.

## Adding a New Feature

1. **Add a migration** — create the next numbered file in `sql/schema/` (e.g., `003_<name>.sql`) with both `-- +goose Up` and `-- +goose Down` blocks, and run your migration against the database.
2. **Add SQL queries** — write or extend `sql/queries/<domain>.sql` using `-- name: <QueryName> :one`, `:many`, or `:exec`.
3. **Regenerate database code** — run:
   ```sh
   sqlc generate
   ```
   This updates `internal/database/` based on `sqlc.yaml`.
4. **Implement the handler** — add handlers and API response structs (with `json` tags, matching `User` and `Chirp`) to the existing `internal/api/<domain>.go` or create a new file for a new domain.
5. **Register the route** — add the route in `internal/api/api.go` inside `(cfg *Config) Routes()` using Go's method+path pattern (e.g., `GET /api/chirps`).
6. **Use JSON helpers** — return responses through `respondWithJSON` and `respondWithError` from `internal/api/json.go` to keep status handling, content types, and 5xx logging consistent.
7. **Keep `main.go` minimal** — only edit `main.go` when adding new environment variables, top-level dependencies (passed into `api.NewConfig`), or server configuration.
8. **Verify before committing**:
   ```sh
   gofmt -w .
   go vet ./...
   go build ./...
   ```

## Commit Conventions

Use **Conventional Commits**:

```text
<type>(<scope>): <short imperative summary>
```

| Type | Scope (optional) | Chirpy example |
| --- | --- | --- |
| `feat` | `db` | `feat(db): add password hash column to users` |
| `feat` | `api` | `feat(api): add GET /api/chirps endpoint` |
| `feat` | `auth` | `feat(auth): add bcrypt password hashing helpers` |
| `fix` | `api` | `fix(api): return 400 on invalid JSON body` |
| `refactor` | any / omit | `refactor(api): extract chirp validation helper` |
| `test` | any / omit | `test(auth): cover password verification errors` |
| `chore` | any / omit | `chore: update sqlc generated files` |

**Rule of thumb:** keep each commit to one small, buildable change. If your commit message needs "and" to connect unrelated changes, split it into separate commits.

## Repo Hygiene

- `.gitignore` excludes `.env`, `out`, and `chirpy`.
- Keep local secrets (`.env`, API keys, DB credentials) and compiled binaries out of git.
