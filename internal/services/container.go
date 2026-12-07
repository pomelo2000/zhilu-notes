package services

import (
	"notes/internal/insights"
	"notes/internal/search"
	"notes/internal/storage"
)

type Container struct {
	App        *AppService
	Notebooks  *NotebookService
	Checklists *ChecklistService
	Notes      *NoteService
	Tags       *TagService
	Search     *SearchService
	Insights   *InsightService
	Debug      *DebugHTTPService
	MCP        *MCPService
}

func NewContainer(repo *storage.Repository, dbPath string, debugEnabled bool) *Container {
	searchService := search.NewService(repo)
	engine := insights.NewEngine()
	insightService := NewInsightService(repo, engine)
	return &Container{
		App:        NewAppService(repo, searchService, dbPath),
		Notebooks:  NewNotebookService(repo),
		Checklists: NewChecklistService(repo),
		Notes:      NewNoteService(repo, insightService, searchService),
		Tags:       NewTagService(repo),
		Search:     NewSearchService(searchService),
		Insights:   insightService,
		Debug:      NewDebugHTTPService(repo, debugEnabled),
		MCP:        NewMCPService(repo),
	}
}

func NewTestContainer() (*Container, error) {
	db, err := storage.InitializeForTest()
	if err != nil {
		return nil, err
	}
	repo := storage.NewRepository(db)
	if err := repo.SeedDefaults(); err != nil {
		return nil, err
	}
	return NewContainer(repo, ":memory:", false), nil
}
