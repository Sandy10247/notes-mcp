package constants

import "time"

const (
	ServerName    = "notes-mcp"
	ServerVersion = "0.1.0"
)

const (
	ToolCreateNote = "create_note"
	ToolUpdateNote = "update_note"
	ToolListNotes  = "list_notes"
	ToolVersion    = "version"
)

const (
	ToolCreateNoteDescription = "Create a note with a title and optional body"
	ToolUpdateNoteDescription = "Update a note title and/or body by id"
	ToolListNotesDescription  = "List notes ordered by most recently updated"
	ToolVersionDescription    = "Return the notes MCP server name and version"
)

const (
	EnvDatabaseURL = "DATABASE_URL"
	EnvHTTPHost    = "NOTES_MCP_HTTP_HOST"
	EnvHTTPPort    = "NOTES_MCP_HTTP_PORT"
	EnvPIDFile     = "NOTES_MCP_PID_FILE"
	EnvLogFile     = "NOTES_MCP_LOG_FILE"
)

const (
	DefaultHTTPHost     = "127.0.0.1"
	DefaultHTTPPort     = "8080"
	DefaultHTTPPath     = "/mcp"
	DefaultDatabaseName = "notes_mcp"
	DefaultDatabaseURL  = "postgres://localhost:5432/notes_mcp?sslmode=disable"
	AdminDatabaseName   = "postgres"
	SSLModeDisable      = "sslmode=disable"
)

const (
	DefaultListLimit  = 50
	MaxListLimit      = 200
	DefaultListOffset = 0
)

const (
	DefaultRunDir  = ".run"
	DefaultPIDFile = ".run/notes-mcp.pid"
	DefaultLogFile = ".run/notes-mcp.log"
	PIDFileMode    = 0o644
	LogFileMode    = 0o644
	RunDirMode     = 0o755
)

const (
	ShutdownTimeout = 10 * time.Second
	StopWaitTimeout = 10 * time.Second
	StopPollPeriod  = 100 * time.Millisecond
	StartTimeout    = 10 * time.Second
	StartPollPeriod = 100 * time.Millisecond
)

const (
	CommandServe   = "serve"
	CommandStart   = "start"
	CommandStop    = "stop"
	CommandMigrate = "migrate"
	FlagHTTP       = "http"
	FlagHTTPUsage  = "serve Streamable HTTP instead of stdio"
)

const (
	TableNotes        = "notes"
	ColumnID          = "id"
	ColumnTitle       = "title"
	ColumnBody        = "body"
	ColumnCreatedAt   = "created_at"
	ColumnUpdatedAt   = "updated_at"
	IndexNotesUpdated = "notes_updated_at_idx"
	ConstraintTitle   = "notes_title_not_blank"
	MigrationInitFile = "001_init.sql"
	SQLCreateDatabase = "CREATE DATABASE"
	SQLDatabaseExists = "SELECT 1 FROM pg_database WHERE datname = $1"
)

const (
	BinaryName      = "notes-mcp"
	MakefileServe   = "serve"
	MakefileStart   = "start"
	MakefileStop    = "stop"
	MakefileMigrate = "migrate"
	MakefileTest    = "test"
	MakefileBuild   = "build"
	BuildOutputDir  = "bin"
)
