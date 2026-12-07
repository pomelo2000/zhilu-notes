package services

import (
	"os"
	"time"

	"notes/internal/search"
	"notes/internal/storage"
)

type AppStatus struct {
	DatabaseReady bool              `json:"databaseReady"`
	DatabasePath  string            `json:"databasePath"`
	Search        search.Capability `json:"search"`
	LastSavedAt   string            `json:"lastSavedAt"`
	StorageBytes  int64             `json:"storageBytes"`
}

type AppService struct {
	repo    *storage.Repository
	search  *search.Service
	dbPath  string
	savedAt time.Time
}

func NewAppService(repo *storage.Repository, searchService *search.Service, dbPath string) *AppService {
	return &AppService{
		repo:    repo,
		search:  searchService,
		dbPath:  dbPath,
		savedAt: time.Now(),
	}
}

func (s *AppService) Status() AppStatus {
	status := AppStatus{
		DatabaseReady: s.repo != nil && s.repo.DB() != nil,
		DatabasePath:  s.dbPath,
		Search:        s.search.Capability(),
		LastSavedAt:   s.savedAt.Format("15:04"),
	}
	if info, err := os.Stat(s.dbPath); err == nil {
		status.StorageBytes = info.Size()
	}
	return status
}

func (s *AppService) MarkSaved() {
	s.savedAt = time.Now()
}
