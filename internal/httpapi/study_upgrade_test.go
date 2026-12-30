package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"
	"learnloop/internal/repository"
)

func TestStudyUpgradeAndRollback(t *testing.T) {
	old := filepath.Join(t.TempDir(), "previous.db")
	cfg := config.Default()
	cfg.Database.DSN = old
	original, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	if err := original.AutoMigrate(&model.StudyTask{}, &model.CheckIn{}, &model.Material{}, &model.StudyNote{}, &model.Practice{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		if err := original.Create(&model.StudyTask{ID: id, Title: id, Status: model.TaskStatusInProgress}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := original.Create(&model.CheckIn{ID: "x", TaskID: "b", CheckInDate: "2024-01-01", Source: "manual"}).Error; err != nil {
		t.Fatal(err)
	}
	sql, err := original.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sql.Close(); err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(old)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Database.DSN = filepath.Join(t.TempDir(), "upgrade.db")
	if err := os.WriteFile(cfg.Database.DSN, bytes, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	h := server.Handler
	for _, id := range []string{"a", "b"} {
		url := "/api/v1/tasks/" + id + "/study"
		requestLearning(t, h, "POST", url, map[string]any{"action": "enroll", "course": "analyst"})
		var state struct{ Open struct{ ID string } }
		decodeData(t, requestLearning(t, h, "POST", url, map[string]any{"action": "open", "lesson": "flow", "revision": 1}), &state)
		requestLearning(t, h, "POST", url, map[string]any{"action": "submit", "attempt": state.Open.ID, "revision": 2, "choice": 3})
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEARNLOOP_STUDY_ENABLED", "false")
	disabled, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := NewServer(disabled, db, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	var tasks []struct{ StudyEnabled bool }
	decodeData(t, requestLearning(t, legacy.Handler, "GET", "/api/v1/tasks", nil), &tasks)
	if len(tasks) != 2 || tasks[0].StudyEnabled {
		t.Fatal("rollback lost tasks or still shows learning")
	}
	rec := httptest.NewRecorder()
	legacy.Handler.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/tasks/a/study", strings.NewReader(`{"action":"read","lesson":"flow","revision":3}`)))
	if rec.Code != 404 {
		t.Fatal("feature still writable", rec.Code)
	}
	requestLearning(t, legacy.Handler, "DELETE", "/api/v1/tasks/a", nil)
	ctx := context.Background()
	repo := repository.NewLearningRepository(db)
	gone, err := repo.Study(ctx, "a")
	if err != nil || gone.Revision != 0 {
		t.Fatal("orphaned course", err)
	}
	var count int64
	if err := db.Model(&model.StudyAnswer{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatal("orphaned answers", err)
	}
	kept, err := repo.Study(ctx, "b")
	if err != nil || len(kept.History) != 1 || kept.Data.Lessons[0].ID != "flow" || kept.Revision != 3 {
		t.Fatal("lost other course", err)
	}
	if err := db.Model(&model.CheckIn{}).Where("task_id = ?", "b").Count(&count).Error; err != nil || count != 2 {
		t.Fatal("lost old check-in", err)
	}
	requestLearning(t, h, "GET", "/api/v1/tasks/b/study", nil)
}
