package main

import (
	"notes/internal/storage"

	"gorm.io/gorm"
)

func openApplicationDatabase() (*gorm.DB, string, error) {
	if runningWailsBindings {
		db, err := storage.InitializeForTest()
		return db, ":memory:", err
	}
	return storage.OpenAtAppData("zhilu-notes")
}
