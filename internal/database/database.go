package database

import (
	"fmt"
	"os"
	"path/filepath"

	"learnloop/internal/config"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Open(cfg config.DatabaseConfig) (*gorm.DB, error) {
	// Database configuration is intentionally shaped for future drivers. This
	// initial release only ships SQLite, so selecting another driver fails early.
	if cfg.Driver != "sqlite" {
		return nil, fmt.Errorf("unsupported database driver %q: only sqlite is currently available", cfg.Driver)
	}
	databaseDir := filepath.Dir(cfg.DSN)
	if databaseDir != "." {
		if err := os.MkdirAll(databaseDir, 0o750); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}
	db, err := gorm.Open(sqlite.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	return db, nil
}
