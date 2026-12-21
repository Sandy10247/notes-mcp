package mcpserver

import (
	"github.com/sandilya/notes-mcp/internal/notes"
)

type createNoteInput struct {
	Title string `json:"title" jsonschema:"note title"`
	Body  string `json:"body,omitempty" jsonschema:"note body"`
}

type updateNoteInput struct {
	ID    string  `json:"id" jsonschema:"note id"`
	Title *string `json:"title,omitempty" jsonschema:"updated note title"`
	Body  *string `json:"body,omitempty" jsonschema:"updated note body"`
}

type listNotesInput struct {
	Limit  int `json:"limit,omitempty" jsonschema:"maximum number of notes to return"`
	Offset int `json:"offset,omitempty" jsonschema:"number of notes to skip"`
}

type versionInput struct{}

type noteOutput struct {
	Note notes.Note `json:"note"`
}

type versionOutput struct {
	Name    string `json:"name" jsonschema:"server name"`
	Version string `json:"version" jsonschema:"server version"`
}
