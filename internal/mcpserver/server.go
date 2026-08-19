package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"go-mcp/internal/note"
)

type NoteService interface {
	List(
		ctx context.Context,
	) ([]*note.Note, error)

	Create(
		ctx context.Context,
		title string,
		content string,
	) (*note.Note, error)

	Update(
		ctx context.Context,
		id int64,
		title *string,
		content *string,
	) (*note.Note, error)

	Delete(
		ctx context.Context,
		id int64,
	) error
}

type Server struct {
	mcpServer *mcp.Server
	service   NoteService
}

type ListNotesInput struct{}

type CreateNoteInput struct {
	Title string `json:"title" jsonschema:"title of the note"`

	Content string `json:"content,omitempty" jsonschema:"optional content of the note"`
}

type UpdateNoteInput struct {
	ID int64 `json:"id" jsonschema:"ID of the note to update"`

	Title *string `json:"title,omitempty" jsonschema:"new title; omit this field to keep the current title"`

	Content *string `json:"content,omitempty" jsonschema:"new content; omit this field to keep the current content"`
}

type DeleteNoteInput struct {
	ID int64 `json:"id" jsonschema:"ID of the note to permanently delete"`
}

type NoteOutput struct {
	ID      int64  `json:"id" jsonschema:"unique note identifier"`
	Title   string `json:"title" jsonschema:"note title"`
	Content string `json:"content" jsonschema:"note content"`
}

type ListNotesOutput struct {
	Notes []NoteOutput `json:"notes" jsonschema:"all stored notes"`
}

type DeleteNoteOutput struct {
	ID      int64 `json:"id" jsonschema:"ID of the deleted note"`
	Deleted bool  `json:"deleted" jsonschema:"whether the note was deleted"`
}

func New(service NoteService) *Server {
	mcpServer := mcp.NewServer(
		&mcp.Implementation{
			Name:    "go-notes",
			Version: "v0.3.0",
		},
		nil,
	)

	server := &Server{
		mcpServer: mcpServer,
		service:   service,
	}

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "list_notes",
			Description: "List all stored notes ordered by ID",
			Annotations: &mcp.ToolAnnotations{
				Title:         "List notes",
				ReadOnlyHint:  true,
				OpenWorldHint: boolPointer(false),
			},
		},
		server.listNotes,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name: "create_note",
			Description: "Create and persist a new note. " +
				"A non-empty title of at most 200 characters " +
				"is required; content is limited to 10000 characters.",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Create note",
				DestructiveHint: boolPointer(false),
				OpenWorldHint:   boolPointer(false),
			},
		},
		server.createNote,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name: "update_note",
			Description: "Update the title, content, or both " +
				"for an existing note. At least one field is required.",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Update note",
				DestructiveHint: boolPointer(true),
				IdempotentHint:  true,
				OpenWorldHint:   boolPointer(false),
			},
		},
		server.updateNote,
	)

	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name: "delete_note",
			Description: "Permanently delete an existing note " +
				"by its ID. This action cannot be undone.",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Delete note",
				DestructiveHint: boolPointer(true),
				OpenWorldHint:   boolPointer(false),
			},
		},
		server.deleteNote,
	)

	return server
}

func (s *Server) Run(ctx context.Context) error {
	err := s.mcpServer.Run(
		ctx,
		&mcp.StdioTransport{},
	)
	if err != nil {
		return fmt.Errorf("run MCP server: %w", err)
	}

	return nil
}

func (s *Server) listNotes(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	_ ListNotesInput,
) (
	*mcp.CallToolResult,
	ListNotesOutput,
	error,
) {
	notes, err := s.service.List(ctx)
	if err != nil {
		return nil, ListNotesOutput{}, fmt.Errorf(
			"list notes: %w",
			err,
		)
	}

	output := ListNotesOutput{
		Notes: make([]NoteOutput, 0, len(notes)),
	}

	for _, currentNote := range notes {
		output.Notes = append(
			output.Notes,
			toNoteOutput(currentNote),
		)
	}

	return nil, output, nil
}

func (s *Server) createNote(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input CreateNoteInput,
) (
	*mcp.CallToolResult,
	NoteOutput,
	error,
) {
	createdNote, err := s.service.Create(
		ctx,
		input.Title,
		input.Content,
	)
	if err != nil {
		return nil, NoteOutput{}, fmt.Errorf(
			"create note: %w",
			err,
		)
	}

	return nil, toNoteOutput(createdNote), nil
}

func (s *Server) updateNote(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input UpdateNoteInput,
) (
	*mcp.CallToolResult,
	NoteOutput,
	error,
) {
	updatedNote, err := s.service.Update(
		ctx,
		input.ID,
		input.Title,
		input.Content,
	)
	if err != nil {
		return nil, NoteOutput{}, fmt.Errorf(
			"update note: %w",
			err,
		)
	}

	return nil, toNoteOutput(updatedNote), nil
}

func (s *Server) deleteNote(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input DeleteNoteInput,
) (
	*mcp.CallToolResult,
	DeleteNoteOutput,
	error,
) {
	err := s.service.Delete(ctx, input.ID)
	if err != nil {
		return nil, DeleteNoteOutput{}, fmt.Errorf(
			"delete note: %w",
			err,
		)
	}

	return nil, DeleteNoteOutput{
		ID:      input.ID,
		Deleted: true,
	}, nil
}

func toNoteOutput(currentNote *note.Note) NoteOutput {
	return NoteOutput{
		ID:      currentNote.ID(),
		Title:   currentNote.Title(),
		Content: currentNote.Content(),
	}
}

func boolPointer(value bool) *bool {
	return &value
}
