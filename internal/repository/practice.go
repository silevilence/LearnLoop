package repository

import (
	"context"
	"fmt"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

// PracticeRepository isolates practice persistence from its scheduling and
// judging rules. GormLearningRepository implements it alongside the existing
// learning repository so task ownership checks stay in one persistence layer.
type PracticeRepository interface {
	GetTask(context.Context, string) (model.StudyTask, error)
	GetMaterial(context.Context, string) (model.Material, error)
	GetNote(context.Context, string) (model.StudyNote, error)
	CreateCheckInIfAbsent(context.Context, model.CheckIn) (bool, error)
	CreatePractice(context.Context, model.Practice, []model.PracticeAssociation) error
	GetPractice(context.Context, string) (model.Practice, error)
	ListPractices(context.Context, string) ([]model.Practice, error)
	ListAllPractices(context.Context) ([]model.Practice, error)
	SavePractice(context.Context, model.Practice) error
	DeletePractice(context.Context, string) error
	ReplacePracticeAssociations(context.Context, string, []model.PracticeAssociation) error
	ListPracticeAssociations(context.Context, string) ([]model.PracticeAssociation, error)
	CreateFrequencyChange(context.Context, model.PracticeFrequencyChange) error
	ListFrequencyChanges(context.Context, string) ([]model.PracticeFrequencyChange, error)
	CreateInstanceIfAbsent(context.Context, model.PracticeInstance) (bool, error)
	GetInstance(context.Context, string) (model.PracticeInstance, error)
	GetInstanceByPracticeDate(context.Context, string, string) (model.PracticeInstance, error)
	ListInstances(context.Context, string) ([]model.PracticeInstance, error)
	ListPendingInstancesDueBy(context.Context, string) ([]model.PracticeInstance, error)
	SaveInstance(context.Context, model.PracticeInstance) error
	CreateFile(context.Context, model.PracticeFile) error
	GetFile(context.Context, string) (model.PracticeFile, error)
	ListFiles(context.Context, string, string) ([]model.PracticeFile, error)
	DeleteFile(context.Context, string) error
	SaveFile(context.Context, model.PracticeFile) error
}

func (r *GormLearningRepository) CreatePractice(ctx context.Context, practice model.Practice, associations []model.PracticeAssociation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&practice).Error; err != nil {
			return fmt.Errorf("create practice: %w", err)
		}
		if len(associations) > 0 {
			if err := tx.Create(&associations).Error; err != nil {
				return fmt.Errorf("create practice associations: %w", err)
			}
		}
		return nil
	})
}

func (r *GormLearningRepository) GetPractice(ctx context.Context, id string) (model.Practice, error) {
	var practice model.Practice
	if err := r.db.WithContext(ctx).First(&practice, "id = ?", id).Error; err != nil {
		return model.Practice{}, fmt.Errorf("get practice: %w", err)
	}
	return practice, nil
}

func (r *GormLearningRepository) ListPractices(ctx context.Context, taskID string) ([]model.Practice, error) {
	var practices []model.Practice
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("created_at asc").Find(&practices).Error; err != nil {
		return nil, fmt.Errorf("list practices: %w", err)
	}
	return practices, nil
}

func (r *GormLearningRepository) ListAllPractices(ctx context.Context) ([]model.Practice, error) {
	var practices []model.Practice
	if err := r.db.WithContext(ctx).Order("created_at asc").Find(&practices).Error; err != nil {
		return nil, fmt.Errorf("list all practices: %w", err)
	}
	return practices, nil
}

func (r *GormLearningRepository) SavePractice(ctx context.Context, practice model.Practice) error {
	if err := r.db.WithContext(ctx).Save(&practice).Error; err != nil {
		return fmt.Errorf("save practice: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) DeletePractice(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, target := range []any{&model.PracticeAssociation{}, &model.PracticeFrequencyChange{}, &model.PracticeInstance{}, &model.PracticeFile{}} {
			if err := tx.Where("practice_id = ?", id).Delete(target).Error; err != nil {
				return fmt.Errorf("delete practice relation: %w", err)
			}
		}
		result := tx.Delete(&model.Practice{}, "id = ?", id)
		if result.Error != nil {
			return fmt.Errorf("delete practice: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *GormLearningRepository) ReplacePracticeAssociations(ctx context.Context, practiceID string, associations []model.PracticeAssociation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("practice_id = ?", practiceID).Delete(&model.PracticeAssociation{}).Error; err != nil {
			return fmt.Errorf("delete practice associations: %w", err)
		}
		if len(associations) > 0 {
			if err := tx.Create(&associations).Error; err != nil {
				return fmt.Errorf("replace practice associations: %w", err)
			}
		}
		return nil
	})
}

