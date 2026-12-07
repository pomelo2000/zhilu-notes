package mcp

type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type ToolResult struct {
	Content           []Content `json:"content"`
	StructuredContent any       `json:"structuredContent,omitempty"`
	IsError           bool      `json:"isError,omitempty"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Resource struct {
	URI      string `json:"uri"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
}

type ResourceContent struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType"`
	Text     string `json:"text"`
}

type ToolError struct {
	Code    string
	Message string
	Data    any
}

func (e *ToolError) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

type StatusPayload struct {
	DatabaseReady bool   `json:"databaseReady"`
	DatabasePath  string `json:"databasePath"`
	AccessMode    string `json:"accessMode"`
}

type TagSummary struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type NotebookSummary struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
	NoteCount int64  `json:"noteCount,omitempty"`
}

type SearchNote struct {
	ID         uint         `json:"id"`
	NotebookID uint         `json:"notebookId"`
	Title      string       `json:"title"`
	Content    string       `json:"content,omitempty"`
	Excerpt    string       `json:"excerpt"`
	Tags       []TagSummary `json:"tags"`
	UpdatedAt  string       `json:"updatedAt"`
	Score      int          `json:"score"`
}

type NotePayload struct {
	ID         uint         `json:"id"`
	Title      string       `json:"title"`
	Content    string       `json:"content"`
	Summary    string       `json:"summary"`
	NotebookID uint         `json:"notebookId"`
	Tags       []TagSummary `json:"tags"`
	IsStarred  bool         `json:"isStarred"`
	IsArchived bool         `json:"isArchived"`
	Status     string       `json:"status"`
	SortOrder  int          `json:"sortOrder"`
	WordCount  int          `json:"wordCount"`
	DeletedAt  string       `json:"deletedAt,omitempty"`
	CreatedAt  string       `json:"createdAt"`
	UpdatedAt  string       `json:"updatedAt"`
}
