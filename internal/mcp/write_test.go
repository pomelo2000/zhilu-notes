package mcp

import (
	"context"
	"testing"

	"notes/internal/services"
)

func TestServerWriteToolsSucceedAndAudit(t *testing.T) {
	server, container := newTestServer(t)
	if _, err := container.MCP.UpdateAccessMode(services.UpdateMCPAccessModeRequest{AccessMode: "read_write"}); err != nil {
		t.Fatalf("UpdateAccessMode(read_write) error = %v", err)
	}
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "Writes", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}

	createResult, err := server.CallTool(context.Background(), "notes.create_note", map[string]any{
		"title":       "MCP draft",
		"content":     "Initial content",
		"notebookId":  float64(notebook.ID),
		"clientLabel": "codex",
	})
	if err != nil {
		t.Fatalf("create_note error = %v", err)
	}
	created := createResult.StructuredContent.(NotePayload)
	if created.ID == 0 || created.Title != "MCP draft" || created.Content != "Initial content" {
		t.Fatalf("unexpected created note: %#v", created)
	}

	updateResult, err := server.CallTool(context.Background(), "notes.update_note", map[string]any{
		"id":                float64(created.ID),
		"title":             "MCP final",
		"content":           "Final content",
		"expectedUpdatedAt": created.UpdatedAt,
		"clientLabel":       "codex",
	})
	if err != nil {
		t.Fatalf("update_note error = %v", err)
	}
	updated := updateResult.StructuredContent.(NotePayload)
	if updated.Title != "MCP final" || updated.Content != "Final content" {
		t.Fatalf("unexpected updated note: %#v", updated)
	}

	tag, err := container.Tags.Create(services.CreateTagRequest{Name: "mcp", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("Tags.Create() error = %v", err)
	}
	if _, err := server.CallTool(context.Background(), "notes.assign_tag", map[string]any{
		"noteId":      float64(created.ID),
		"tagId":       float64(tag.ID),
		"clientLabel": "codex",
	}); err != nil {
		t.Fatalf("assign_tag error = %v", err)
	}

	taggedResult, err := server.CallTool(context.Background(), "notes.get_note", map[string]any{"id": float64(created.ID)})
	if err != nil {
		t.Fatalf("get_note after assign_tag error = %v", err)
	}
	tagged := taggedResult.StructuredContent.(NotePayload)
	if len(tagged.Tags) != 1 || tagged.Tags[0].Name != "mcp" {
		t.Fatalf("unexpected tags after assign: %#v", tagged.Tags)
	}

	if _, err := server.CallTool(context.Background(), "notes.archive_note", map[string]any{
		"id":          float64(created.ID),
		"clientLabel": "codex",
	}); err != nil {
		t.Fatalf("archive_note error = %v", err)
	}
	archived, err := container.Notes.Get(created.ID)
	if err != nil {
		t.Fatalf("Notes.Get() after archive error = %v", err)
	}
	if !archived.IsArchived || archived.Status != "archived" {
		t.Fatalf("unexpected archived note: %#v", archived)
	}

	events, err := container.MCP.RecentAuditEvents(10)
	if err != nil {
		t.Fatalf("RecentAuditEvents() error = %v", err)
	}
	if len(events) < 4 {
		t.Fatalf("expected at least 4 audit events, got %#v", events)
	}
	if events[0].ToolName != "notes.archive_note" || events[0].ResultStatus != "success" || events[0].Summary != "已归档笔记" {
		t.Fatalf("latest event = %#v, want successful archive audit", events[0])
	}
}

func TestServerUpdateRequiresFreshMarker(t *testing.T) {
	server, container := newTestServer(t)
	if _, err := container.MCP.UpdateAccessMode(services.UpdateMCPAccessModeRequest{AccessMode: "read_write"}); err != nil {
		t.Fatalf("UpdateAccessMode(read_write) error = %v", err)
	}
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "Conflicts", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(services.CreateNoteRequest{NotebookID: notebook.ID, Title: "Conflict", Content: "Original"})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	_, err = server.CallTool(context.Background(), "notes.update_note", map[string]any{
		"id":      float64(note.ID),
		"title":   "Missing marker",
		"content": "No marker",
	})
	assertToolError(t, err, "invalid_arguments")

	_, err = server.CallTool(context.Background(), "notes.update_note", map[string]any{
		"id":                float64(note.ID),
		"title":             "Stale marker",
		"content":           "Stale content",
		"expectedUpdatedAt": "2000-01-01T00:00:00Z",
	})
	assertToolError(t, err, "conflict")

	current, err := container.Notes.Get(note.ID)
	if err != nil {
		t.Fatalf("Notes.Get() error = %v", err)
	}
	if current.Title != "Conflict" || current.Content != "Original" {
		t.Fatalf("note should be unchanged after rejected updates: %#v", current)
	}
}

func TestServerPatchNoteContentRequiresExactSingleMatch(t *testing.T) {
	server, container := newTestServer(t)
	if _, err := container.MCP.UpdateAccessMode(services.UpdateMCPAccessModeRequest{AccessMode: "read_write"}); err != nil {
		t.Fatalf("UpdateAccessMode(read_write) error = %v", err)
	}
	notebook, err := container.Notebooks.Create(services.CreateNotebookRequest{Name: "Patches", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(services.CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "Patchable",
		Content:    "Alpha\nBeta\nGamma",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	patchedResult, err := server.CallTool(context.Background(), "notes.patch_note_content", map[string]any{
		"id":                float64(note.ID),
		"oldText":           "Beta",
		"newText":           "Beta updated",
		"expectedUpdatedAt": note.UpdatedAt,
	})
	if err != nil {
		t.Fatalf("patch_note_content unique error = %v", err)
	}
	patched := patchedResult.StructuredContent.(NotePayload)
	if patched.Content != "Alpha\nBeta updated\nGamma" {
		t.Fatalf("patched content = %q", patched.Content)
	}

	_, err = server.CallTool(context.Background(), "notes.patch_note_content", map[string]any{
		"id":                float64(note.ID),
		"oldText":           "Missing",
		"newText":           "Noop",
		"expectedUpdatedAt": patched.UpdatedAt,
	})
	assertToolError(t, err, "invalid_arguments")

	current, err := container.Notes.Update(services.UpdateNoteRequest{
		ID:      note.ID,
		Title:   "Patchable",
		Content: "Repeat\nRepeat",
	})
	if err != nil {
		t.Fatalf("Notes.Update() error = %v", err)
	}
	_, err = server.CallTool(context.Background(), "notes.patch_note_content", map[string]any{
		"id":                float64(note.ID),
		"oldText":           "Repeat",
		"newText":           "Once",
		"expectedUpdatedAt": current.UpdatedAt,
	})
	assertToolError(t, err, "invalid_arguments")
}
