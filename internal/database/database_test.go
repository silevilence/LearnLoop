package database

import (
	"os"
	"path/filepath"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/model"
)

func TestOpenAndMigrate(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "nested", "learnloop.db")
	db, err := Open(config.DatabaseConfig{Driver: "sqlite", DSN: databasePath})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if _, err := os.Stat(filepath.Dir(databasePath)); err != nil {
		t.Fatalf("database directory was not created: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if !db.Migrator().HasTable(&model.AppSetting{}) {
		t.Fatal("app settings table was not created")
	}
	if !db.Migrator().HasTable(&model.StudyTask{}) || !db.Migrator().HasTable(&model.StudyNote{}) {
		t.Fatal("learning tables were not created")
	}
}

func TestOpenRejectsUnsupportedDriver(t *testing.T) {
	if _, err := Open(config.DatabaseConfig{Driver: "postgres", DSN: "ignored"}); err == nil {
		t.Fatal("Open() error = nil, want unsupported driver error")
	}
}
