package services

import (
	"reflect"
	"testing"
)

func newTestServices(t *testing.T) *Container {
	t.Helper()

	container, err := NewTestContainer()
	if err != nil {
		t.Fatalf("NewTestContainer() error = %v", err)
	}
	return container
}

func TestServicesExposeWorkspaceFlow(t *testing.T) {
	container := newTestServices(t)

	status := container.App.Status()
	if !status.DatabaseReady {
		t.Fatalf("expected database ready status: %#v", status)
	}
	if !status.Search.Available {
		t.Fatalf("expected search capability: %#v", status.Search)
	}

	notebook, err := container.Notebooks.Create(CreateNotebookRequest{
		Name:  "产品研究",
		Color: "#2a9d70",
	})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}

	note, err := container.Notes.Create(CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "AI 搜索质量评估",
		Content:    "语义搜索需要来源、置信度和回到原文。\n- [ ] 补充 Notion 离线能力对比",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	tag, err := container.Tags.Create(CreateTagRequest{Name: "AI", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("Tags.Create() error = %v", err)
	}
	if err := container.Tags.Assign(note.ID, tag.ID); err != nil {
		t.Fatalf("Tags.Assign() error = %v", err)
	}

	updated, err := container.Notes.Update(UpdateNoteRequest{
		ID:      note.ID,
		Title:   "AI 搜索质量评估",
		Content: "语义搜索需要来源、置信度和回到原文。\n- [ ] 整理剪藏入口流程图",
	})
	if err != nil {
		t.Fatalf("Notes.Update() error = %v", err)
	}
	if updated.WordCount == 0 {
		t.Fatalf("expected updated word count")
	}

	results, err := container.Search.Query(SearchRequest{Text: "语义搜索", NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Search.Query() error = %v", err)
	}
	if len(results) != 1 || results[0].ID != note.ID {
		t.Fatalf("unexpected search results: %#v", results)
	}

	context, err := container.Insights.Context(note.ID)
	if err != nil {
		t.Fatalf("Insights.Context() error = %v", err)
	}
	if context.Summary == "" {
		t.Fatalf("expected summary in context: %#v", context)
	}
	if len(context.Tasks) < 1 {
		t.Fatalf("expected extracted task in context: %#v", context.Tasks)
	}

	if err := container.Notes.Star(note.ID, true); err != nil {
		t.Fatalf("Notes.Star() error = %v", err)
	}
	if err := container.Notes.Archive(note.ID); err != nil {
		t.Fatalf("Notes.Archive() error = %v", err)
	}

	list, err := container.Notes.List(ListNotesRequest{NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Notes.List() error = %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("archived note should be excluded from active list: %#v", list)
	}

	if err := container.Notes.Restore(note.ID); err != nil {
		t.Fatalf("Notes.Restore() error = %v", err)
	}
	list, err = container.Notes.List(ListNotesRequest{NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Notes.List() after restore error = %v", err)
	}
	if len(list) != 1 || list[0].ID != note.ID {
		t.Fatalf("restored note should be visible in active list: %#v", list)
	}
}

func TestServicesExposeIndependentChecklistFlow(t *testing.T) {
	container := newTestServices(t)

	checklist, err := container.Checklists.Create(CreateChecklistRequest{Name: "Launch", SortOrder: 1})
	if err != nil {
		t.Fatalf("Checklists.Create() error = %v", err)
	}
	task, err := container.Checklists.CreateTask(CreateChecklistTaskRequest{
		ChecklistID: checklist.ID,
		Title:       "Write release notes",
		SortOrder:   1,
	})
	if err != nil {
		t.Fatalf("Checklists.CreateTask() error = %v", err)
	}
	if task.Title != "Write release notes" || task.IsDone {
		t.Fatalf("unexpected task: %#v", task)
	}

	lists, err := container.Checklists.List()
	if err != nil {
		t.Fatalf("Checklists.List() error = %v", err)
	}
	if len(lists) != 1 || lists[0].TaskCount != 1 {
		t.Fatalf("unexpected checklists: %#v", lists)
	}
}

func TestServicesExposeTrashFlow(t *testing.T) {
	container := newTestServices(t)
	notebook, err := container.Notebooks.Create(CreateNotebookRequest{Name: "Trash", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	note, err := container.Notes.Create(CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "Move to trash",
		Content:    "temporary",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}

	if err := container.Notes.Delete(note.ID); err != nil {
		t.Fatalf("Notes.Delete() error = %v", err)
	}
	active, err := container.Notes.List(ListNotesRequest{NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Notes.List() error = %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("trashed note should be hidden from active list: %#v", active)
	}
	trashed, err := container.Notes.ListTrash()
	if err != nil {
		t.Fatalf("Notes.ListTrash() error = %v", err)
	}
	if len(trashed) != 1 || trashed[0].ID != note.ID || trashed[0].Status != "trashed" || trashed[0].DeletedAt == "" {
		t.Fatalf("unexpected trash list: %#v", trashed)
	}

	if err := container.Notes.Restore(note.ID); err != nil {
		t.Fatalf("Notes.Restore() from trash error = %v", err)
	}
	trashed, err = container.Notes.ListTrash()
	if err != nil {
		t.Fatalf("Notes.ListTrash() after restore error = %v", err)
	}
	if len(trashed) != 0 {
		t.Fatalf("trash should be empty after restore: %#v", trashed)
	}

	if err := container.Notes.Delete(note.ID); err != nil {
		t.Fatalf("Notes.Delete() second time error = %v", err)
	}
	if err := container.Notes.EmptyTrash(); err != nil {
		t.Fatalf("Notes.EmptyTrash() error = %v", err)
	}
	trashed, err = container.Notes.ListTrash()
	if err != nil {
		t.Fatalf("Notes.ListTrash() after empty error = %v", err)
	}
	if len(trashed) != 0 {
		t.Fatalf("trash should be empty: %#v", trashed)
	}
}

func TestNoteServiceReordersNotes(t *testing.T) {
	container := newTestServices(t)

	notebook, err := container.Notebooks.Create(CreateNotebookRequest{Name: "Sorting", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	first, err := container.Notes.Create(CreateNoteRequest{NotebookID: notebook.ID, Title: "First", Content: "first"})
	if err != nil {
		t.Fatalf("Notes.Create(first) error = %v", err)
	}
	second, err := container.Notes.Create(CreateNoteRequest{NotebookID: notebook.ID, Title: "Second", Content: "second"})
	if err != nil {
		t.Fatalf("Notes.Create(second) error = %v", err)
	}
	third, err := container.Notes.Create(CreateNoteRequest{NotebookID: notebook.ID, Title: "Third", Content: "third"})
	if err != nil {
		t.Fatalf("Notes.Create(third) error = %v", err)
	}

	if err := container.Notes.Reorder(ReorderNotesRequest{NoteIDs: []uint{second.ID, third.ID, first.ID}}); err != nil {
		t.Fatalf("Notes.Reorder() error = %v", err)
	}

	list, err := container.Notes.List(ListNotesRequest{NotebookID: notebook.ID})
	if err != nil {
		t.Fatalf("Notes.List() error = %v", err)
	}
	got := []uint{list[0].ID, list[1].ID, list[2].ID}
	want := []uint{second.ID, third.ID, first.ID}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ordered note ids = %v, want %v", got, want)
	}
	if list[0].SortOrder != 1 || list[1].SortOrder != 2 || list[2].SortOrder != 3 {
		t.Fatalf("sort orders = [%d %d %d], want [1 2 3]", list[0].SortOrder, list[1].SortOrder, list[2].SortOrder)
	}
}

func TestDebugServiceDisabledByDefault(t *testing.T) {
	container := newTestServices(t)

	if container.Debug.Enabled() {
		t.Fatalf("debug service should be disabled by default")
	}
	if err := container.Debug.Start(); err == nil {
		t.Fatalf("Start() should reject disabled debug service")
	}
}

func TestServiceDTOsExposeStringTimestamps(t *testing.T) {
	container := newTestServices(t)

	notebook, err := container.Notebooks.Create(CreateNotebookRequest{Name: "产品研究", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("Notebooks.Create() error = %v", err)
	}
	if kind := reflect.TypeOf(notebook.UpdatedAt).Kind(); kind != reflect.String {
		t.Fatalf("notebook UpdatedAt kind = %s, want string", kind)
	}

	note, err := container.Notes.Create(CreateNoteRequest{
		NotebookID: notebook.ID,
		Title:      "AI 搜索质量评估",
		Content:    "语义搜索需要来源。",
	})
	if err != nil {
		t.Fatalf("Notes.Create() error = %v", err)
	}
	if kind := reflect.TypeOf(note.UpdatedAt).Kind(); kind != reflect.String {
		t.Fatalf("note UpdatedAt kind = %s, want string", kind)
	}

	tag, err := container.Tags.Create(CreateTagRequest{Name: "AI", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("Tags.Create() error = %v", err)
	}
	if kind := reflect.TypeOf(tag.UpdatedAt).Kind(); kind != reflect.String {
		t.Fatalf("tag UpdatedAt kind = %s, want string", kind)
	}
}
