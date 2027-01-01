# ieat-backend

Backend for the IEAT POS app (turns menu photos into orders). Go + Fiber v3 + GORM + PostgreSQL.

## Requirements

- Go 1.26+
- PostgreSQL 15+
- `psql` (for running migrations)

## Setup

1. Create `.env` in the project root:

   ```env
   DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=disable
   GOOGLE_CLIENT_ID=...
   GOOGLE_CLIENT_SECRET=...
   GOOGLE_REDIRECT_URL=http://localhost:8080/v1/auth/google/callback
   SESSION_SECRET=...   # at least 32 characters: openssl rand -hex 32
   FRONTEND_URL=http://localhost:3000
   ```

2. Run the migrations in order:

   ```bash
   for f in migrations/*.up.sql; do psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$f"; done
   ```

   To roll back, run the matching `*.down.sql` files in reverse order.

3. Start the server:

   ```bash
   go run ./cmd
   ```

   The server listens on `:8080`.

## API docs (Swagger)

- UI: http://localhost:8080/swagger
- Spec: http://localhost:8080/swagger.json

After changing any Swagger annotation, regenerate the docs:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
~/go/bin/swag init -g cmd/main.go -o docs --parseInternal
```

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/v1/auth/google/login` | Redirect to Google |
| GET | `/v1/auth/google/callback` | Finish login, set the session cookie |
| GET | `/v1/auth/me` | Get the signed-in user |
| POST | `/v1/auth/logout` | Clear the session cookie |
| GET | `/api/v1/users/{id}` | Get a user by ID |
| GET | `/api/v1/me/sales` | Daily sales totals (`days`, 1-30, default 7) |
| GET | `/api/v1/me/sales/top-menus` | Top menus by revenue for a day (`date`, `limit`) |

## Project layout

```
cmd/                 entry point (main, general Swagger info)
internal/
  app/               wiring: DB, Fiber server, routes
  config/            loads environment variables
  controller/        HTTP handlers (restapi/v1)
  usecase/           business logic
  repo/              repository interfaces and GORM implementations
  entity/            GORM models (one file per table)
  platform/postgres/ database connection
migrations/          SQL schema (golang-migrate naming, applied with psql)
docs/                generated Swagger files
```

## Notes

- The schema is created by SQL migrations only. GORM does not run `AutoMigrate`, so GORM tags such as `size` or `not null` do not change the database.
- Primary keys are `BIGSERIAL` integers.
- Protect a route with `RequireAuth(sessions)` and read the user with `currentUserID(c)`.