func (r *GormLearningRepository) ListPracticeAssociations(ctx context.Context, practiceID string) ([]model.PracticeAssociation, error) {
	var associations []model.PracticeAssociation
	if err := r.db.WithContext(ctx).Where("practice_id = ?", practiceID).Order("created_at asc").Find(&associations).Error; err != nil {
		return nil, fmt.Errorf("list practice associations: %w", err)
	}
	return associations, nil
}

func (r *GormLearningRepository) CreateFrequencyChange(ctx context.Context, change model.PracticeFrequencyChange) error {
	if err := r.db.WithContext(ctx).Create(&change).Error; err != nil {
		return fmt.Errorf("create frequency change: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) ListFrequencyChanges(ctx context.Context, practiceID string) ([]model.PracticeFrequencyChange, error) {
	var changes []model.PracticeFrequencyChange
	if err := r.db.WithContext(ctx).Where("practice_id = ?", practiceID).Order("created_at desc").Find(&changes).Error; err != nil {
		return nil, fmt.Errorf("list frequency changes: %w", err)
	}
	return changes, nil
}

func (r *GormLearningRepository) CreateInstanceIfAbsent(ctx context.Context, instance model.PracticeInstance) (bool, error) {
	err := r.db.WithContext(ctx).Create(&instance).Error
	if err == nil {
		return true, nil
	}
	var existing model.PracticeInstance
	if lookupErr := r.db.WithContext(ctx).Where("practice_id = ? AND scheduled_date = ?", instance.PracticeID, instance.ScheduledDate).First(&existing).Error; lookupErr == nil {
		return false, nil
	}
	return false, fmt.Errorf("create practice instance: %w", err)
}

func (r *GormLearningRepository) GetInstance(ctx context.Context, id string) (model.PracticeInstance, error) {
	var instance model.PracticeInstance
	if err := r.db.WithContext(ctx).First(&instance, "id = ?", id).Error; err != nil {
		return model.PracticeInstance{}, fmt.Errorf("get practice instance: %w", err)
	}
	return instance, nil
}

func (r *GormLearningRepository) GetInstanceByPracticeDate(ctx context.Context, practiceID, date string) (model.PracticeInstance, error) {
	var instance model.PracticeInstance
	if err := r.db.WithContext(ctx).Where("practice_id = ? AND scheduled_date = ?", practiceID, date).First(&instance).Error; err != nil {
		return model.PracticeInstance{}, fmt.Errorf("get practice instance by date: %w", err)
	}
	return instance, nil
}

func (r *GormLearningRepository) ListInstances(ctx context.Context, practiceID string) ([]model.PracticeInstance, error) {
	var instances []model.PracticeInstance
	if err := r.db.WithContext(ctx).Where("practice_id = ?", practiceID).Order("scheduled_date desc").Find(&instances).Error; err != nil {
		return nil, fmt.Errorf("list practice instances: %w", err)
	}
	return instances, nil
}

func (r *GormLearningRepository) ListPendingInstancesDueBy(ctx context.Context, date string) ([]model.PracticeInstance, error) {
	var instances []model.PracticeInstance
	if err := r.db.WithContext(ctx).Where("status = ? AND scheduled_date <= ?", model.PracticeInstancePending, date).Order("scheduled_date asc").Find(&instances).Error; err != nil {
		return nil, fmt.Errorf("list due practice instances: %w", err)
	}
	return instances, nil
}

func (r *GormLearningRepository) SaveInstance(ctx context.Context, instance model.PracticeInstance) error {
	if err := r.db.WithContext(ctx).Save(&instance).Error; err != nil {
		return fmt.Errorf("save practice instance: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) CreateFile(ctx context.Context, file model.PracticeFile) error {
	if err := r.db.WithContext(ctx).Create(&file).Error; err != nil {
		return fmt.Errorf("create practice file: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) GetFile(ctx context.Context, id string) (model.PracticeFile, error) {
	var file model.PracticeFile
	if err := r.db.WithContext(ctx).First(&file, "id = ?", id).Error; err != nil {
		return model.PracticeFile{}, fmt.Errorf("get practice file: %w", err)
	}
	return file, nil
}

func (r *GormLearningRepository) ListFiles(ctx context.Context, practiceID, instanceID string) ([]model.PracticeFile, error) {
	var files []model.PracticeFile
	db := r.db.WithContext(ctx).Where("practice_id = ?", practiceID)
	if instanceID == "" {
		db = db.Where("instance_id = ''")
	} else {
		db = db.Where("instance_id = ?", instanceID)
	}
	if err := db.Order("created_at asc").Find(&files).Error; err != nil {
		return nil, fmt.Errorf("list practice files: %w", err)
	}
	return files, nil
}

func (r *GormLearningRepository) DeleteFile(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&model.PracticeFile{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("delete practice file: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *GormLearningRepository) SaveFile(ctx context.Context, file model.PracticeFile) error {
	if err := r.db.WithContext(ctx).Save(&file).Error; err != nil {
		return fmt.Errorf("save practice file: %w", err)
	}
	return nil
}
