package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"notes/internal/services"
)

type Server struct {
	container *services.Container
}

func NewServer(container *services.Container) *Server {
	return &Server{container: container}
}

func (s *Server) ListTools() []Tool {
	return []Tool{
		{Name: "notes.status", Description: "返回本地笔记 MCP 状态。", InputSchema: objectSchema(nil)},
		{Name: "notes.search_notes", Description: "搜索本地笔记，并返回精简的笔记上下文。", InputSchema: objectSchema(map[string]any{
			"text":            stringSchema("搜索文本。"),
			"notebookId":      numberSchema("可选的笔记本 ID。"),
			"tagId":           numberSchema("可选的标签 ID。"),
			"includeArchived": boolSchema("包含已归档笔记。"),
			"status":          stringSchema("可选的笔记状态。"),
		})},
		{Name: "notes.get_note", Description: "按 ID 读取单篇本地笔记。", InputSchema: objectSchema(map[string]any{
			"id": numberSchema("笔记 ID。"),
		})},
		{Name: "notes.list_notebooks", Description: "列出本地笔记本。", InputSchema: objectSchema(nil)},
		{Name: "notes.list_tags", Description: "列出本地标签。", InputSchema: objectSchema(nil)},
		{Name: "notes.create_note", Description: "在启用 MCP 写入权限时创建本地笔记。", InputSchema: objectSchema(map[string]any{
			"title":      stringSchema("笔记标题。"),
			"content":    stringSchema("笔记内容。"),
			"notebookId": numberSchema("可选的笔记本 ID。"),
		})},
		{Name: "notes.update_note", Description: "在启用 MCP 写入权限时更新本地笔记。", InputSchema: objectSchema(map[string]any{
			"id":                numberSchema("笔记 ID。"),
			"title":             stringSchema("笔记标题。"),
			"content":           stringSchema("笔记内容。"),
			"notebookId":        numberSchema("可选的笔记本 ID。"),
			"status":            stringSchema("可选的笔记状态。"),
			"expectedUpdatedAt": stringSchema("预期的笔记更新时间。"),
		})},
		{Name: "notes.patch_note_content", Description: "在启用 MCP 写入权限时按精确文本替换笔记内容。", InputSchema: objectSchema(map[string]any{
			"id":                numberSchema("笔记 ID。"),
			"oldText":           stringSchema("需要替换的原文，必须精确匹配。"),
			"newText":           stringSchema("替换后的新文本。"),
			"expectedUpdatedAt": stringSchema("预期的笔记更新时间。"),
		})},
		{Name: "notes.assign_tag", Description: "在启用 MCP 写入权限时给笔记分配标签。", InputSchema: objectSchema(map[string]any{
			"noteId": numberSchema("笔记 ID。"),
			"tagId":  numberSchema("标签 ID。"),
		})},
		{Name: "notes.archive_note", Description: "在启用 MCP 写入权限时归档笔记。", InputSchema: objectSchema(map[string]any{
			"id": numberSchema("笔记 ID。"),
		})},
	}
}

func (s *Server) ListResources() []Resource {
	return []Resource{
		{URI: "notes://notebooks", Name: "笔记本", MimeType: "application/json"},
		{URI: "notes://search", Name: "搜索笔记", MimeType: "application/json"},
	}
}

