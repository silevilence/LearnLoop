package repository

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"learnloop/internal/model"
)

var ErrStudyConflict = errors.New("study revision changed")

func (r *GormLearningRepository) Study(ctx context.Context, id string) (model.StudyPlan, error) {
	var plan model.StudyPlan
	err := r.db.WithContext(ctx).Where("task_id = ?", id).Take(&plan).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.StudyPlan{TaskID: id}, nil
	}
	if err != nil {
		return plan, fmt.Errorf("read study plan: %w", err)
	}
	return plan, nil
}

func (r *GormLearningRepository) SaveStudy(ctx context.Context, plan model.StudyPlan) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var result *gorm.DB
		if plan.Revision == 1 {
			result = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&plan)
		} else {
			result = tx.Where("task_id = ? AND revision = ?", plan.TaskID, plan.Revision-1).Select("Revision", "Data").Updates(&plan)
		}
		if result.Error != nil {
			return fmt.Errorf("save study: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return ErrStudyConflict
		}
		// Check ownership after acquiring SQLite's write lock, including a concurrent delete.
		var task model.StudyTask
		if err := tx.Select("id").Take(&task, "id = ?", plan.TaskID).Error; err != nil {
			return fmt.Errorf("verify study task: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("commit study: %w", err)
	}
	return nil
}
