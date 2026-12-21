# notes-mcp

Personal notes MCP server written in Go. Tools: `create_note`, `update_note`, `list_notes`, `version`. Storage is PostgreSQL.

## Layout

- `cmd/notes-mcp` — CLI (`serve`, `start`, `stop`, `migrate`)
- `internal/constants` — every constant lives here
- `internal/errs` — every package-level error lives here
- `internal/config` — environment loading
- `internal/notes` — domain validation, service, and Store interface
- `internal/store/postgres` — pgx implementation and migrations
- `internal/mcpserver` — MCP tool wiring
- `internal/lifecycle` — HTTP start/stop via PID file
- `migrations` — SQL schema
- `bruno` — Bruno OpenCollection client for the HTTP MCP server

## Rules

- Put new constants in `internal/constants`. Do not scatter magic strings, default ports, tool names, or env keys.
- Put new sentinel errors and wrappers in `internal/errs`. Do not call `errors.New` in other packages.
- Keep MCP handlers thin: validate through the notes service, then return typed output.
- Log to stderr. Stdio transport uses stdout for JSON-RPC.
- Apply schema with `notes-mcp migrate` or by starting the server; startup migrate is idempotent.

## Run

```bash
make migrate
make serve          # stdio
make start          # background HTTP at http://127.0.0.1:8080/mcp
make stop
go test ./...
go vet ./...
```

Default DSN: `postgres://localhost:5432/notes_mcp?sslmode=disable`. Override with `DATABASE_URL`.

## Branch

Work on a feature branch. Do not commit unless asked.
