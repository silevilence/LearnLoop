package database

import (
	"fmt"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&model.AppSetting{}); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return nil
}
