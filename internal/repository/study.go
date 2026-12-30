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
	err := r.db.WithContext(ctx).Where("task_id = ?", id).Limit(1).Find(&plan).Error
	if err != nil {
		return plan, fmt.Errorf("read study plan: %w", err)
	}
	if plan.Revision == 0 {
		return model.StudyPlan{TaskID: id}, nil
	}
	// Another tab can commit a newer revision between the two reads.
	if err := r.db.WithContext(ctx).Where("task_id = ? AND sequence <= ?", id, plan.Revision).Order("sequence DESC").Find(&plan.History).Error; err != nil {
		return plan, fmt.Errorf("read study answers: %w", err)
	}
	return plan, nil
}

func (r *GormLearningRepository) SaveStudy(ctx context.Context, plan model.StudyPlan) error {
	plan.TimerDeadline, plan.TimerWriting = plan.Data.Timer()
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var result *gorm.DB
		if plan.Revision == 1 {
			result = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&plan)
		} else {
			result = tx.Where("task_id = ? AND revision = ?", plan.TaskID, plan.Revision-1).Select("Revision", "Data", "TimerDeadline", "TimerWriting").Updates(&plan)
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
		if len(plan.NewAnswers) > 0 {
			if err := tx.Create(&plan.NewAnswers).Error; err != nil {
				return fmt.Errorf("record answers: %w", err)
			}
		}
		if plan.CheckIn != nil {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(plan.CheckIn).Error; err != nil {
				return fmt.Errorf("answer check-in: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("commit study: %w", err)
	}
	return nil
}

func (r *GormLearningRepository) ActiveStudyPlans(ctx context.Context) ([]model.StudyPlan, error) {
	var plans []model.StudyPlan
	db := r.db.WithContext(ctx)
	active := db.Model(&model.StudyTask{}).Select("id").Where("status = ?", model.TaskStatusInProgress)
	if err := db.Where("task_id IN (?)", active).Order("task_id").Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("list active courses: %w", err)
	}
	// Agenda eligibility needs successful diagnostics and notes. Read only
	// their metadata in one query, and respect each plan's snapshot revision.
	byTask := make(map[string]*model.StudyPlan)
	for i := range plans {
		p := &plans[i]
		if p.Data.Program != nil && p.Data.Program.Active && p.Data.Goal != nil {
			byTask[p.TaskID] = p
		}
	}
	if len(byTask) == 0 {
		return plans, nil
	}
	var answers []model.StudyAnswer
	if err := db.Select("id", "task_id", "sequence", "lesson", "diagnostic", "correct", "hinted", "repeat", "choice").
		Where("task_id IN (?)", active).Order("sequence DESC").Find(&answers).Error; err != nil {
		return nil, fmt.Errorf("read agenda history: %w", err)
	}
	for _, a := range answers {
		if p := byTask[a.TaskID]; p != nil && a.Sequence <= p.Revision && (a.Diagnostic || p.Data.Notes[a.ID] != "") {
			p.History = append(p.History, a)
		}
	}
	return plans, nil
}

func (r *GormLearningRepository) StudyTimers(ctx context.Context, now int64) ([]model.StudyPlan, error) {
	var active []model.StudyPlan
	db := r.db.WithContext(ctx)
	tasks := db.Model(&model.StudyTask{}).Select("id").Where("status = ?", model.TaskStatusInProgress)
	err := db.Select("task_id", "timer_deadline", "timer_writing").Where("timer_deadline > ? AND task_id IN (?)", now, tasks).Order("timer_deadline").Find(&active).Error
	if err != nil {
		return nil, fmt.Errorf("list study timers: %w", err)
	}
	return active, nil
}
