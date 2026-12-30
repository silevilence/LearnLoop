package repository

import (
	"context"
	"fmt"

	"learnloop/internal/model"

	"gorm.io/gorm"
)

type LearningRepository interface {
	CreateTaskWithPlan(context.Context, model.StudyTask, model.StudyPlan) error
	CreateTask(context.Context, model.StudyTask) error
	ListTasks(context.Context) ([]model.StudyTask, error)
	GetTask(context.Context, string) (model.StudyTask, error)
	SaveTask(context.Context, model.StudyTask) error
	DeleteTask(context.Context, string) error
	CreateMaterial(context.Context, model.Material, []model.MaterialLink) error
	ListMaterials(context.Context, string) ([]model.Material, error)
	GetMaterial(context.Context, string) (model.Material, error)
	ListMaterialLinks(context.Context, string) ([]model.MaterialLink, error)
	SaveMaterial(context.Context, model.Material, []model.MaterialLink) error
	DeleteMaterial(context.Context, string) error
	CreateNote(context.Context, model.StudyNote) error
	ListNotes(context.Context, string) ([]model.StudyNote, error)
	GetNote(context.Context, string) (model.StudyNote, error)
	SaveNote(context.Context, model.StudyNote) error
	DeleteNote(context.Context, string) error
	CreateCheckInIfAbsent(context.Context, model.CheckIn) (bool, error)
	ListCheckInsForDate(context.Context, string) ([]model.CheckIn, error)
}

func (r *GormLearningRepository) CreateTaskWithPlan(ctx context.Context, task model.StudyTask, plan model.StudyPlan) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("create task: %w", err)
		}
		if err := tx.Create(&plan).Error; err != nil {
			return fmt.Errorf("enroll task: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create task and curriculum: %w", err)
	}
	return nil
}

type GormLearningRepository struct{ db *gorm.DB }

func NewLearningRepository(db *gorm.DB) *GormLearningRepository {
	return &GormLearningRepository{db: db}
}

func (r *GormLearningRepository) CreateTask(ctx context.Context, task model.StudyTask) error {
	if err := r.db.WithContext(ctx).Create(&task).Error; err != nil {
		return fmt.Errorf("create study task: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) ListTasks(ctx context.Context) ([]model.StudyTask, error) {
	var tasks []model.StudyTask
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("list study tasks: %w", err)
	}
	return tasks, nil
}

func (r *GormLearningRepository) GetTask(ctx context.Context, id string) (model.StudyTask, error) {
	var task model.StudyTask
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		return model.StudyTask{}, fmt.Errorf("get study task: %w", err)
	}
	return task, nil
}

func (r *GormLearningRepository) SaveTask(ctx context.Context, task model.StudyTask) error {
	if err := r.db.WithContext(ctx).Save(&task).Error; err != nil {
		return fmt.Errorf("save study task: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) DeleteTask(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var practices []model.Practice
		if err := tx.Where("task_id = ?", id).Delete(&model.StudyAnswer{}).Error; err != nil {
			return fmt.Errorf("delete task answers: %w", err)
		}
		if err := tx.Where("task_id = ?", id).Delete(&model.StudyPlan{}).Error; err != nil {
			return fmt.Errorf("delete task course: %w", err)
		}
		if err := tx.Where("task_id = ?", id).Find(&practices).Error; err != nil {
			return fmt.Errorf("find task practices: %w", err)
		}
		for _, practice := range practices {
			for _, target := range []any{&model.PracticeAssociation{}, &model.PracticeFrequencyChange{}, &model.PracticeInstance{}, &model.PracticeFile{}} {
				if err := tx.Where("practice_id = ?", practice.ID).Delete(target).Error; err != nil {
					return fmt.Errorf("delete task practice relation: %w", err)
				}
			}
		}
		if err := tx.Where("task_id = ?", id).Delete(&model.Practice{}).Error; err != nil {
			return fmt.Errorf("delete task practices: %w", err)
		}
		var materials []model.Material
		if err := tx.Where("task_id = ?", id).Find(&materials).Error; err != nil {
			return fmt.Errorf("find task materials: %w", err)
		}
		for _, material := range materials {
			if err := deleteMaterialRelations(tx, material.ID); err != nil {
				return err
			}
		}
		if err := tx.Where("task_id = ?", id).Delete(&model.Material{}).Error; err != nil {
			return fmt.Errorf("delete task materials: %w", err)
		}
		if err := tx.Where("task_id = ?", id).Delete(&model.CheckIn{}).Error; err != nil {
			return fmt.Errorf("delete task check-ins: %w", err)
		}
		if result := tx.Delete(&model.StudyTask{}, "id = ?", id); result.Error != nil {
			return fmt.Errorf("delete study task: %w", result.Error)
		} else if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *GormLearningRepository) CreateMaterial(ctx context.Context, material model.Material, links []model.MaterialLink) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&material).Error; err != nil {
			return fmt.Errorf("create material: %w", err)
		}
		if len(links) > 0 {
			if err := tx.Create(&links).Error; err != nil {
				return fmt.Errorf("create material links: %w", err)
			}
		}
		return nil
	})
}

