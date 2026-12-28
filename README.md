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
| GET | `/v1/users/{id}` | Get a user by UUID |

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
- Primary keys are UUIDs (`gen_random_uuid()`).
