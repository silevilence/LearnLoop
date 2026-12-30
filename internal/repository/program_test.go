package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"
)

func TestProgramTransaction(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: ":memory:"})
	require.NoError(t, err)
	conn, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	require.NoError(t, database.Migrate(db))
	repo := NewLearningRepository(db)
	ctx := context.Background()
	task := model.StudyTask{ID: "one", Title: "备考", Status: model.TaskStatusInProgress}
	plan := model.StudyPlan{TaskID: "one", Revision: 1}
	require.NoError(t, repo.CreateTaskWithPlan(ctx, task, plan))
	require.Error(t, repo.CreateTaskWithPlan(ctx, task, plan))
	task.ID = "two"
	require.Error(t, repo.CreateTaskWithPlan(ctx, task, plan))
	_, err = repo.GetTask(ctx, "two")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