func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (ToolResult, error) {
	_ = ctx
	switch name {
	case "notes.status":
		return s.statusResult()
	case "notes.search_notes":
		if err := s.requireReadAccess(); err != nil {
			return ToolResult{}, err
		}
		return s.searchNotes(args)
	case "notes.get_note":
		if err := s.requireReadAccess(); err != nil {
			return ToolResult{}, err
		}
		return s.getNote(args)
	case "notes.list_notebooks":
		if err := s.requireReadAccess(); err != nil {
			return ToolResult{}, err
		}
		return s.listNotebooks()
	case "notes.list_tags":
		if err := s.requireReadAccess(); err != nil {
			return ToolResult{}, err
		}
		return s.listTags()
	case "notes.create_note", "notes.update_note", "notes.patch_note_content", "notes.assign_tag", "notes.archive_note":
		if err := s.requireWriteAccess(name, args); err != nil {
			return ToolResult{}, err
		}
		switch name {
		case "notes.create_note":
			return s.createNote(args)
		case "notes.update_note":
			return s.updateNote(args)
		case "notes.patch_note_content":
			return s.patchNoteContent(args)
		case "notes.assign_tag":
			return s.assignTag(args)
		case "notes.archive_note":
			return s.archiveNote(args)
		}
	default:
		return ToolResult{}, &ToolError{Code: "unknown_tool", Message: name}
	}
	return ToolResult{}, &ToolError{Code: "unknown_tool", Message: name}
}

func (s *Server) ReadResource(ctx context.Context, uri string) (ResourceContent, error) {
	_ = ctx
	if err := s.requireReadAccess(); err != nil {
		return ResourceContent{}, err
	}

	switch {
	case uri == "notes://notebooks":
		result, err := s.listNotebooks()
		if err != nil {
			return ResourceContent{}, err
		}
		return resourceJSON(uri, result.StructuredContent)
	case strings.HasPrefix(uri, "notes://notes/"):
		idText := strings.TrimPrefix(uri, "notes://notes/")
		id, err := strconv.ParseUint(idText, 10, 64)
		if err != nil || id == 0 {
			return ResourceContent{}, &ToolError{Code: "invalid_arguments", Message: "无效的笔记资源 ID"}
		}
		result, err := s.getNote(map[string]any{"id": float64(id)})
		if err != nil {
			return ResourceContent{}, err
		}
		return resourceJSON(uri, result.StructuredContent)
	case strings.HasPrefix(uri, "notes://search"):
		parsed, err := url.Parse(uri)
		if err != nil {
			return ResourceContent{}, &ToolError{Code: "invalid_arguments", Message: "无效的搜索资源 URI"}
		}
		query := parsed.Query()
		args := map[string]any{"text": query.Get("q")}
		result, err := s.searchNotes(args)
		if err != nil {
			return ResourceContent{}, err
		}
		return resourceJSON(uri, result.StructuredContent)
	default:
		return ResourceContent{}, &ToolError{Code: "unknown_resource", Message: uri}
	}
}

func (s *Server) statusResult() (ToolResult, error) {
	appStatus := s.container.App.Status()
	settings, err := s.container.MCP.Settings()
	if err != nil {
		return ToolResult{}, err
	}
	return resultJSON(StatusPayload{
		DatabaseReady: appStatus.DatabaseReady,
		DatabasePath:  appStatus.DatabasePath,
		AccessMode:    settings.AccessMode,
	})
}

func (s *Server) searchNotes(args map[string]any) (ToolResult, error) {
	results, err := s.container.Search.Query(services.SearchRequest{
		Text:            stringArg(args, "text"),
		NotebookID:      uintArg(args, "notebookId"),
		IncludeArchived: boolArg(args, "includeArchived"),
		TagID:           uintArg(args, "tagId"),
		Status:          stringArg(args, "status"),
	})
	if err != nil {
		return ToolResult{}, err
	}

	payload := make([]SearchNote, 0, len(results))
	for _, result := range results {
		payload = append(payload, SearchNote{
			ID:         result.ID,
			NotebookID: result.NotebookID,
			Title:      result.Title,
			Excerpt:    result.Excerpt,
			Tags:       tagSummaries(result.Tags),
			UpdatedAt:  result.UpdatedAt,
			Score:      result.Score,
		})
	}
	return resultJSON(payload)
}

func (s *Server) getNote(args map[string]any) (ToolResult, error) {
	id := uintArg(args, "id")
	if id == 0 {
		return ToolResult{}, &ToolError{Code: "invalid_arguments", Message: "缺少 id"}
	}
	note, err := s.container.Notes.Get(id)
	if err != nil {
		return ToolResult{}, err
	}
	return resultJSON(notePayload(note))
}

