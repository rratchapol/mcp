package mcpserver

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"go-mcp/internal/memory"
	"go-mcp/internal/note"
)

func TestServerExposesCRUDTools(t *testing.T) {
	service := note.NewService(memory.NewNoteRepository())
	session := connectTestClient(t, service)

	result, err := session.ListTools(
		context.Background(),
		&mcp.ListToolsParams{},
	)
	if err != nil {
		t.Fatalf("ListTools() returned error: %v", err)
	}

	wantedTools := map[string]bool{
		"list_notes":  false,
		"create_note": false,
		"update_note": false,
		"delete_note": false,
	}

	for _, tool := range result.Tools {
		if _, exists := wantedTools[tool.Name]; exists {
			wantedTools[tool.Name] = true
		}
	}

	for toolName, found := range wantedTools {
		if !found {
			t.Errorf("tool %q was not registered", toolName)
		}
	}
}

func TestServerCRUDToolsWorkTogether(t *testing.T) {
	service := note.NewService(memory.NewNoteRepository())
	session := connectTestClient(t, service)
	ctx := context.Background()

	createdNote := callTool[NoteOutput](
		t,
		ctx,
		session,
		"create_note",
		map[string]any{
			"title":   "Created through MCP test",
			"content": "original content",
		},
	)

	if createdNote.ID != 1 {
		t.Errorf("created note ID = %d; want 1", createdNote.ID)
	}

	newTitle := "Updated through MCP test"
	updatedNote := callTool[NoteOutput](
		t,
		ctx,
		session,
		"update_note",
		map[string]any{
			"id":    createdNote.ID,
			"title": newTitle,
		},
	)

	if updatedNote.Title != newTitle {
		t.Errorf(
			"updated note title = %q; want %q",
			updatedNote.Title,
			newTitle,
		)
	}

	listedNotes := callTool[ListNotesOutput](
		t,
		ctx,
		session,
		"list_notes",
		map[string]any{},
	)
	if len(listedNotes.Notes) != 1 {
		t.Fatalf(
			"list_notes returned %d notes; want 1",
			len(listedNotes.Notes),
		)
	}

	deletedNote := callTool[DeleteNoteOutput](
		t,
		ctx,
		session,
		"delete_note",
		map[string]any{"id": createdNote.ID},
	)
	if !deletedNote.Deleted || deletedNote.ID != createdNote.ID {
		t.Errorf(
			"delete result = %+v; want ID %d deleted",
			deletedNote,
			createdNote.ID,
		)
	}
}

func TestCreateToolReturnsDomainValidationError(t *testing.T) {
	service := note.NewService(memory.NewNoteRepository())
	session := connectTestClient(t, service)

	result, err := session.CallTool(
		context.Background(),
		&mcp.CallToolParams{
			Name: "create_note",
			Arguments: map[string]any{
				"title": "",
			},
		},
	)
	if err != nil {
		t.Fatalf("CallTool() returned protocol error: %v", err)
	}

	if !result.IsError {
		t.Fatal("CallTool() IsError = false; want true")
	}
}

func connectTestClient(
	t *testing.T,
	service NoteService,
) *mcp.ClientSession {
	t.Helper()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	server := New(service)
	ctx := context.Background()

	serverSession, err := server.mcpServer.Connect(
		ctx,
		serverTransport,
		nil,
	)
	if err != nil {
		t.Fatalf("connect test MCP server: %v", err)
	}

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "go-notes-unit-test",
			Version: "v1.0.0",
		},
		nil,
	)

	clientSession, err := client.Connect(
		ctx,
		clientTransport,
		nil,
	)
	if err != nil {
		_ = serverSession.Close()
		t.Fatalf("connect test MCP client: %v", err)
	}

	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Close()
	})

	return clientSession
}

func callTool[Output any](
	t *testing.T,
	ctx context.Context,
	session *mcp.ClientSession,
	name string,
	arguments map[string]any,
) Output {
	t.Helper()

	var output Output

	result, err := session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      name,
			Arguments: arguments,
		},
	)
	if err != nil {
		t.Fatalf("call tool %q: %v", name, err)
	}

	if result.IsError {
		t.Fatalf("tool %q returned error: %v", name, result.Content)
	}

	structuredJSON, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal tool %q output: %v", name, err)
	}

	if err := json.Unmarshal(structuredJSON, &output); err != nil {
		t.Fatalf("decode tool %q output: %v", name, err)
	}

	return output
}
