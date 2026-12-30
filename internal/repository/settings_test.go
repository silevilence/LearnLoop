package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"

	"gorm.io/gorm"
)

func TestGormSettingsRepository(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("open database: %v", err)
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
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	repository := NewSettingsRepository(db)
	setting := model.AppSetting{Key: "theme", Value: "dark"}
	if err := repository.Save(context.Background(), setting); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := repository.Get(context.Background(), setting.Key)
	if err != nil || got.Value != setting.Value {
		t.Fatalf("Get() = (%+v, %v), want saved setting", got, err)
	}
	if _, err := repository.Get(context.Background(), "missing"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("Get() error = %v, want record not found", err)
	}
}
