package storage

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"notes/internal/domain"
	"notes/internal/plain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultNotebookName = "个人知识库"

type Repository struct {
	db *gorm.DB
}

type CreateNotebookInput struct {
	Name      string
	Color     string
	SortOrder int
}

type UpdateNotebookInput struct {
	ID        uint
	Name      string
	Color     string
	SortOrder int
}

type CreateChecklistInput struct {
	Name      string
	SortOrder int
}

type UpdateChecklistInput struct {
	ID        uint
	Name      string
	SortOrder int
}

type CreateChecklistTaskInput struct {
	ChecklistID uint
	Title       string
	SortOrder   int
}

type UpdateChecklistTaskInput struct {
	ID          uint
	ChecklistID uint
	Title       string
	IsDone      bool
	SortOrder   int
}

type CreateNoteInput struct {
	NotebookID uint
	Title      string
	Content    string
	SortOrder  int
}

type UpdateNoteInput struct {
	ID         uint
	NotebookID *uint
	Title      string
	Content    string
	IsStarred  *bool
	Status     string
}

type CreateTagInput struct {
	Name  string
	Color string
}

type UpdateTagInput struct {
	ID    uint
	Name  string
	Color string
}

type Counts struct {
	ActiveNotes   int64
	ArchivedNotes int64
	Notebooks     map[uint]int64
	Tags          map[uint]int64
}

const (
	MCPAccessModeDisabled  = "disabled"
	MCPAccessModeReadOnly  = "read_only"
	MCPAccessModeReadWrite = "read_write"

	MCPAuditStatusSuccess  = "success"
	MCPAuditStatusRejected = "rejected"
)

type CreateMCPAuditEventInput struct {
	ClientLabel     string
	ToolName        string
	TargetNoteID    *uint
	Summary         string
	ResultStatus    string
	RejectionReason string
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) SeedDefaults() error {
	var count int64
	if err := r.db.Model(&domain.Notebook{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := r.CreateNotebook(CreateNotebookInput{
		Name:      defaultNotebookName,
		Color:     "#2a9d70",
		SortOrder: 0,
	})
	return err
}

func (r *Repository) DefaultNotebook() (domain.Notebook, error) {
	var notebook domain.Notebook
	err := r.db.Order("sort_order asc, id asc").First(&notebook).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if seedErr := r.SeedDefaults(); seedErr != nil {
			return domain.Notebook{}, seedErr
		}
		err = r.db.Order("sort_order asc, id asc").First(&notebook).Error
	}
	return notebook, err
}

func (r *Repository) CreateNotebook(input CreateNotebookInput) (domain.Notebook, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Notebook{}, errors.New("notebook name is required")
	}
	color := strings.TrimSpace(input.Color)
	if color == "" {
		color = "#2a9d70"
	}

	notebook := domain.Notebook{
		Name:      name,
		Color:     color,
		SortOrder: input.SortOrder,
	}
	if err := r.db.Create(&notebook).Error; err != nil {
		return domain.Notebook{}, err
	}
	return notebook, nil
}

func (r *Repository) ListNotebooks() ([]domain.Notebook, error) {
	var notebooks []domain.Notebook
	err := r.db.Order("sort_order asc, id asc").Find(&notebooks).Error
	return notebooks, err
}

func (r *Repository) UpdateNotebook(input UpdateNotebookInput) (domain.Notebook, error) {
	var notebook domain.Notebook
	if err := r.db.First(&notebook, input.ID).Error; err != nil {
		return domain.Notebook{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Notebook{}, errors.New("notebook name is required")
	}
	notebook.Name = name
	if color := strings.TrimSpace(input.Color); color != "" {
		notebook.Color = color
	}
	notebook.SortOrder = input.SortOrder
	if err := r.db.Save(&notebook).Error; err != nil {
		return domain.Notebook{}, err
	}
	return notebook, nil
}

func (r *Repository) DeleteNotebook(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var target domain.Notebook
		if err := tx.First(&target, id).Error; err != nil {
			return err
		}

		var fallback domain.Notebook
		err := tx.Where("id <> ?", id).Order("sort_order asc, id asc").First(&fallback).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fallback = domain.Notebook{Name: defaultNotebookName, Color: "#2a9d70"}
			if createErr := tx.Create(&fallback).Error; createErr != nil {
				return createErr
			}
		} else if err != nil {
			return err
		}

		if err := tx.Model(&domain.Note{}).Where("notebook_id = ?", id).Update("notebook_id", fallback.ID).Error; err != nil {
			return err
		}
		return tx.Delete(&target).Error
	})
}

