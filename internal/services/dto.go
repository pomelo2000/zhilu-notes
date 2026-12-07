package services

import (
	"time"

	"notes/internal/domain"
	"notes/internal/search"
)

type NotebookDTO struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type TagDTO struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type ChecklistDTO struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	TaskCount int64  `json:"taskCount"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type ChecklistTaskDTO struct {
	ID          uint   `json:"id"`
	ChecklistID uint   `json:"checklistId"`
	Title       string `json:"title"`
	IsDone      bool   `json:"isDone"`
	SortOrder   int    `json:"sortOrder"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type NoteDTO struct {
	ID         uint        `json:"id"`
	Title      string      `json:"title"`
	Content    string      `json:"content"`
	Summary    string      `json:"summary"`
	NotebookID uint        `json:"notebookId"`
	Notebook   NotebookDTO `json:"notebook"`
	Tags       []TagDTO    `json:"tags"`
	IsStarred  bool        `json:"isStarred"`
	IsArchived bool        `json:"isArchived"`
	Status     string      `json:"status"`
	SortOrder  int         `json:"sortOrder"`
	WordCount  int         `json:"wordCount"`
	DeletedAt  string      `json:"deletedAt,omitempty"`
	CreatedAt  string      `json:"createdAt"`
	UpdatedAt  string      `json:"updatedAt"`
}

type ExtractedTaskDTO struct {
	ID         uint    `json:"id"`
	NoteID     uint    `json:"noteId"`
	Title      string  `json:"title"`
	SourceText string  `json:"sourceText"`
	IsDone     bool    `json:"isDone"`
	Confidence float64 `json:"confidence"`
	CreatedAt  string  `json:"createdAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

type NoteRelationDTO struct {
	ID           uint    `json:"id"`
	SourceNoteID uint    `json:"sourceNoteId"`
	TargetNoteID uint    `json:"targetNoteId"`
	Score        float64 `json:"score"`
	Reason       string  `json:"reason"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

type RelatedNoteDTO struct {
	Note     NoteDTO         `json:"note"`
	Relation NoteRelationDTO `json:"relation"`
}

type InsightContextDTO struct {
	Summary      string             `json:"summary"`
	Tasks        []ExtractedTaskDTO `json:"tasks"`
	RelatedNotes []RelatedNoteDTO   `json:"relatedNotes"`
	Status       string             `json:"status"`
	Error        string             `json:"error,omitempty"`
}

type SearchResultDTO struct {
	ID         uint     `json:"id"`
	NotebookID uint     `json:"notebookId"`
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Excerpt    string   `json:"excerpt"`
	Tags       []TagDTO `json:"tags"`
	UpdatedAt  string   `json:"updatedAt"`
	Score      int      `json:"score"`
}

func toNotebookDTO(notebook domain.Notebook) NotebookDTO {
	return NotebookDTO{
		ID:        notebook.ID,
		Name:      notebook.Name,
		Color:     notebook.Color,
		SortOrder: notebook.SortOrder,
		CreatedAt: formatTime(notebook.CreatedAt),
		UpdatedAt: formatTime(notebook.UpdatedAt),
	}
}

func toNotebookDTOs(notebooks []domain.Notebook) []NotebookDTO {
	items := make([]NotebookDTO, 0, len(notebooks))
	for _, notebook := range notebooks {
		items = append(items, toNotebookDTO(notebook))
	}
	return items
}

func toTagDTO(tag domain.Tag) TagDTO {
	return TagDTO{
		ID:        tag.ID,
		Name:      tag.Name,
		Color:     tag.Color,
		CreatedAt: formatTime(tag.CreatedAt),
		UpdatedAt: formatTime(tag.UpdatedAt),
	}
}

func toTagDTOs(tags []domain.Tag) []TagDTO {
	items := make([]TagDTO, 0, len(tags))
	for _, tag := range tags {
		items = append(items, toTagDTO(tag))
	}
	return items
}

func toChecklistDTO(checklist domain.Checklist) ChecklistDTO {
	return ChecklistDTO{
		ID:        checklist.ID,
		Name:      checklist.Name,
		SortOrder: checklist.SortOrder,
		TaskCount: checklist.TaskCount,
		CreatedAt: formatTime(checklist.CreatedAt),
		UpdatedAt: formatTime(checklist.UpdatedAt),
	}
}

func toChecklistDTOs(checklists []domain.Checklist) []ChecklistDTO {
	items := make([]ChecklistDTO, 0, len(checklists))
	for _, checklist := range checklists {
		items = append(items, toChecklistDTO(checklist))
	}
	return items
}

func toChecklistTaskDTO(task domain.ChecklistTask) ChecklistTaskDTO {
	return ChecklistTaskDTO{
		ID:          task.ID,
		ChecklistID: task.ChecklistID,
		Title:       task.Title,
		IsDone:      task.IsDone,
		SortOrder:   task.SortOrder,
		CreatedAt:   formatTime(task.CreatedAt),
		UpdatedAt:   formatTime(task.UpdatedAt),
	}
}

func toChecklistTaskDTOs(tasks []domain.ChecklistTask) []ChecklistTaskDTO {
	items := make([]ChecklistTaskDTO, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, toChecklistTaskDTO(task))
	}
	return items
}

