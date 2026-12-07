package search

import (
	"testing"

	"notes/internal/storage"
)

func setupSearchRepository(t *testing.T) (*storage.Repository, uint, uint) {
	t.Helper()

	db, err := storage.InitializeForTest()
	if err != nil {
		t.Fatalf("InitializeForTest() error = %v", err)
	}
	repo := storage.NewRepository(db)
	if err := repo.SeedDefaults(); err != nil {
		t.Fatalf("SeedDefaults() error = %v", err)
	}

	product, err := repo.CreateNotebook(storage.CreateNotebookInput{Name: "产品研究", Color: "#2a9d70"})
	if err != nil {
		t.Fatalf("CreateNotebook(product) error = %v", err)
	}
	meeting, err := repo.CreateNotebook(storage.CreateNotebookInput{Name: "会议纪要", Color: "#4b7bd8"})
	if err != nil {
		t.Fatalf("CreateNotebook(meeting) error = %v", err)
	}
	return repo, product.ID, meeting.ID
}

func TestSearchReturnsDefaultListForEmptyQuery(t *testing.T) {
	repo, productID, _ := setupSearchRepository(t)
	first, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "第一篇", Content: "产品研究"})
	if err != nil {
		t.Fatalf("CreateNote(first) error = %v", err)
	}
	second, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "第二篇", Content: "竞品分析"})
	if err != nil {
		t.Fatalf("CreateNote(second) error = %v", err)
	}

	service := NewService(repo)
	results, err := service.Query(Query{NotebookID: productID, Text: "   "})
	if err != nil {
		t.Fatalf("Query(empty) error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].ID != second.ID || results[1].ID != first.ID {
		t.Fatalf("empty query should return default updated list, got %#v", results)
	}
}

func TestSearchRanksAndScopesResults(t *testing.T) {
	repo, productID, meetingID := setupSearchRepository(t)
	titleMatch, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "AI 搜索质量评估", Content: "问答结果需要来源"})
	if err != nil {
		t.Fatalf("CreateNote(titleMatch) error = %v", err)
	}
	bodyMatch, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "Web Clipper 流程", Content: "剪藏内容进入 AI 搜索"})
	if err != nil {
		t.Fatalf("CreateNote(bodyMatch) error = %v", err)
	}
	otherNotebook, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: meetingID, Title: "AI 会议", Content: "搜索会议纪要"})
	if err != nil {
		t.Fatalf("CreateNote(otherNotebook) error = %v", err)
	}
	archived, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "AI 已归档", Content: "搜索"})
	if err != nil {
		t.Fatalf("CreateNote(archived) error = %v", err)
	}
	if err := repo.ArchiveNote(archived.ID); err != nil {
		t.Fatalf("ArchiveNote() error = %v", err)
	}

	service := NewService(repo)
	results, err := service.Query(Query{NotebookID: productID, Text: "AI 搜索"})
	if err != nil {
		t.Fatalf("Query(scoped) error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(scoped results) = %d, want 2: %#v", len(results), results)
	}
	if results[0].ID != titleMatch.ID {
		t.Fatalf("title match should rank first, got %d want %d", results[0].ID, titleMatch.ID)
	}
	if results[1].ID != bodyMatch.ID {
		t.Fatalf("body match should rank second, got %d want %d", results[1].ID, bodyMatch.ID)
	}

	global, err := service.Query(Query{Text: "AI"})
	if err != nil {
		t.Fatalf("Query(global) error = %v", err)
	}
	var sawOther bool
	var sawArchived bool
	for _, result := range global {
		if result.ID == otherNotebook.ID {
			sawOther = true
		}
		if result.ID == archived.ID {
			sawArchived = true
		}
	}
	if !sawOther {
		t.Fatalf("global search did not include other notebook result: %#v", global)
	}
	if sawArchived {
		t.Fatalf("global search included archived note: %#v", global)
	}
}

func TestSearchCapabilityIsReported(t *testing.T) {
	repo, _, _ := setupSearchRepository(t)
	service := NewService(repo)

	capability := service.Capability()
	if capability.Mode == "" {
		t.Fatalf("expected search capability mode")
	}
	if !capability.Available {
		t.Fatalf("expected search capability to be available")
	}
}

func TestSearchRefreshesIndexAfterNoteUpdate(t *testing.T) {
	repo, productID, _ := setupSearchRepository(t)
	note, err := repo.CreateNote(storage.CreateNoteInput{NotebookID: productID, Title: "初始标题", Content: "旧内容"})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	service := NewService(repo)
	if err := service.RefreshIndex(note.ID); err != nil {
		t.Fatalf("RefreshIndex(initial) error = %v", err)
	}

	updated, err := repo.UpdateNote(storage.UpdateNoteInput{
		ID:      note.ID,
		Title:   "语义搜索质量",
		Content: "新的索引内容",
	})
	if err != nil {
		t.Fatalf("UpdateNote() error = %v", err)
	}
	if err := service.RefreshIndex(updated.ID); err != nil {
		t.Fatalf("RefreshIndex(updated) error = %v", err)
	}

	results, err := service.Query(Query{Text: "新的索引内容"})
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	if len(results) != 1 || results[0].ID != note.ID {
		t.Fatalf("expected updated indexed content, got %#v", results)
	}
}

func TestSearchExcerptStripsRichTextMarkup(t *testing.T) {
	repo, productID, _ := setupSearchRepository(t)
	note, err := repo.CreateNote(storage.CreateNoteInput{
		NotebookID: productID,
		Title:      "富文本笔记",
		Content:    "<h1>标题</h1><p>正文 <strong>重点</strong></p>",
	})
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	service := NewService(repo)
	results, err := service.Query(Query{Text: "重点"})
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	if len(results) != 1 || results[0].ID != note.ID {
		t.Fatalf("expected rich text note in results, got %#v", results)
	}
	if results[0].Excerpt != "标题 正文 重点" {
		t.Fatalf("excerpt = %q, want stripped rich text", results[0].Excerpt)
	}
}
