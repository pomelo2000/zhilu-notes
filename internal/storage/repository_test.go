package storage

import (
	"reflect"
	"testing"

	"notes/internal/domain"
)

func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	db, err := InitializeForTest()
	if err != nil {
		t.Fatalf("InitializeForTest() error = %v", err)
	}

	repo := NewRepository(db)
	if err := repo.SeedDefaults(); err != nil {
		t.Fatalf("SeedDefaults() error = %v", err)
	}
	return repo
}

func TestRepositoryPersistsNotebookNoteTagAndCounts(t *testing.T) {
	repo := newTestRepository(t)

	notebook, err := repo.CreateNotebook(CreateNotebookInput{
		Name:      "产品研究",
		Color:     "#2a9d70",
		SortOrder: 10,
	})
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}

	note, err := repo.CreateNote(CreateNoteInput{
		NotebookID: notebook.ID,
		Title:      "AI 笔记应用竞品分析",
		Content:    "印象笔记 Notion Craft 的信息架构差异",
	})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	if note.WordCount == 0 {
		t.Fatalf("expected word count to be calculated")
	}

	updated, err := repo.UpdateNote(UpdateNoteInput{
		ID:      note.ID,
		Title:   "AI 笔记应用竞品分析更新",
		Content: "补充 Notion 离线能力对比\n- [ ] 整理剪藏入口流程图",
	})
	if err != nil {
		t.Fatalf("UpdateNote() error = %v", err)
	}
	if updated.Title != "AI 笔记应用竞品分析更新" {
		t.Fatalf("updated title = %q", updated.Title)
	}
	if updated.WordCount <= note.WordCount {
		t.Fatalf("expected updated word count to grow, got %d <= %d", updated.WordCount, note.WordCount)
	}

	tag, err := repo.CreateTag(CreateTagInput{Name: "竞品", Color: "#e76f51"})
	if err != nil {
		t.Fatalf("CreateTag() error = %v", err)
	}
	if err := repo.AssignTag(note.ID, tag.ID); err != nil {
		t.Fatalf("AssignTag() error = %v", err)
	}

	detail, err := repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() error = %v", err)
	}
	if len(detail.Tags) != 1 || detail.Tags[0].Name != "竞品" {
		t.Fatalf("expected note tag to be loaded, got %#v", detail.Tags)
	}

	counts, err := repo.Counts()
	if err != nil {
		t.Fatalf("Counts() error = %v", err)
	}
	if counts.ActiveNotes != 1 {
		t.Fatalf("ActiveNotes = %d, want 1", counts.ActiveNotes)
	}
	if counts.Notebooks[notebook.ID] != 1 {
		t.Fatalf("notebook count = %d, want 1", counts.Notebooks[notebook.ID])
	}
	if counts.Tags[tag.ID] != 1 {
		t.Fatalf("tag count = %d, want 1", counts.Tags[tag.ID])
	}

	if err := repo.RemoveTag(note.ID, tag.ID); err != nil {
		t.Fatalf("RemoveTag() error = %v", err)
	}
	detail, err = repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() after RemoveTag error = %v", err)
	}
	if len(detail.Tags) != 0 {
		t.Fatalf("expected note tags to be removed, got %#v", detail.Tags)
	}

	if err := repo.ArchiveNote(note.ID); err != nil {
		t.Fatalf("ArchiveNote() error = %v", err)
	}
	counts, err = repo.Counts()
	if err != nil {
		t.Fatalf("Counts() after archive error = %v", err)
	}
	if counts.ActiveNotes != 0 || counts.ArchivedNotes != 1 {
		t.Fatalf("counts after archive = active %d archived %d", counts.ActiveNotes, counts.ArchivedNotes)
	}

	if err := repo.RestoreNote(note.ID); err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	counts, err = repo.Counts()
	if err != nil {
		t.Fatalf("Counts() after restore error = %v", err)
	}
	if counts.ActiveNotes != 1 || counts.ArchivedNotes != 0 {
		t.Fatalf("counts after restore = active %d archived %d", counts.ActiveNotes, counts.ArchivedNotes)
	}
}

func TestRepositoryMovesNotesWhenDeletingNotebook(t *testing.T) {
	repo := newTestRepository(t)

	defaultNotebook, err := repo.DefaultNotebook()
	if err != nil {
		t.Fatalf("DefaultNotebook() error = %v", err)
	}

	notebook, err := repo.CreateNotebook(CreateNotebookInput{Name: "会议纪要", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}

	note, err := repo.CreateNote(CreateNoteInput{
		NotebookID: notebook.ID,
		Title:      "周会",
		Content:    "补充行动项",
	})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	if err := repo.DeleteNotebook(notebook.ID); err != nil {
		t.Fatalf("DeleteNotebook() error = %v", err)
	}

	moved, err := repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() after notebook delete error = %v", err)
	}
	if moved.NotebookID != defaultNotebook.ID {
		t.Fatalf("moved notebook id = %d, want default %d", moved.NotebookID, defaultNotebook.ID)
	}
}

