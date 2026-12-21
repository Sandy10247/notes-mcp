# notes-mcp

A Notes MCP server for personal usage.

## Requirements

- Go 1.27+
- PostgreSQL

## Setup

```bash
cp .env.example .env
make migrate
```

The default DSN is `postgres://localhost:5432/notes_mcp?sslmode=disable`. Set `DATABASE_URL` to override it. Startup creates the database if it is missing and applies `migrations/001_init.sql`.

## Tools

- `create_note` — create a note with `title` and optional `body`
- `update_note` — update `title` and/or `body` by `id`
- `list_notes` — list notes, newest first, with optional `limit` and `offset`
- `version` — return the server name and version

## Run

Stdio, for Cursor and other desktop MCP clients:

```bash
make serve
```

Cursor MCP config:

```json
{
  "mcpServers": {
    "notes": {
      "command": "/absolute/path/to/notes-mcp/bin/notes-mcp",
      "args": ["serve"]
    }
  }
}
```

HTTP, as a long-running local server:

```bash
make start
make stop
```

The HTTP endpoint is `http://127.0.0.1:8080/mcp`. Open the `bruno/` folder in Bruno, select the `local` environment, then run `handshake/initialize` and `handshake/initialized` before the tool requests.

Foreground HTTP:

```bash
./bin/notes-mcp serve --http
```

## Test

```bash
go test ./...
go vet ./...
```

Postgres integration tests run when the default database is reachable.
