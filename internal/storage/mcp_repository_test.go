package storage

import (
	"testing"
	"time"
)

func TestRepositoryInitializesAndUpdatesMCPSettings(t *testing.T) {
	repo := newTestRepository(t)

	settings, err := repo.MCPSettings()
	if err != nil {
		t.Fatalf("MCPSettings() error = %v", err)
	}
	if settings.AccessMode != MCPAccessModeReadOnly {
		t.Fatalf("AccessMode = %q, want %q", settings.AccessMode, MCPAccessModeReadOnly)
	}

	updated, err := repo.UpdateMCPAccessMode(MCPAccessModeReadWrite)
	if err != nil {
		t.Fatalf("UpdateMCPAccessMode() error = %v", err)
	}
	if updated.AccessMode != MCPAccessModeReadWrite {
		t.Fatalf("updated AccessMode = %q, want %q", updated.AccessMode, MCPAccessModeReadWrite)
	}

	persisted, err := repo.MCPSettings()
	if err != nil {
		t.Fatalf("MCPSettings() after update error = %v", err)
	}
	if persisted.AccessMode != MCPAccessModeReadWrite {
		t.Fatalf("persisted AccessMode = %q, want %q", persisted.AccessMode, MCPAccessModeReadWrite)
	}

	if _, err := repo.UpdateMCPAccessMode("unsafe"); err == nil {
		t.Fatalf("UpdateMCPAccessMode() should reject invalid mode")
	}
}

func TestRepositoryRecordsRecentMCPAuditEvents(t *testing.T) {
	repo := newTestRepository(t)

	noteID := uint(42)
	event, err := repo.CreateMCPAuditEvent(CreateMCPAuditEventInput{
		ClientLabel:     "codex",
		ToolName:        "notes.update_note",
		TargetNoteID:    &noteID,
		Summary:         "updated note title",
		ResultStatus:    MCPAuditStatusRejected,
		RejectionReason: "stale update marker",
	})
	if err != nil {
		t.Fatalf("CreateMCPAuditEvent() error = %v", err)
	}
	if event.ID == 0 || event.CreatedAt.IsZero() {
		t.Fatalf("expected persisted event with timestamp, got %#v", event)
	}
	if event.TargetNoteID == nil || *event.TargetNoteID != noteID {
		t.Fatalf("TargetNoteID = %#v, want %d", event.TargetNoteID, noteID)
	}

	time.Sleep(time.Millisecond)

	if _, err := repo.CreateMCPAuditEvent(CreateMCPAuditEventInput{
		ToolName:     "notes.create_note",
		Summary:      "created note",
		ResultStatus: MCPAuditStatusSuccess,
	}); err != nil {
		t.Fatalf("CreateMCPAuditEvent(second) error = %v", err)
	}

	events, err := repo.ListMCPAuditEvents(1)
	if err != nil {
		t.Fatalf("ListMCPAuditEvents() error = %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("len(events) = %d, want 1", len(events))
	}
	if events[0].ToolName != "notes.create_note" {
		t.Fatalf("latest ToolName = %q, want notes.create_note", events[0].ToolName)
	}
}
