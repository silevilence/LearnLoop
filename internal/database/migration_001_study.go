package database

import (
	"fmt"

	"gorm.io/gorm"

	"learnloop/internal/model"
)

// Only enrolled tasks receive a row. Existing exercises have no stable question IDs.
func migrateStudyV1(db *gorm.DB) error {
	if err := db.AutoMigrate(&model.StudyPlan{}, &model.StudyAnswer{}); err != nil {
		return fmt.Errorf("migration 001 (study): %w", err)
	}
	return nil
}
