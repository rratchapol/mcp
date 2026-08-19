package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"go-mcp/internal/mcpserver"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)
	defer cancel()

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "go-notes-test-client",
			Version: "v0.2.0",
		},
		nil,
	)

	command := exec.CommandContext(
		ctx,
		"go",
		"run",
		"./cmd/mcp",
	)
	command.Stderr = os.Stderr

	transport := &mcp.CommandTransport{
		Command: command,
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("connect to MCP server: %v", err)
	}
	defer func() {
		closeErr := session.Close()
		if closeErr != nil {
			log.Printf("close MCP session: %v", closeErr)
		}
	}()

	printTools(ctx, session)

	createdNote, err := callTool[mcpserver.NoteOutput](
		ctx,
		session,
		"create_note",
		map[string]any{
			"title":   "Created through MCP",
			"content": "This note came from create_note",
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	printJSON("create_note result", createdNote)

	newTitle := "Updated through MCP"

	updatedNote, err := callTool[mcpserver.NoteOutput](
		ctx,
		session,
		"update_note",
		map[string]any{
			"id":    createdNote.ID,
			"title": newTitle,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	printJSON("update_note result", updatedNote)

	notesBeforeDelete, err :=
		callTool[mcpserver.ListNotesOutput](
			ctx,
			session,
			"list_notes",
			map[string]any{},
		)
	if err != nil {
		log.Fatal(err)
	}

	printJSON(
		"list_notes before delete",
		notesBeforeDelete,
	)

	deleteResult, err :=
		callTool[mcpserver.DeleteNoteOutput](
			ctx,
			session,
			"delete_note",
			map[string]any{
				"id": createdNote.ID,
			},
		)
	if err != nil {
		log.Fatal(err)
	}

	printJSON("delete_note result", deleteResult)

	notesAfterDelete, err :=
		callTool[mcpserver.ListNotesOutput](
			ctx,
			session,
			"list_notes",
			map[string]any{},
		)
	if err != nil {
		log.Fatal(err)
	}

	printJSON(
		"list_notes after delete",
		notesAfterDelete,
	)
}

func printTools(
	ctx context.Context,
	session *mcp.ClientSession,
) {
	toolsResult, err := session.ListTools(
		ctx,
		&mcp.ListToolsParams{},
	)
	if err != nil {
		log.Fatalf("list MCP tools: %v", err)
	}

	fmt.Println("Available tools:")

	for _, tool := range toolsResult.Tools {
		fmt.Printf(
			"- %s: %s\n",
			tool.Name,
			tool.Description,
		)
	}
}

func callTool[Output any](
	ctx context.Context,
	session *mcp.ClientSession,
	name string,
	arguments map[string]any,
) (Output, error) {
	var output Output

	result, err := session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      name,
			Arguments: arguments,
		},
	)
	if err != nil {
		return output, fmt.Errorf(
			"call %s: %w",
			name,
			err,
		)
	}

	if result.IsError {
		return output, fmt.Errorf(
			"%s returned a tool error: %v",
			name,
			result.Content,
		)
	}

	structuredJSON, err := json.Marshal(
		result.StructuredContent,
	)
	if err != nil {
		return output, fmt.Errorf(
			"marshal %s output: %w",
			name,
			err,
		)
	}

	err = json.Unmarshal(structuredJSON, &output)
	if err != nil {
		return output, fmt.Errorf(
			"decode %s output: %w",
			name,
			err,
		)
	}

	return output, nil
}

func printJSON(label string, value any) {
	prettyJSON, err := json.MarshalIndent(
		value,
		"",
		"  ",
	)
	if err != nil {
		log.Fatalf("format %s: %v", label, err)
	}

	fmt.Printf("\n%s:\n%s\n", label, prettyJSON)
}
