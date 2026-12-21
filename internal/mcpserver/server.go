package mcpserver

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sandilya/notes-mcp/internal/constants"
	"github.com/sandilya/notes-mcp/internal/notes"
)

type Server struct {
	mcp     *mcp.Server
	service *notes.Service
	logger  *slog.Logger
}

func New(service *notes.Service, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}

	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    constants.ServerName,
		Version: constants.ServerVersion,
	}, nil)

	s := &Server{
		mcp:     mcpServer,
		service: service,
		logger:  logger,
	}
	s.registerTools()
	return s
}

func (s *Server) MCP() *mcp.Server {
	return s.mcp
}

func (s *Server) registerTools() {
	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        constants.ToolCreateNote,
		Description: constants.ToolCreateNoteDescription,
	}, s.createNote)

	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        constants.ToolUpdateNote,
		Description: constants.ToolUpdateNoteDescription,
	}, s.updateNote)

	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        constants.ToolListNotes,
		Description: constants.ToolListNotesDescription,
	}, s.listNotes)

	mcp.AddTool(s.mcp, &mcp.Tool{
		Name:        constants.ToolVersion,
		Description: constants.ToolVersionDescription,
	}, s.version)
}

func (s *Server) createNote(ctx context.Context, _ *mcp.CallToolRequest, in createNoteInput) (*mcp.CallToolResult, noteOutput, error) {
	note, err := s.service.Create(ctx, notes.CreateInput{Title: in.Title, Body: in.Body})
	if err != nil {
		return nil, noteOutput{}, err
	}
	return nil, noteOutput{Note: note}, nil
}

func (s *Server) updateNote(ctx context.Context, _ *mcp.CallToolRequest, in updateNoteInput) (*mcp.CallToolResult, noteOutput, error) {
	note, err := s.service.Update(ctx, notes.UpdateInput{ID: in.ID, Title: in.Title, Body: in.Body})
	if err != nil {
		return nil, noteOutput{}, err
	}
	return nil, noteOutput{Note: note}, nil
}

func (s *Server) listNotes(ctx context.Context, _ *mcp.CallToolRequest, in listNotesInput) (*mcp.CallToolResult, notes.ListResult, error) {
	result, err := s.service.List(ctx, notes.ListInput{Limit: in.Limit, Offset: in.Offset})
	if err != nil {
		return nil, notes.ListResult{}, err
	}
	return nil, result, nil
}

func (s *Server) version(_ context.Context, _ *mcp.CallToolRequest, _ versionInput) (*mcp.CallToolResult, versionOutput, error) {
	return nil, versionOutput{
		Name:    constants.ServerName,
		Version: constants.ServerVersion,
	}, nil
}