func (r *Repository) CreateChecklist(input CreateChecklistInput) (domain.Checklist, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Checklist{}, errors.New("checklist name is required")
	}

	checklist := domain.Checklist{Name: name, SortOrder: input.SortOrder}
	if err := r.db.Create(&checklist).Error; err != nil {
		return domain.Checklist{}, err
	}
	return checklist, nil
}

func (r *Repository) ListChecklists() ([]domain.Checklist, error) {
	var checklists []domain.Checklist
	if err := r.db.Order("sort_order asc, id asc").Find(&checklists).Error; err != nil {
		return nil, err
	}
	for index := range checklists {
		var count int64
		if err := r.db.Model(&domain.ChecklistTask{}).Where("checklist_id = ?", checklists[index].ID).Count(&count).Error; err != nil {
			return nil, err
		}
		checklists[index].TaskCount = count
	}
	return checklists, nil
}

func (r *Repository) UpdateChecklist(input UpdateChecklistInput) (domain.Checklist, error) {
	var checklist domain.Checklist
	if err := r.db.First(&checklist, input.ID).Error; err != nil {
		return domain.Checklist{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Checklist{}, errors.New("checklist name is required")
	}
	checklist.Name = name
	checklist.SortOrder = input.SortOrder
	if err := r.db.Save(&checklist).Error; err != nil {
		return domain.Checklist{}, err
	}
	return checklist, nil
}

func (r *Repository) DeleteChecklist(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("checklist_id = ?", id).Delete(&domain.ChecklistTask{}).Error; err != nil {
			return err
		}
		return tx.Delete(&domain.Checklist{}, id).Error
	})
}

func (r *Repository) CreateChecklistTask(input CreateChecklistTaskInput) (domain.ChecklistTask, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.ChecklistTask{}, errors.New("task title is required")
	}
	task := domain.ChecklistTask{
		ChecklistID: input.ChecklistID,
		Title:       title,
		SortOrder:   input.SortOrder,
	}
	if err := r.db.Create(&task).Error; err != nil {
		return domain.ChecklistTask{}, err
	}
	return task, nil
}

func (r *Repository) ListChecklistTasks(checklistID uint) ([]domain.ChecklistTask, error) {
	var tasks []domain.ChecklistTask
	err := r.db.Where("checklist_id = ?", checklistID).Order("sort_order asc, id asc").Find(&tasks).Error
	return tasks, err
}

func (r *Repository) UpdateChecklistTask(input UpdateChecklistTaskInput) (domain.ChecklistTask, error) {
	var task domain.ChecklistTask
	if err := r.db.First(&task, input.ID).Error; err != nil {
		return domain.ChecklistTask{}, err
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.ChecklistTask{}, errors.New("task title is required")
	}
	task.ChecklistID = input.ChecklistID
	task.Title = title
	task.IsDone = input.IsDone
	task.SortOrder = input.SortOrder
	if err := r.db.Save(&task).Error; err != nil {
		return domain.ChecklistTask{}, err
	}
	return task, nil
}

func (r *Repository) DeleteChecklistTask(id uint) error {
	return r.db.Delete(&domain.ChecklistTask{}, id).Error
}

func (r *Repository) CreateNote(input CreateNoteInput) (domain.Note, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = "未命名笔记"
	}

	notebookID := input.NotebookID
	if notebookID == 0 {
		notebook, err := r.DefaultNotebook()
		if err != nil {
			return domain.Note{}, err
		}
		notebookID = notebook.ID
	}

	note := domain.Note{
		Title:      title,
		Content:    input.Content,
		NotebookID: notebookID,
		Status:     "active",
		SortOrder:  input.SortOrder,
		WordCount:  CountWords(input.Content),
	}
	if err := r.db.Create(&note).Error; err != nil {
		return domain.Note{}, err
	}
	return r.GetNote(note.ID)
}

