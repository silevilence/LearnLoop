package repository

import (
	"context"
	"errors"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"
)

func TestStudyTransactionAndConflict(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	r := NewLearningRepository(db)
	plan := model.StudyPlan{TaskID: "t", Revision: 1}
	if err := r.SaveStudy(ctx, plan); err == nil {
		t.Fatal("orphaned plan")
	}
	if err := r.CreateTask(ctx, model.StudyTask{ID: "t", Title: "目标", Status: model.TaskStatusInProgress}); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveStudy(ctx, plan); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveStudy(ctx, plan); !errors.Is(err, ErrStudyConflict) {
		t.Fatal("stale enroll accepted")
	}
	plan.Revision = 2
	plan.NewAnswers = []model.StudyAnswer{{TaskID: "t", ID: "a"}, {TaskID: "t", ID: "a"}}
	if err := r.SaveStudy(ctx, plan); err == nil {
		t.Fatal("expected duplicate failure")
	}
	v, err := r.Study(ctx, "t")
	if err != nil || v.Revision != 1 || len(v.History) != 0 {
		t.Fatal("partial transaction")
	}
	plan.NewAnswers = plan.NewAnswers[:1]
	if err := r.SaveStudy(ctx, plan); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveStudy(ctx, plan); !errors.Is(err, ErrStudyConflict) {
		t.Fatal("stale update accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := r.Study(cancelled, "t"); !errors.Is(err, context.Canceled) {
		t.Error("read ignoring cancellation")
	}
	if _, err := r.ActiveStudyPlans(cancelled); !errors.Is(err, context.Canceled) {
		t.Error("list ignoring cancellation")
	}
}
