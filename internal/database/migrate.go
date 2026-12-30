package database

import (
	"fmt"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.AppSetting{},
		&model.StudyTask{},
		&model.Material{},
		&model.MaterialLink{},
		&model.StudyNote{},
		&model.CheckIn{},
		&model.Practice{},
		&model.PracticeAssociation{},
		&model.PracticeFrequencyChange{},
		&model.PracticeInstance{},
		&model.PracticeFile{},
	); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return migrateStudyV1(db)
}