func (r *Repository) GetNote(id uint) (domain.Note, error) {
	var note domain.Note
	err := r.db.Preload("Tags").Preload("Notebook").First(&note, id).Error
	return note, err
}

func (r *Repository) UpdateNote(input UpdateNoteInput) (domain.Note, error) {
	var note domain.Note
	if err := r.db.First(&note, input.ID).Error; err != nil {
		return domain.Note{}, err
	}

	if strings.TrimSpace(input.Title) != "" {
		note.Title = strings.TrimSpace(input.Title)
	}
	note.Content = input.Content
	note.WordCount = CountWords(input.Content)
	if input.NotebookID != nil {
		note.NotebookID = *input.NotebookID
	}
	if input.IsStarred != nil {
		note.IsStarred = *input.IsStarred
	}
	if strings.TrimSpace(input.Status) != "" {
		note.Status = strings.TrimSpace(input.Status)
	}

	if err := r.db.Save(&note).Error; err != nil {
		return domain.Note{}, err
	}
	return r.GetNote(note.ID)
}

func (r *Repository) ReorderNotes(noteIDs []uint) error {
	if len(noteIDs) == 0 {
		return nil
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		for index, id := range noteIDs {
			if err := tx.Model(&domain.Note{}).Where("id = ?", id).UpdateColumn("sort_order", index+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) ArchiveNote(id uint) error {
	return r.db.Model(&domain.Note{}).Where("id = ?", id).Updates(map[string]any{
		"is_archived": true,
		"status":      "archived",
	}).Error
}

func (r *Repository) RestoreNote(id uint) error {
	return r.db.Model(&domain.Note{}).Where("id = ?", id).Updates(map[string]any{
		"is_archived": false,
		"status":      "active",
		"deleted_at":  nil,
	}).Error
}

func (r *Repository) StarNote(id uint, starred bool) error {
	return r.db.Model(&domain.Note{}).Where("id = ?", id).Update("is_starred", starred).Error
}

func (r *Repository) DeleteNote(id uint) error {
	return r.db.Model(&domain.Note{}).Where("id = ?", id).Updates(map[string]any{
		"is_archived": false,
		"status":      "trashed",
		"deleted_at":  time.Now().UTC(),
	}).Error
}

func (r *Repository) ListNotes(notebookID uint, includeArchived bool) ([]domain.Note, error) {
	query := r.db.Preload("Tags").
		Order("CASE WHEN sort_order > 0 THEN 0 ELSE 1 END asc, sort_order asc, updated_at desc, id desc").
		Where("deleted_at IS NULL").Where("status <> ?", "trashed")
	if notebookID != 0 {
		query = query.Where("notebook_id = ?", notebookID)
	}
	if !includeArchived {
		query = query.Where("is_archived = ?", false)
	}

	var notes []domain.Note
	err := query.Find(&notes).Error
	return notes, err
}

func (r *Repository) ListTrashedNotes() ([]domain.Note, error) {
	var notes []domain.Note
	err := r.db.Preload("Tags").
		Where("status = ? OR deleted_at IS NOT NULL", "trashed").
		Order("deleted_at desc, updated_at desc, id desc").
		Find(&notes).Error
	return notes, err
}

func (r *Repository) EmptyTrash() error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Model(&domain.Note{}).Where("status = ? OR deleted_at IS NOT NULL", "trashed").Pluck("id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := hardDeleteNote(tx, id); err != nil {
				return err
			}
		}
		return nil
	})
}

func hardDeleteNote(tx *gorm.DB, id uint) error {
	if err := tx.Where("note_id = ?", id).Delete(&domain.NoteTag{}).Error; err != nil {
		return err
	}
	if err := tx.Where("note_id = ?", id).Delete(&domain.ExtractedTask{}).Error; err != nil {
		return err
	}
	if err := tx.Where("source_note_id = ? OR target_note_id = ?", id, id).Delete(&domain.NoteRelation{}).Error; err != nil {
		return err
	}
	return tx.Delete(&domain.Note{}, id).Error
}