func (s *Server) listNotebooks() (ToolResult, error) {
	notebooks, err := s.container.Notebooks.List()
	if err != nil {
		return ToolResult{}, err
	}
	payload := make([]NotebookSummary, 0, len(notebooks))
	for _, notebook := range notebooks {
		payload = append(payload, NotebookSummary{
			ID:        notebook.ID,
			Name:      notebook.Name,
			Color:     notebook.Color,
			SortOrder: notebook.SortOrder,
		})
	}
	return resultJSON(payload)
}

func (s *Server) listTags() (ToolResult, error) {
	tags, err := s.container.Tags.List()
	if err != nil {
		return ToolResult{}, err
	}
	return resultJSON(tagSummaries(tags))
}

func (s *Server) createNote(args map[string]any) (ToolResult, error) {
	note, err := s.container.Notes.Create(services.CreateNoteRequest{
		NotebookID: uintArg(args, "notebookId"),
		Title:      stringArg(args, "title"),
		Content:    stringArg(args, "content"),
	})
	if err != nil {
		_ = s.recordRejectedWrite("notes.create_note", args, err.Error())
		return ToolResult{}, err
	}
	_ = s.recordSuccessfulWrite("notes.create_note", args, &note.ID, "已创建笔记")
	return resultJSON(notePayload(note))
}

func (s *Server) updateNote(args map[string]any) (ToolResult, error) {
	id := uintArg(args, "id")
	if id == 0 {
		return s.rejectWrite("notes.update_note", args, "缺少 id", "invalid_arguments", nil)
	}
	current, err := s.container.Notes.Get(id)
	if err != nil {
		_ = s.recordRejectedWrite("notes.update_note", args, err.Error())
		return ToolResult{}, err
	}
	if err := s.requireFreshMarker("notes.update_note", args, current); err != nil {
		return ToolResult{}, err
	}

	notebookID := current.NotebookID
	if value := uintArg(args, "notebookId"); value != 0 {
		notebookID = value
	}
	title := stringArg(args, "title")
	if title == "" {
		title = current.Title
	}
	content := current.Content
	if _, ok := args["content"]; ok {
		content = stringArg(args, "content")
	}
	status := stringArg(args, "status")
	if status == "" {
		status = current.Status
	}

	updated, err := s.container.Notes.Update(services.UpdateNoteRequest{
		ID:         id,
		NotebookID: &notebookID,
		Title:      title,
		Content:    content,
		Status:     status,
	})
	if err != nil {
		_ = s.recordRejectedWrite("notes.update_note", args, err.Error())
		return ToolResult{}, err
	}
	_ = s.recordSuccessfulWrite("notes.update_note", args, &updated.ID, "已更新笔记")
	return resultJSON(notePayload(updated))
}

func (s *Server) patchNoteContent(args map[string]any) (ToolResult, error) {
	id := uintArg(args, "id")
	if id == 0 {
		return s.rejectWrite("notes.patch_note_content", args, "缺少 id", "invalid_arguments", nil)
	}
	current, err := s.container.Notes.Get(id)
	if err != nil {
		_ = s.recordRejectedWrite("notes.patch_note_content", args, err.Error())
		return ToolResult{}, err
	}
	if err := s.requireFreshMarker("notes.patch_note_content", args, current); err != nil {
		return ToolResult{}, err
	}

	oldText := rawStringArg(args, "oldText")
	if oldText == "" {
		return s.rejectWrite("notes.patch_note_content", args, "缺少 oldText", "invalid_arguments", notePayload(current))
	}
	count := strings.Count(current.Content, oldText)
	if count == 0 {
		return s.rejectWrite("notes.patch_note_content", args, "未找到 oldText", "invalid_arguments", notePayload(current))
	}
	if count > 1 {
		return s.rejectWrite("notes.patch_note_content", args, "oldText 出现多次", "invalid_arguments", notePayload(current))
	}

	updatedContent := strings.Replace(current.Content, oldText, rawStringArg(args, "newText"), 1)
	updated, err := s.container.Notes.Update(services.UpdateNoteRequest{
		ID:      id,
		Title:   current.Title,
		Content: updatedContent,
		Status:  current.Status,
	})
	if err != nil {
		_ = s.recordRejectedWrite("notes.patch_note_content", args, err.Error())
		return ToolResult{}, err
	}
	_ = s.recordSuccessfulWrite("notes.patch_note_content", args, &updated.ID, "已修改笔记内容")
	return resultJSON(notePayload(updated))
}

