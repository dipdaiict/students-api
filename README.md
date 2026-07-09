# students-api

A small REST API for managing student records, built while learning Go. It
covers routing, config loading, structured logging, request validation,
SQLite persistence via an interface-based storage layer, and graceful
shutdown — the core pieces you'd find in most real Go HTTP services.

## Project structure

```
cmd/students-api/main.go        entrypoint: wires config, storage, routes, server
internal/config/                loads YAML config (+ env vars) into a Config struct
internal/types/                 Student struct (JSON + validator tags)
internal/storage/                Storage interface (what a handler depends on)
internal/storage/sqlite/        SQLite implementation of Storage
internal/http/handlers/student/ HTTP handlers (Health, Create, GetStudents, ...)
internal/utils/response/        JSON response helpers (Success/GeneralError/...)
config/local.yaml               local dev config
```

## Getting started

```bash
go mod tidy
go run cmd/students-api/main.go --config=config/local.yaml
```

Config can also be supplied via the `CONFIG_PATH` environment variable
instead of the `--config` flag. The server address and SQLite file path
come from `config/local.yaml`:

```yaml
env: "dev"
storage_path: "storage/storage.db"
http_server:
  address: "localhost:8082"
```

## API

| Method | Path                    | Description               |
|--------|-------------------------|----------------------------|
| GET    | `/api/student/healthz`  | Health check               |
| POST   | `/api/student`          | Create a student            |
| GET    | `/api/students`         | List all students          |
| GET    | `/api/students/{id}`    | Get a student by id         |
| PUT    | `/api/students/{id}`    | Update a student by id      |
| DELETE | `/api/students/{id}`    | Delete a student by id      |

Student JSON body (used by Create/Update):

```json
{
  "name": "Ada Lovelace",
  "email": "ada@example.com",
  "age": 28
}
```

`name`, `email`, and `age` are required (enforced via
`go-playground/validator` tags on `types.Student`).

### Example requests

```bash
curl -X POST localhost:8082/api/student \
  -H "Content-Type: application/json" \
  -d '{"name":"Ada Lovelace","email":"ada@example.com","age":28}'

curl localhost:8082/api/students
curl localhost:8082/api/students/1
curl -X PUT localhost:8082/api/students/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ada L.","email":"ada@example.com","age":29}'
curl -X DELETE localhost:8082/api/students/1
```

## Go concepts this project touches

- **`net/http.ServeMux` method + path-parameter routing** (`GET /api/students/{id}`)
  introduced in Go 1.22, read via `r.PathValue("id")`.
- **Interfaces for dependency injection** — handlers depend on the
  `storage.Storage` interface, not the concrete `sqlite.SQLite` type, so the
  storage backend could be swapped without touching handler code.
- **Struct tags** — `json:"..."` for (de)serialization and `validate:"..."`
  for request validation, both read via reflection.
- **`log/slog`** for structured logging instead of the plain `log` package.
- **Config loading** with `cleanenv`, reading YAML plus environment variable
  overrides into a typed `Config` struct.
- **Graceful shutdown** — `main.go` listens for `SIGINT`/`SIGTERM` and calls
  `server.Shutdown(ctx)` with a timeout instead of killing the process
  immediately.
- **`database/sql`** with a pure-Go SQLite driver (`modernc.org/sqlite`) —
  `Prepare`/`Exec`/`Query`/`QueryRow`, and using `sql.ErrNoRows` to detect a
  missing row.

## Notes / possible next steps

- No tests yet — a natural next step is adding handler tests with
  `httptest`, and storage tests against a temp SQLite file.
- No auth — every endpoint is open.
- Errors are returned as flat JSON (`{"status":"Error","error":"..."}`);
  could be extended with error codes if this grows further.