func (r *Repository) CreateTag(input CreateTagInput) (domain.Tag, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Tag{}, errors.New("tag name is required")
	}
	color := strings.TrimSpace(input.Color)
	if color == "" {
		color = "#2a9d70"
	}

	tag := domain.Tag{Name: name, Color: color}
	if err := r.db.Where(domain.Tag{Name: name}).Attrs(domain.Tag{Color: color}).FirstOrCreate(&tag).Error; err != nil {
		return domain.Tag{}, err
	}
	return tag, nil
}

func (r *Repository) ListTags() ([]domain.Tag, error) {
	var tags []domain.Tag
	err := r.db.Order("name asc").Find(&tags).Error
	return tags, err
}

func (r *Repository) UpdateTag(input UpdateTagInput) (domain.Tag, error) {
	var tag domain.Tag
	if err := r.db.First(&tag, input.ID).Error; err != nil {
		return domain.Tag{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return domain.Tag{}, errors.New("tag name is required")
	}
	tag.Name = name
	if color := strings.TrimSpace(input.Color); color != "" {
		tag.Color = color
	}
	if err := r.db.Save(&tag).Error; err != nil {
		return domain.Tag{}, err
	}
	return tag, nil
}

func (r *Repository) DeleteTag(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id = ?", id).Delete(&domain.NoteTag{}).Error; err != nil {
			return err
		}
		return tx.Delete(&domain.Tag{}, id).Error
	})
}

func (r *Repository) AssignTag(noteID, tagID uint) error {
	return r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&domain.NoteTag{
		NoteID: noteID,
		TagID:  tagID,
	}).Error
}

func (r *Repository) RemoveTag(noteID, tagID uint) error {
	return r.db.Where("note_id = ? AND tag_id = ?", noteID, tagID).Delete(&domain.NoteTag{}).Error
}

func (r *Repository) Counts() (Counts, error) {
	counts := Counts{
		Notebooks: map[uint]int64{},
		Tags:      map[uint]int64{},
	}

	if err := r.db.Model(&domain.Note{}).Where("is_archived = ?", false).Where("deleted_at IS NULL").Where("status <> ?", "trashed").Count(&counts.ActiveNotes).Error; err != nil {
		return counts, err
	}
	if err := r.db.Model(&domain.Note{}).Where("is_archived = ?", true).Where("deleted_at IS NULL").Where("status <> ?", "trashed").Count(&counts.ArchivedNotes).Error; err != nil {
		return counts, err
	}

	var notebookRows []struct {
		NotebookID uint
		Count      int64
	}
	if err := r.db.Model(&domain.Note{}).
		Select("notebook_id, count(*) as count").
		Where("is_archived = ?", false).
		Where("deleted_at IS NULL").
		Where("status <> ?", "trashed").
		Group("notebook_id").
		Scan(&notebookRows).Error; err != nil {
		return counts, err
	}
	for _, row := range notebookRows {
		counts.Notebooks[row.NotebookID] = row.Count
	}

	var tagRows []struct {
		TagID uint
		Count int64
	}
	if err := r.db.Table("note_tags").
		Select("note_tags.tag_id, count(*) as count").
		Joins("join notes on notes.id = note_tags.note_id").
		Where("notes.is_archived = ?", false).
		Where("notes.deleted_at IS NULL").
		Where("notes.status <> ?", "trashed").
		Group("note_tags.tag_id").
		Scan(&tagRows).Error; err != nil {
		return counts, err
	}
	for _, row := range tagRows {
		counts.Tags[row.TagID] = row.Count
	}

	return counts, nil
}

