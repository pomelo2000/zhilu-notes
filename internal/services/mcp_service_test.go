package services

import "testing"

func TestMCPServiceExposesSettingsAuditAndSetupInstructions(t *testing.T) {
	container := newTestServices(t)

	settings, err := container.MCP.Settings()
	if err != nil {
		t.Fatalf("MCP.Settings() error = %v", err)
	}
	if settings.AccessMode != "read_only" {
		t.Fatalf("AccessMode = %q, want read_only", settings.AccessMode)
	}
	if settings.UpdatedAt == "" {
		t.Fatalf("expected UpdatedAt to be formatted")
	}

	updated, err := container.MCP.UpdateAccessMode(UpdateMCPAccessModeRequest{AccessMode: "read_write"})
	if err != nil {
		t.Fatalf("MCP.UpdateAccessMode() error = %v", err)
	}
	if updated.AccessMode != "read_write" {
		t.Fatalf("updated AccessMode = %q, want read_write", updated.AccessMode)
	}

	noteID := uint(7)
	if _, err := container.MCP.RecordAuditEvent(RecordMCPAuditEventRequest{
		ClientLabel:     "codex",
		ToolName:        "notes.update_note",
		TargetNoteID:    &noteID,
		Summary:         "updated note",
		ResultStatus:    "success",
		RejectionReason: "",
	}); err != nil {
		t.Fatalf("MCP.RecordAuditEvent() error = %v", err)
	}

	events, err := container.MCP.RecentAuditEvents(10)
	if err != nil {
		t.Fatalf("MCP.RecentAuditEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1", len(events))
	}
	if events[0].ClientLabel != "codex" || events[0].ToolName != "notes.update_note" || events[0].TargetNoteID != noteID {
		t.Fatalf("unexpected audit event: %#v", events[0])
	}
	if events[0].CreatedAt == "" {
		t.Fatalf("expected audit CreatedAt to be formatted")
	}

	setup := container.MCP.SetupInstructions()
	if setup.CodexCommand == "" || setup.ConfigSnippet == "" {
		t.Fatalf("expected Codex setup instructions: %#v", setup)
	}
	if setup.ServerName != "zhilu-notes" {
		t.Fatalf("ServerName = %q, want zhilu-notes", setup.ServerName)
	}
}
