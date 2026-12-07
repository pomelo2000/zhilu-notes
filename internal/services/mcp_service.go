package services

import (
	"os"
	"strings"

	"notes/internal/domain"
	"notes/internal/storage"
)

type MCPSettingsDTO struct {
	AccessMode string `json:"accessMode"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type UpdateMCPAccessModeRequest struct {
	AccessMode string `json:"accessMode"`
}

type RecordMCPAuditEventRequest struct {
	ClientLabel     string `json:"clientLabel"`
	ToolName        string `json:"toolName"`
	TargetNoteID    *uint  `json:"targetNoteId,omitempty"`
	Summary         string `json:"summary"`
	ResultStatus    string `json:"resultStatus"`
	RejectionReason string `json:"rejectionReason"`
}

type MCPAuditEventDTO struct {
	ID              uint   `json:"id"`
	ClientLabel     string `json:"clientLabel"`
	ToolName        string `json:"toolName"`
	TargetNoteID    uint   `json:"targetNoteId,omitempty"`
	Summary         string `json:"summary"`
	ResultStatus    string `json:"resultStatus"`
	RejectionReason string `json:"rejectionReason"`
	CreatedAt       string `json:"createdAt"`
}

type MCPSetupInstructionsDTO struct {
	ServerName    string   `json:"serverName"`
	ServerCommand string   `json:"serverCommand"`
	ServerArgs    []string `json:"serverArgs"`
	CodexCommand  string   `json:"codexCommand"`
	ConfigSnippet string   `json:"configSnippet"`
}

type MCPService struct {
	repo *storage.Repository
}

func NewMCPService(repo *storage.Repository) *MCPService {
	return &MCPService{repo: repo}
}

func (s *MCPService) Settings() (MCPSettingsDTO, error) {
	settings, err := s.repo.MCPSettings()
	if err != nil {
		return MCPSettingsDTO{}, err
	}
	return toMCPSettingsDTO(settings), nil
}

func (s *MCPService) UpdateAccessMode(request UpdateMCPAccessModeRequest) (MCPSettingsDTO, error) {
	settings, err := s.repo.UpdateMCPAccessMode(request.AccessMode)
	if err != nil {
		return MCPSettingsDTO{}, err
	}
	return toMCPSettingsDTO(settings), nil
}

func (s *MCPService) RecordAuditEvent(request RecordMCPAuditEventRequest) (MCPAuditEventDTO, error) {
	event, err := s.repo.CreateMCPAuditEvent(storage.CreateMCPAuditEventInput{
		ClientLabel:     request.ClientLabel,
		ToolName:        request.ToolName,
		TargetNoteID:    request.TargetNoteID,
		Summary:         request.Summary,
		ResultStatus:    request.ResultStatus,
		RejectionReason: request.RejectionReason,
	})
	if err != nil {
		return MCPAuditEventDTO{}, err
	}
	return toMCPAuditEventDTO(event), nil
}

func (s *MCPService) RecentAuditEvents(limit int) ([]MCPAuditEventDTO, error) {
	events, err := s.repo.ListMCPAuditEvents(limit)
	if err != nil {
		return nil, err
	}
	return toMCPAuditEventDTOs(events), nil
}

func (s *MCPService) SetupInstructions() MCPSetupInstructionsDTO {
	command := currentExecutable()
	args := []string{"--mcp"}
	return MCPSetupInstructionsDTO{
		ServerName:    "zhilu-notes",
		ServerCommand: command,
		ServerArgs:    args,
		CodexCommand:  `codex mcp add zhilu-notes -- "` + command + `" --mcp`,
		ConfigSnippet: `[mcp_servers.zhilu-notes]` + "\n" +
			`command = "` + escapeTOMLString(command) + `"` + "\n" +
			`args = ["--mcp"]`,
	}
}

func currentExecutable() string {
	executable, err := os.Executable()
	if err != nil || strings.TrimSpace(executable) == "" {
		return "notes.exe"
	}
	return executable
}

func escapeTOMLString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

func toMCPSettingsDTO(settings domain.MCPSettings) MCPSettingsDTO {
	return MCPSettingsDTO{
		AccessMode: settings.AccessMode,
		CreatedAt:  formatTime(settings.CreatedAt),
		UpdatedAt:  formatTime(settings.UpdatedAt),
	}
}

func toMCPAuditEventDTO(event domain.MCPAuditEvent) MCPAuditEventDTO {
	targetNoteID := uint(0)
	if event.TargetNoteID != nil {
		targetNoteID = *event.TargetNoteID
	}
	return MCPAuditEventDTO{
		ID:              event.ID,
		ClientLabel:     event.ClientLabel,
		ToolName:        event.ToolName,
		TargetNoteID:    targetNoteID,
		Summary:         event.Summary,
		ResultStatus:    event.ResultStatus,
		RejectionReason: event.RejectionReason,
		CreatedAt:       formatTime(event.CreatedAt),
	}
}

func toMCPAuditEventDTOs(events []domain.MCPAuditEvent) []MCPAuditEventDTO {
	items := make([]MCPAuditEventDTO, 0, len(events))
	for _, event := range events {
		items = append(items, toMCPAuditEventDTO(event))
	}
	return items
}