func (r *Repository) ReplaceInsights(noteID uint, summary string, tasks []domain.ExtractedTask, relations []domain.NoteRelation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Note{}).Where("id = ?", noteID).Update("summary", summary).Error; err != nil {
			return err
		}
		if err := tx.Where("note_id = ?", noteID).Delete(&domain.ExtractedTask{}).Error; err != nil {
			return err
		}
		for _, task := range tasks {
			task.ID = 0
			task.NoteID = noteID
			if err := tx.Create(&task).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("source_note_id = ?", noteID).Delete(&domain.NoteRelation{}).Error; err != nil {
			return err
		}
		for _, relation := range relations {
			relation.ID = 0
			relation.SourceNoteID = noteID
			if relation.TargetNoteID == 0 {
				continue
			}
			if err := tx.Create(&relation).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) ListTasks(noteID uint) ([]domain.ExtractedTask, error) {
	var tasks []domain.ExtractedTask
	err := r.db.Where("note_id = ?", noteID).Order("is_done asc, confidence desc, id asc").Find(&tasks).Error
	return tasks, err
}

func (r *Repository) ListRelations(noteID uint) ([]domain.NoteRelation, error) {
	var relations []domain.NoteRelation
	err := r.db.Where("source_note_id = ?", noteID).Order("score desc, id asc").Find(&relations).Error
	return relations, err
}

func CountWords(text string) int {
	text = strings.TrimSpace(plain.Inline(text))
	if text == "" {
		return 0
	}

	words := 0
	inASCIIWord := false
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			words++
			inASCIIWord = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if !inASCIIWord {
				words++
				inASCIIWord = true
			}
		default:
			inASCIIWord = false
		}
	}

	if words == 0 && utf8.RuneCountInString(text) > 0 {
		return 1
	}
	return words
}

func (r *Repository) MCPSettings() (domain.MCPSettings, error) {
	var settings domain.MCPSettings
	err := r.db.First(&settings, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		settings = domain.MCPSettings{ID: 1, AccessMode: MCPAccessModeReadOnly}
		if createErr := r.db.Create(&settings).Error; createErr != nil {
			return domain.MCPSettings{}, createErr
		}
		return settings, nil
	}
	return settings, err
}

func (r *Repository) UpdateMCPAccessMode(accessMode string) (domain.MCPSettings, error) {
	accessMode = strings.TrimSpace(accessMode)
	if !validMCPAccessMode(accessMode) {
		return domain.MCPSettings{}, errors.New("invalid MCP access mode")
	}

	settings, err := r.MCPSettings()
	if err != nil {
		return domain.MCPSettings{}, err
	}
	settings.AccessMode = accessMode
	if err := r.db.Save(&settings).Error; err != nil {
		return domain.MCPSettings{}, err
	}
	return settings, nil
}

func validMCPAccessMode(accessMode string) bool {
	switch accessMode {
	case MCPAccessModeDisabled, MCPAccessModeReadOnly, MCPAccessModeReadWrite:
		return true
	default:
		return false
	}
}

func (r *Repository) CreateMCPAuditEvent(input CreateMCPAuditEventInput) (domain.MCPAuditEvent, error) {
	toolName := strings.TrimSpace(input.ToolName)
	if toolName == "" {
		return domain.MCPAuditEvent{}, errors.New("MCP audit tool name is required")
	}

	resultStatus := strings.TrimSpace(input.ResultStatus)
	if resultStatus == "" {
		resultStatus = MCPAuditStatusSuccess
	}
	if resultStatus != MCPAuditStatusSuccess && resultStatus != MCPAuditStatusRejected {
		return domain.MCPAuditEvent{}, errors.New("invalid MCP audit result status")
	}

	event := domain.MCPAuditEvent{
		ClientLabel:     strings.TrimSpace(input.ClientLabel),
		ToolName:        toolName,
		TargetNoteID:    input.TargetNoteID,
		Summary:         strings.TrimSpace(input.Summary),
		ResultStatus:    resultStatus,
		RejectionReason: strings.TrimSpace(input.RejectionReason),
	}
	if err := r.db.Create(&event).Error; err != nil {
		return domain.MCPAuditEvent{}, err
	}
	return event, nil
}

func (r *Repository) ListMCPAuditEvents(limit int) ([]domain.MCPAuditEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var events []domain.MCPAuditEvent
	err := r.db.Order("created_at desc, id desc").Limit(limit).Find(&events).Error
	return events, err
}
