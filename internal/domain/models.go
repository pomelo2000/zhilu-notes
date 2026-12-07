package domain

import "time"

type Notebook struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:120;not null" json:"name"`
	Color     string    `gorm:"size:32;not null;default:#2a9d70" json:"color"`
	SortOrder int       `gorm:"not null;default:0" json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Checklist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:120;not null" json:"name"`
	SortOrder int       `gorm:"not null;default:0" json:"sortOrder"`
	TaskCount int64     `gorm:"-" json:"taskCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ChecklistTask struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ChecklistID uint      `gorm:"not null;index" json:"checklistId"`
	Checklist   Checklist `json:"checklist"`
	Title       string    `gorm:"size:240;not null" json:"title"`
	IsDone      bool      `gorm:"not null;default:false" json:"isDone"`
	SortOrder   int       `gorm:"not null;default:0" json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Note struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	Title      string     `gorm:"size:240;not null" json:"title"`
	Content    string     `gorm:"type:text" json:"content"`
	Summary    string     `gorm:"type:text" json:"summary"`
	NotebookID uint       `gorm:"not null;index" json:"notebookId"`
	Notebook   Notebook   `json:"notebook"`
	Tags       []Tag      `gorm:"many2many:note_tags;" json:"tags"`
	IsStarred  bool       `gorm:"not null;default:false" json:"isStarred"`
	IsArchived bool       `gorm:"not null;default:false;index" json:"isArchived"`
	Status     string     `gorm:"size:40;not null;default:active;index" json:"status"`
	SortOrder  int        `gorm:"not null;default:0" json:"sortOrder"`
	WordCount  int        `gorm:"not null;default:0" json:"wordCount"`
	DeletedAt  *time.Time `gorm:"index" json:"deletedAt,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:80;not null;uniqueIndex" json:"name"`
	Color     string    `gorm:"size:32;not null;default:#2a9d70" json:"color"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type NoteTag struct {
	NoteID    uint      `gorm:"primaryKey;column:note_id" json:"noteId"`
	TagID     uint      `gorm:"primaryKey;column:tag_id" json:"tagId"`
	CreatedAt time.Time `json:"createdAt"`
}

func (NoteTag) TableName() string {
	return "note_tags"
}

type ExtractedTask struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	NoteID     uint      `gorm:"not null;index" json:"noteId"`
	Title      string    `gorm:"size:240;not null" json:"title"`
	SourceText string    `gorm:"type:text" json:"sourceText"`
	IsDone     bool      `gorm:"not null;default:false" json:"isDone"`
	Confidence float64   `gorm:"not null;default:0" json:"confidence"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type NoteRelation struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SourceNoteID uint      `gorm:"not null;index:idx_note_relation_pair,unique" json:"sourceNoteId"`
	TargetNoteID uint      `gorm:"not null;index:idx_note_relation_pair,unique" json:"targetNoteId"`
	Score        float64   `gorm:"not null;default:0" json:"score"`
	Reason       string    `gorm:"size:240" json:"reason"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type MCPSettings struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	AccessMode string    `gorm:"size:40;not null;default:read_only" json:"accessMode"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type MCPAuditEvent struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ClientLabel     string    `gorm:"size:120" json:"clientLabel"`
	ToolName        string    `gorm:"size:120;not null;index" json:"toolName"`
	TargetNoteID    *uint     `gorm:"index" json:"targetNoteId,omitempty"`
	Summary         string    `gorm:"size:500" json:"summary"`
	ResultStatus    string    `gorm:"size:40;not null;index" json:"resultStatus"`
	RejectionReason string    `gorm:"size:500" json:"rejectionReason"`
	CreatedAt       time.Time `json:"createdAt"`
}