func TestRepositoryMovesDeletedNotesToTrashAndEmptiesTrash(t *testing.T) {
	repo := newTestRepository(t)
	notebook, err := repo.DefaultNotebook()
	if err != nil {
		t.Fatalf("DefaultNotebook() error = %v", err)
	}
	note, err := repo.CreateNote(CreateNoteInput{
		NotebookID: notebook.ID,
		Title:      "删除到回收站",
		Content:    "可恢复内容",
	})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	tag, err := repo.CreateTag(CreateTagInput{Name: "trash", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("CreateTag() error = %v", err)
	}
	if err := repo.AssignTag(note.ID, tag.ID); err != nil {
		t.Fatalf("AssignTag() error = %v", err)
	}

	if err := repo.DeleteNote(note.ID); err != nil {
		t.Fatalf("DeleteNote() error = %v", err)
	}
	active, err := repo.ListNotes(notebook.ID, false)
	if err != nil {
		t.Fatalf("ListNotes() error = %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("trashed note should be excluded from active notes: %#v", active)
	}
	trashed, err := repo.ListTrashedNotes()
	if err != nil {
		t.Fatalf("ListTrashedNotes() error = %v", err)
	}
	if len(trashed) != 1 || trashed[0].ID != note.ID || trashed[0].Status != "trashed" || trashed[0].DeletedAt == nil {
		t.Fatalf("unexpected trashed notes: %#v", trashed)
	}
	if len(trashed[0].Tags) != 1 {
		t.Fatalf("trash should preserve tags for restore, got %#v", trashed[0].Tags)
	}
	counts, err := repo.Counts()
	if err != nil {
		t.Fatalf("Counts() error = %v", err)
	}
	if counts.ActiveNotes != 0 || counts.ArchivedNotes != 0 || counts.Notebooks[notebook.ID] != 0 || counts.Tags[tag.ID] != 0 {
		t.Fatalf("trashed notes should not be counted: %#v", counts)
	}

	if err := repo.RestoreNote(note.ID); err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	restored, err := repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() after restore error = %v", err)
	}
	if restored.Status != "active" || restored.IsArchived || restored.DeletedAt != nil {
		t.Fatalf("unexpected restored note: %#v", restored)
	}

	if err := repo.DeleteNote(note.ID); err != nil {
		t.Fatalf("DeleteNote() second time error = %v", err)
	}
	if err := repo.EmptyTrash(); err != nil {
		t.Fatalf("EmptyTrash() error = %v", err)
	}
	trashed, err = repo.ListTrashedNotes()
	if err != nil {
		t.Fatalf("ListTrashedNotes() after empty error = %v", err)
	}
	if len(trashed) != 0 {
		t.Fatalf("trash should be empty after EmptyTrash: %#v", trashed)
	}
	if _, err := repo.GetNote(note.ID); err == nil {
		t.Fatalf("GetNote() after EmptyTrash should fail")
	}
}

func TestRepositoryUpdatesNotebookAndManagesTags(t *testing.T) {
	repo := newTestRepository(t)

	notebook, err := repo.CreateNotebook(CreateNotebookInput{Name: "Inbox", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	renamed, err := repo.UpdateNotebook(UpdateNotebookInput{ID: notebook.ID, Name: "Projects", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("UpdateNotebook() error = %v", err)
	}
	if renamed.Name != "Projects" || renamed.Color != "#4b7bd8" {
		t.Fatalf("renamed notebook = %#v", renamed)
	}

	note, err := repo.CreateNote(CreateNoteInput{NotebookID: notebook.ID, Title: "Tagged", Content: "content"})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	tag, err := repo.CreateTag(CreateTagInput{Name: "Draft", Color: "#e6a53b"})
	if err != nil {
		t.Fatalf("CreateTag() error = %v", err)
	}
	updatedTag, err := repo.UpdateTag(UpdateTagInput{ID: tag.ID, Name: "Final", Color: "#e76f51"})
	if err != nil {
		t.Fatalf("UpdateTag() error = %v", err)
	}
	if updatedTag.Name != "Final" || updatedTag.Color != "#e76f51" {
		t.Fatalf("updated tag = %#v", updatedTag)
	}
	if err := repo.AssignTag(note.ID, tag.ID); err != nil {
		t.Fatalf("AssignTag() error = %v", err)
	}
	if err := repo.DeleteTag(tag.ID); err != nil {
		t.Fatalf("DeleteTag() error = %v", err)
	}
	detail, err := repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() error = %v", err)
	}
	if len(detail.Tags) != 0 {
		t.Fatalf("deleted tag should be removed from notes, got %#v", detail.Tags)
	}
}

func TestRepositoryManagesIndependentChecklistsAndTasks(t *testing.T) {
	repo := newTestRepository(t)

	checklist, err := repo.CreateChecklist(CreateChecklistInput{Name: "Launch", SortOrder: 1})
	if err != nil {
		t.Fatalf("CreateChecklist() error = %v", err)
	}
	task, err := repo.CreateChecklistTask(CreateChecklistTaskInput{ChecklistID: checklist.ID, Title: "Write release notes", SortOrder: 1})
	if err != nil {
		t.Fatalf("CreateChecklistTask() error = %v", err)
	}

	checklists, err := repo.ListChecklists()
	if err != nil {
		t.Fatalf("ListChecklists() error = %v", err)
	}
	if len(checklists) != 1 || checklists[0].TaskCount != 1 {
		t.Fatalf("unexpected checklists: %#v", checklists)
	}

	tasks, err := repo.ListChecklistTasks(checklist.ID)
	if err != nil {
		t.Fatalf("ListChecklistTasks() error = %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Write release notes" || tasks[0].IsDone {
		t.Fatalf("unexpected tasks: %#v", tasks)
	}

	updated, err := repo.UpdateChecklistTask(UpdateChecklistTaskInput{
		ID:          task.ID,
		ChecklistID: checklist.ID,
		Title:       "Publish release notes",
		IsDone:      true,
		SortOrder:   1,
	})
	if err != nil {
		t.Fatalf("UpdateChecklistTask() error = %v", err)
	}
	if !updated.IsDone || updated.Title != "Publish release notes" {
		t.Fatalf("unexpected updated task: %#v", updated)
	}
}

func TestRepositoryReplacesInsights(t *testing.T) {
	repo := newTestRepository(t)
	notebook, err := repo.DefaultNotebook()
	if err != nil {
		t.Fatalf("DefaultNotebook() error = %v", err)
	}
	note, err := repo.CreateNote(CreateNoteInput{
		NotebookID: notebook.ID,
		Title:      "AI 搜索",
		Content:    "需要整理来源。",
	})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	target, err := repo.CreateNote(CreateNoteInput{
		NotebookID: notebook.ID,
		Title:      "语义搜索",
		Content:    "来源和置信度。",
	})
	if err != nil {
		t.Fatalf("CreateNote(target) error = %v", err)
	}

	if err := repo.ReplaceInsights(note.ID, "本地摘要", []domain.ExtractedTask{
		{NoteID: note.ID, Title: "整理来源", SourceText: "需要整理来源。", Confidence: 0.7},
	}, []domain.NoteRelation{
		{SourceNoteID: note.ID, TargetNoteID: target.ID, Score: 0.8, Reason: "关键词重叠"},
	}); err != nil {
		t.Fatalf("ReplaceInsights() error = %v", err)
	}

	updated, err := repo.GetNote(note.ID)
	if err != nil {
		t.Fatalf("GetNote() error = %v", err)
	}
	if updated.Summary != "本地摘要" {
		t.Fatalf("summary = %q", updated.Summary)
	}

	tasks, err := repo.ListTasks(note.ID)
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "整理来源" {
		t.Fatalf("unexpected tasks: %#v", tasks)
	}

	relations, err := repo.ListRelations(note.ID)
	if err != nil {
		t.Fatalf("ListRelations() error = %v", err)
	}
	if len(relations) != 1 || relations[0].TargetNoteID != target.ID {
		t.Fatalf("unexpected relations: %#v", relations)
	}
}

func TestRepositoryReordersNotes(t *testing.T) {
	repo := newTestRepository(t)

	notebook, err := repo.CreateNotebook(CreateNotebookInput{Name: "Sorting", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	first, err := repo.CreateNote(CreateNoteInput{NotebookID: notebook.ID, Title: "First", Content: "first"})
	if err != nil {
		t.Fatalf("CreateNote(first) error = %v", err)
	}
	second, err := repo.CreateNote(CreateNoteInput{NotebookID: notebook.ID, Title: "Second", Content: "second"})
	if err != nil {
		t.Fatalf("CreateNote(second) error = %v", err)
	}
	third, err := repo.CreateNote(CreateNoteInput{NotebookID: notebook.ID, Title: "Third", Content: "third"})
	if err != nil {
		t.Fatalf("CreateNote(third) error = %v", err)
	}

	if err := repo.ReorderNotes([]uint{third.ID, first.ID, second.ID}); err != nil {
		t.Fatalf("ReorderNotes() error = %v", err)
	}

	ordered, err := repo.ListNotes(notebook.ID, false)
	if err != nil {
		t.Fatalf("ListNotes() error = %v", err)
	}
	got := []uint{ordered[0].ID, ordered[1].ID, ordered[2].ID}
	want := []uint{third.ID, first.ID, second.ID}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered note ids = %v, want %v", got, want)
	}
	if ordered[0].SortOrder != 1 || ordered[1].SortOrder != 2 || ordered[2].SortOrder != 3 {
		t.Fatalf("sort orders = [%d %d %d], want [1 2 3]", ordered[0].SortOrder, ordered[1].SortOrder, ordered[2].SortOrder)
	}
}

func TestCountWordsIgnoresRichTextMarkup(t *testing.T) {
	count := CountWords("<h1>AI 搜索</h1><p>需要整理来源</p>")

	if count != CountWords("AI 搜索需要整理来源") {
		t.Fatalf("word count should ignore html markup, got %d", count)
	}
}