func toNoteDTO(note domain.Note) NoteDTO {
	tags := toTagDTOs(note.Tags)
	deletedAt := ""
	if note.DeletedAt != nil {
		deletedAt = formatTime(*note.DeletedAt)
	}
	return NoteDTO{
		ID:         note.ID,
		Title:      note.Title,
		Content:    note.Content,
		Summary:    note.Summary,
		NotebookID: note.NotebookID,
		Notebook:   toNotebookDTO(note.Notebook),
		Tags:       tags,
		IsStarred:  note.IsStarred,
		IsArchived: note.IsArchived,
		Status:     note.Status,
		SortOrder:  note.SortOrder,
		WordCount:  note.WordCount,
		DeletedAt:  deletedAt,
		CreatedAt:  formatTime(note.CreatedAt),
		UpdatedAt:  formatTime(note.UpdatedAt),
	}
}

func toNoteDTOs(notes []domain.Note) []NoteDTO {
	items := make([]NoteDTO, 0, len(notes))
	for _, note := range notes {
		items = append(items, toNoteDTO(note))
	}
	return items
}

func toTaskDTO(task domain.ExtractedTask) ExtractedTaskDTO {
	return ExtractedTaskDTO{
		ID:         task.ID,
		NoteID:     task.NoteID,
		Title:      task.Title,
		SourceText: task.SourceText,
		IsDone:     task.IsDone,
		Confidence: task.Confidence,
		CreatedAt:  formatTime(task.CreatedAt),
		UpdatedAt:  formatTime(task.UpdatedAt),
	}
}

func toTaskDTOs(tasks []domain.ExtractedTask) []ExtractedTaskDTO {
	items := make([]ExtractedTaskDTO, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, toTaskDTO(task))
	}
	return items
}

func toRelationDTO(relation domain.NoteRelation) NoteRelationDTO {
	return NoteRelationDTO{
		ID:           relation.ID,
		SourceNoteID: relation.SourceNoteID,
		TargetNoteID: relation.TargetNoteID,
		Score:        relation.Score,
		Reason:       relation.Reason,
		CreatedAt:    formatTime(relation.CreatedAt),
		UpdatedAt:    formatTime(relation.UpdatedAt),
	}
}

func toSearchResultDTO(result search.Result) SearchResultDTO {
	return SearchResultDTO{
		ID:         result.ID,
		NotebookID: result.NotebookID,
		Title:      result.Title,
		Content:    result.Content,
		Excerpt:    result.Excerpt,
		Tags:       toTagDTOs(result.Tags),
		UpdatedAt:  result.UpdatedAt,
		Score:      result.Score,
	}
}

func toSearchResultDTOs(results []search.Result) []SearchResultDTO {
	items := make([]SearchResultDTO, 0, len(results))
	for _, result := range results {
		items = append(items, toSearchResultDTO(result))
	}
	return items
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}