func (s *Server) assignTag(args map[string]any) (ToolResult, error) {
	noteID := uintArg(args, "noteId")
	tagID := uintArg(args, "tagId")
	if noteID == 0 || tagID == 0 {
		return s.rejectWrite("notes.assign_tag", args, "缺少 noteId 或 tagId", "invalid_arguments", nil)
	}
	if err := s.container.Tags.Assign(noteID, tagID); err != nil {
		_ = s.recordRejectedWrite("notes.assign_tag", args, err.Error())
		return ToolResult{}, err
	}
	note, err := s.container.Notes.Get(noteID)
	if err != nil {
		return ToolResult{}, err
	}
	_ = s.recordSuccessfulWrite("notes.assign_tag", args, &noteID, "已分配标签")
	return resultJSON(notePayload(note))
}

func (s *Server) archiveNote(args map[string]any) (ToolResult, error) {
	id := uintArg(args, "id")
	if id == 0 {
		return s.rejectWrite("notes.archive_note", args, "缺少 id", "invalid_arguments", nil)
	}
	if err := s.container.Notes.Archive(id); err != nil {
		_ = s.recordRejectedWrite("notes.archive_note", args, err.Error())
		return ToolResult{}, err
	}
	note, err := s.container.Notes.Get(id)
	if err != nil {
		return ToolResult{}, err
	}
	_ = s.recordSuccessfulWrite("notes.archive_note", args, &id, "已归档笔记")
	return resultJSON(notePayload(note))
}

func (s *Server) requireFreshMarker(toolName string, args map[string]any, current services.NoteDTO) error {
	expectedUpdatedAt := stringArg(args, "expectedUpdatedAt")
	if expectedUpdatedAt == "" {
		_, err := s.rejectWrite(toolName, args, "缺少 expectedUpdatedAt", "invalid_arguments", notePayload(current))
		return err
	}
	if expectedUpdatedAt != current.UpdatedAt {
		_, err := s.rejectWrite(toolName, args, "笔记已在读取后发生变化", "conflict", notePayload(current))
		return err
	}
	return nil
}

func (s *Server) requireReadAccess() error {
	settings, err := s.container.MCP.Settings()
	if err != nil {
		return err
	}
	if settings.AccessMode == "disabled" {
		return &ToolError{Code: "access_denied", Message: "MCP 访问已关闭"}
	}
	return nil
}

func (s *Server) requireWriteAccess(toolName string, args map[string]any) error {
	settings, err := s.container.MCP.Settings()
	if err != nil {
		return err
	}
	if settings.AccessMode == "read_write" {
		return nil
	}

	reason := "未启用 MCP 写入权限"
	if settings.AccessMode == "disabled" {
		reason = "MCP 访问已关闭"
	}
	_ = s.recordRejectedWrite(toolName, args, reason)
	return &ToolError{Code: "access_denied", Message: reason}
}

func (s *Server) recordRejectedWrite(toolName string, args map[string]any, reason string) error {
	targetNoteID := targetNoteIDFromArgs(args)
	_, err := s.container.MCP.RecordAuditEvent(services.RecordMCPAuditEventRequest{
		ClientLabel:     stringArg(args, "clientLabel"),
		ToolName:        toolName,
		TargetNoteID:    targetNoteID,
		Summary:         "已拒绝 MCP 写入请求",
		ResultStatus:    "rejected",
		RejectionReason: reason,
	})
	return err
}