func (r *GormLearningRepository) ListMaterials(ctx context.Context, taskID string) ([]model.Material, error) {
	var materials []model.Material
	if err := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("created_at asc").Find(&materials).Error; err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	return materials, nil
}

func (r *GormLearningRepository) GetMaterial(ctx context.Context, id string) (model.Material, error) {
	var material model.Material
	if err := r.db.WithContext(ctx).First(&material, "id = ?", id).Error; err != nil {
		return model.Material{}, fmt.Errorf("get material: %w", err)
	}
	return material, nil
}

func (r *GormLearningRepository) ListMaterialLinks(ctx context.Context, materialID string) ([]model.MaterialLink, error) {
	var links []model.MaterialLink
	if err := r.db.WithContext(ctx).Where("material_id = ?", materialID).Order("created_at asc").Find(&links).Error; err != nil {
		return nil, fmt.Errorf("list material links: %w", err)
	}
	return links, nil
}

func (r *GormLearningRepository) SaveMaterial(ctx context.Context, material model.Material, links []model.MaterialLink) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&material).Error; err != nil {
			return fmt.Errorf("save material: %w", err)
		}
		if err := tx.Where("material_id = ?", material.ID).Delete(&model.MaterialLink{}).Error; err != nil {
			return fmt.Errorf("delete material links: %w", err)
		}
		if len(links) > 0 {
			if err := tx.Create(&links).Error; err != nil {
				return fmt.Errorf("replace material links: %w", err)
			}
		}
		return nil
	})
}

func (r *GormLearningRepository) DeleteMaterial(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := deleteMaterialRelations(tx, id); err != nil {
			return err
		}
		if result := tx.Delete(&model.Material{}, "id = ?", id); result.Error != nil {
			return fmt.Errorf("delete material: %w", result.Error)
		} else if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func deleteMaterialRelations(tx *gorm.DB, materialID string) error {
	if err := tx.Where("material_id = ?", materialID).Delete(&model.MaterialLink{}).Error; err != nil {
		return fmt.Errorf("delete material links: %w", err)
	}
	if err := tx.Where("material_id = ?", materialID).Delete(&model.StudyNote{}).Error; err != nil {
		return fmt.Errorf("delete material notes: %w", err)
	}
	if err := tx.Where("resource_type = ? AND resource_id = ?", "material", materialID).Delete(&model.PracticeAssociation{}).Error; err != nil {
		return fmt.Errorf("delete material practice associations: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) CreateNote(ctx context.Context, note model.StudyNote) error {
	if err := r.db.WithContext(ctx).Create(&note).Error; err != nil {
		return fmt.Errorf("create note: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) ListNotes(ctx context.Context, materialID string) ([]model.StudyNote, error) {
	var notes []model.StudyNote
	if err := r.db.WithContext(ctx).Where("material_id = ?", materialID).Order("updated_at desc").Find(&notes).Error; err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return notes, nil
}

func (r *GormLearningRepository) GetNote(ctx context.Context, id string) (model.StudyNote, error) {
	var note model.StudyNote
	if err := r.db.WithContext(ctx).First(&note, "id = ?", id).Error; err != nil {
		return model.StudyNote{}, fmt.Errorf("get note: %w", err)
	}
	return note, nil
}

func (r *GormLearningRepository) SaveNote(ctx context.Context, note model.StudyNote) error {
	if err := r.db.WithContext(ctx).Save(&note).Error; err != nil {
		return fmt.Errorf("save note: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) DeleteNote(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("resource_type = ? AND resource_id = ?", "note", id).Delete(&model.PracticeAssociation{}).Error; err != nil {
			return fmt.Errorf("delete note practice associations: %w", err)
		}
		result := tx.Delete(&model.StudyNote{}, "id = ?", id)
		if result.Error != nil {
			return fmt.Errorf("delete note: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (r *GormLearningRepository) CreateCheckInIfAbsent(ctx context.Context, checkIn model.CheckIn) (bool, error) {
	var existing model.CheckIn
	err := r.db.WithContext(ctx).Where("task_id = ? AND check_in_date = ?", checkIn.TaskID, checkIn.CheckInDate).First(&existing).Error
	if err == nil {
		return false, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, fmt.Errorf("find check-in: %w", err)
	}
	createErr := r.db.WithContext(ctx).Create(&checkIn).Error
	if createErr == nil {
		return true, nil
	}
	// A concurrent request may have added the same daily check-in after the
	// lookup. Read it once more so duplicate automatic/manual actions stay safe.
	if err := r.db.WithContext(ctx).Where("task_id = ? AND check_in_date = ?", checkIn.TaskID, checkIn.CheckInDate).First(&existing).Error; err == nil {
		return false, nil
	}
	return false, fmt.Errorf("create check-in: %w", createErr)
}

func (r *GormLearningRepository) ListCheckInsForDate(ctx context.Context, date string) ([]model.CheckIn, error) {
	var checkIns []model.CheckIn
	if err := r.db.WithContext(ctx).Where("check_in_date = ?", date).Find(&checkIns).Error; err != nil {
		return nil, fmt.Errorf("list check-ins: %w", err)
	}
	return checkIns, nil
}
