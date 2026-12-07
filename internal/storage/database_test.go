package storage

import "testing"

func TestInitializeMigratesSchema(t *testing.T) {
	db, err := InitializeForTest()
	if err != nil {
		t.Fatalf("InitializeForTest() error = %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB() error = %v", err)
	}
	defer sqlDB.Close()

	tables := []string{
		"notebooks",
		"notes",
		"tags",
		"note_tags",
		"extracted_tasks",
		"note_relations",
		"mcp_settings",
		"mcp_audit_events",
	}

	for _, table := range tables {
		if !db.Migrator().HasTable(table) {
			t.Fatalf("expected table %q to exist", table)
		}
	}
}
