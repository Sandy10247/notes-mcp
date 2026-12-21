package mcpserver

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/errs"
	"github.com/sandilya/notes-mcp/internal/notes"
)

type fakeStore struct {
	notes []notes.Note
}

func (f *fakeStore) Create(_ context.Context, title, body string) (notes.Note, error) {
	note := notes.Note{ID: "11111111-1111-1111-1111-111111111111", Title: title, Body: body}
	f.notes = append(f.notes, note)
	return note, nil
}

func (f *fakeStore) Update(_ context.Context, id string, title, body *string) (notes.Note, error) {
	for i, note := range f.notes {
		if note.ID != id {
			continue
		}
		if title != nil {
			note.Title = *title
		}
		if body != nil {
			note.Body = *body
		}
		f.notes[i] = note
		return note, nil
	}
	return notes.Note{}, errs.NotFound(id)
}

func (f *fakeStore) List(_ context.Context, limit, offset int) ([]notes.Note, error) {
	if offset >= len(f.notes) {
		return []notes.Note{}, nil
	}
	end := offset + limit
	if end > len(f.notes) {
		end = len(f.notes)
	}
	out := make([]notes.Note, end-offset)
	copy(out, f.notes[offset:end])
	return out, nil
}

func (f *fakeStore) Close() {}

func TestToolsCreateListUpdateAndVersion(t *testing.T) {
	ctx := context.Background()
	server := New(notes.NewService(&fakeStore{}), nil)

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	if _, err := server.MCP().Connect(ctx, serverTransport, nil); err != nil {
		t.Fatal(err)
	}
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	versionRes, err := session.CallTool(ctx, &mcp.CallToolParams{Name: constants.ToolVersion})
	if err != nil {
		t.Fatal(err)
	}
	if versionRes.IsError {
		t.Fatalf("version failed: %+v", versionRes)
	}

	createRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: constants.ToolCreateNote,
		Arguments: map[string]any{
			"title": "first",
			"body":  "hello",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if createRes.IsError {
		t.Fatalf("create failed: %+v", createRes)
	}

	listRes, err := session.CallTool(ctx, &mcp.CallToolParams{Name: constants.ToolListNotes})
	if err != nil {
		t.Fatal(err)
	}
	if listRes.IsError {
		t.Fatalf("list failed: %+v", listRes)
	}

	updateRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: constants.ToolUpdateNote,
		Arguments: map[string]any{
			"id":    "11111111-1111-1111-1111-111111111111",
			"title": "updated",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updateRes.IsError {
		t.Fatalf("update failed: %+v", updateRes)
	}
}
