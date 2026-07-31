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
	if cfg.Driver != "sqlite" {
		return nil, fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DSN), 0o750); err != nil && filepath.Dir(cfg.DSN) != "." {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := gorm.Open(sqlite.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	return db, nil
}