func (s *Server) rejectWrite(toolName string, args map[string]any, message string, code string, data any) (ToolResult, error) {
	_ = s.recordRejectedWrite(toolName, args, message)
	return ToolResult{}, &ToolError{Code: code, Message: message, Data: data}
}

func (s *Server) recordSuccessfulWrite(toolName string, args map[string]any, targetNoteID *uint, summary string) error {
	_, err := s.container.MCP.RecordAuditEvent(services.RecordMCPAuditEventRequest{
		ClientLabel:  stringArg(args, "clientLabel"),
		ToolName:     toolName,
		TargetNoteID: targetNoteID,
		Summary:      summary,
		ResultStatus: "success",
	})
	return err
}

func targetNoteIDFromArgs(args map[string]any) *uint {
	for _, key := range []string{"id", "noteId"} {
		if value := uintArg(args, key); value != 0 {
			return &value
		}
	}
	return nil
}

func resultJSON(payload any) (ToolResult, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return ToolResult{}, err
	}
	return ToolResult{
		Content:           []Content{{Type: "text", Text: string(data)}},
		StructuredContent: payload,
	}, nil
}

func resourceJSON(uri string, payload any) (ResourceContent, error) {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return ResourceContent{}, err
	}
	return ResourceContent{URI: uri, MimeType: "application/json", Text: string(data)}, nil
}

func notePayload(note services.NoteDTO) NotePayload {
	return NotePayload{
		ID:         note.ID,
		Title:      note.Title,
		Content:    note.Content,
		Summary:    note.Summary,
		NotebookID: note.NotebookID,
		Tags:       tagSummaries(note.Tags),
		IsStarred:  note.IsStarred,
		IsArchived: note.IsArchived,
		Status:     note.Status,
		SortOrder:  note.SortOrder,
		WordCount:  note.WordCount,
		DeletedAt:  note.DeletedAt,
		CreatedAt:  note.CreatedAt,
		UpdatedAt:  note.UpdatedAt,
	}
}

type tagLike interface {
	~struct {
		ID        uint
		Name      string
		Color     string
		CreatedAt string
		UpdatedAt string
	}
}

func tagSummaries(tags []services.TagDTO) []TagSummary {
	items := make([]TagSummary, 0, len(tags))
	for _, tag := range tags {
		items = append(items, TagSummary{ID: tag.ID, Name: tag.Name, Color: tag.Color})
	}
	return items
}

func objectSchema(properties map[string]any) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
}

func stringSchema(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func numberSchema(description string) map[string]any {
	return map[string]any{"type": "number", "description": description}
}

func boolSchema(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func uintArg(args map[string]any, key string) uint {
	if args == nil {
		return 0
	}
	value, ok := args[key]
	if !ok || value == nil {
		return 0
	}
	switch typed := value.(type) {
	case uint:
		return typed
	case int:
		if typed > 0 {
			return uint(typed)
		}
	case int64:
		if typed > 0 {
			return uint(typed)
		}
	case float64:
		if typed > 0 {
			return uint(typed)
		}
	case json.Number:
		number, err := typed.Int64()
		if err == nil && number > 0 {
			return uint(number)
		}
	case string:
		number, err := strconv.ParseUint(strings.TrimSpace(typed), 10, 64)
		if err == nil {
			return uint(number)
		}
	}
	return 0
}

func stringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	value, ok := args[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	default:
		return strings.TrimSpace(toString(typed))
	}
}

func rawStringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	value, ok := args[key]
	if !ok || value == nil {
		return ""
	}
	if typed, ok := value.(string); ok {
		return typed
	}
	return toString(value)
}

func boolArg(args map[string]any, key string) bool {
	if args == nil {
		return false
	}
	value, ok := args[key]
	if !ok || value == nil {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func toString(value any) string {
	switch typed := value.(type) {
	case json.Number:
		return typed.String()
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case uint:
		return uintString(typed)
	default:
		return ""
	}
}

func uintString(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}

func IsToolError(err error, code string) bool {
	var toolErr *ToolError
	return errors.As(err, &toolErr) && toolErr.Code == code
}
