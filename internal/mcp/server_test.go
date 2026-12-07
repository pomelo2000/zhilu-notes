package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"

	"notes/internal/services"
)

func newTestServer(t *testing.T) (*Server, *services.Container) {
	t.Helper()

	container, err := services.NewTestContainer()
	if err != nil {
		t.Fatalf("NewTestContainer() error = %v", err)
	}
	return NewServer(container), container
}

func TestServerListsSafeToolsOnly(t *testing.T) {
	server, _ := newTestServer(t)

	tools := server.ListTools()
	names := map[string]bool{}
	for _, tool := range tools {
		names[tool.Name] = true
	}

	required := []string{
		"notes.status",
		"notes.search_notes",
		"notes.get_note",
		"notes.list_notebooks",
		"notes.list_tags",
		"notes.create_note",
		"notes.update_note",
		"notes.patch_note_content",
		"notes.assign_tag",
		"notes.archive_note",
	}
	for _, name := range required {
		if !names[name] {
			t.Fatalf("expected tool %q in list: %#v", name, tools)
		}
	}
	for _, tool := range tools {
		if strings.Contains(tool.Description, "local notes") || strings.Contains(tool.Description, "write access") {
			t.Fatalf("tool %q description should be localized, got %q", tool.Name, tool.Description)
		}
	}

	forbidden := []string{"notes.delete_note", "notes.empty_trash", "notes.bulk_rewrite"}
	for _, name := range forbidden {
		if names[name] {
			t.Fatalf("forbidden tool %q should not be listed", name)
		}
	}
}

func TestServerEnforcesAccessModes(t *testing.T) {
	server, container := newTestServer(t)
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "MCP", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(services.CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "Local MCP",
		Content:    "AI client access",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	if _, err := container.MCP.UpdateAccessMode(services.UpdateMCPAccessModeRequest{AccessMode: "disabled"}); err != nil {
		t.Fatalf("UpdateAccessMode(disabled) error = %v", err)
	}
	_, err = server.CallTool(context.Background(), "notes.get_note", map[string]any{"id": float64(note.ID)})
	assertToolError(t, err, "access_denied")

	if _, err := container.MCP.UpdateAccessMode(services.UpdateMCPAccessModeRequest{AccessMode: "read_only"}); err != nil {
		t.Fatalf("UpdateAccessMode(read_only) error = %v", err)
	}
	result, err := server.CallTool(context.Background(), "notes.get_note", map[string]any{"id": float64(note.ID)})
	if err != nil {
		t.Fatalf("get_note in read_only mode error = %v", err)
	}
	if result.IsError {
		t.Fatalf("get_note returned MCP error result: %#v", result)
	}

	_, err = server.CallTool(context.Background(), "notes.create_note", map[string]any{
		"title":      "Blocked write",
		"content":    "should not save",
		"notebookId": float64(notebook.ID),
	})
	assertToolError(t, err, "access_denied")

	events, err := container.MCP.RecentAuditEvents(10)
	if err != nil {
		t.Fatalf("RecentAuditEvents() error = %v", err)
	}
	if len(events) != 1 || events[0].ToolName != "notes.create_note" || events[0].ResultStatus != "rejected" {
		t.Fatalf("expected rejected write audit event, got %#v", events)
	}
	if events[0].Summary != "已拒绝 MCP 写入请求" || events[0].RejectionReason != "未启用 MCP 写入权限" {
		t.Fatalf("rejected write audit event should be localized, got %#v", events[0])
	}
}

func TestServerReadToolsAndResources(t *testing.T) {
	server, container := newTestServer(t)
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "Projects", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(services.CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "Alpha launch plan",
		Content:    "Alpha release checklist and local MCP notes.",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}
	tag, err := container.Tags.Create(services.CreateTagRequest{Name: "launch", Color: "#e76f51"})
	if err != nil {
		t.Fatalf("Tags.Create() error = %v", err)
	}
	if err := container.Tags.Assign(note.ID, tag.ID); err != nil {
		t.Fatalf("Tags.Assign() error = %v", err)
	}

	searchResult, err := server.CallTool(context.Background(), "notes.search_notes", map[string]any{"text": "Alpha"})
	if err != nil {
		t.Fatalf("search_notes error = %v", err)
	}
	searchPayload, ok := searchResult.StructuredContent.([]SearchNote)
	if !ok {
		t.Fatalf("search StructuredContent = %#v", searchResult.StructuredContent)
	}
	if len(searchPayload) != 1 || searchPayload[0].ID != note.ID || searchPayload[0].Content != "" {
		t.Fatalf("unexpected search payload: %#v", searchPayload)
	}

	getResult, err := server.CallTool(context.Background(), "notes.get_note", map[string]any{"id": float64(note.ID)})
	if err != nil {
		t.Fatalf("get_note error = %v", err)
	}
	notePayload, ok := getResult.StructuredContent.(NotePayload)
	if !ok {
		t.Fatalf("get_note StructuredContent = %#v", getResult.StructuredContent)
	}
	if notePayload.Content == "" || notePayload.Title != "Alpha launch plan" || len(notePayload.Tags) != 1 {
		t.Fatalf("unexpected note payload: %#v", notePayload)
	}

	notebooksResource, err := server.ReadResource(context.Background(), "notes://notebooks")
	if err != nil {
		t.Fatalf("ReadResource(notebooks) error = %v", err)
	}
	if !strings.Contains(notebooksResource.Text, "Projects") {
		t.Fatalf("notebooks resource text = %q", notebooksResource.Text)
	}

	noteResource, err := server.ReadResource(context.Background(), "notes://notes/"+uintString(note.ID))
	if err != nil {
		t.Fatalf("ReadResource(note) error = %v", err)
	}
	if !strings.Contains(noteResource.Text, "Alpha release checklist") {
		t.Fatalf("note resource text = %q", noteResource.Text)
	}
}

func assertToolError(t *testing.T, err error, code string) {
	t.Helper()
	var toolErr *ToolError
	if !errors.As(err, &toolErr) {
		t.Fatalf("error = %v, want ToolError", err)
	}
	if toolErr.Code != code {
		t.Fatalf("ToolError.Code = %q, want %q", toolErr.Code, code)
	}
}
