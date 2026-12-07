package storage

import (
	"os"
	"path/filepath"

	"notes/internal/domain"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func InitializeForTest() (*gorm.DB, error) {
	return Open(":memory:")
}

func Open(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if err := AutoMigrate(db); err != nil {
		return nil, err
	}
	return db, nil
}

func OpenAtAppData(appName string) (*gorm.DB, string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, "", err
	}

	dataDir := filepath.Join(dir, appName)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, "", err
	}

	dbPath := filepath.Join(dataDir, "notes.sqlite3")
	db, err := Open(dbPath)
	if err != nil {
		return nil, "", err
	}

	return db, dbPath, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Notebook{},
		&domain.Checklist{},
		&domain.ChecklistTask{},
		&domain.Note{},
		&domain.Tag{},
		&domain.NoteTag{},
		&domain.ExtractedTask{},
		&domain.NoteRelation{},
		&domain.MCPSettings{},
		&domain.MCPAuditEvent{},
	)
}
