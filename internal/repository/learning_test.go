package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
	"learnloop/internal/model"

	"gorm.io/gorm"
)

func TestGormLearningRepositoryWorkflow(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "learning.db")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	ctx := context.Background()
	repo := NewLearningRepository(db)
	task := model.StudyTask{ID: "task-1", Title: "学习 Go", Status: model.TaskStatusInProgress}
	if err := repo.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if tasks, err := repo.ListTasks(ctx); err != nil || len(tasks) != 1 {
		t.Fatalf("ListTasks() = (%+v, %v), want one task", tasks, err)
	}
	task, err = repo.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	task.Title = "学习 Go 并发"
	if err := repo.SaveTask(ctx, task); err != nil {
		t.Fatalf("SaveTask() error = %v", err)
	}

	material := model.Material{ID: "material-1", TaskID: task.ID, Title: "Go 语言圣经", Type: model.MaterialTypeBook}
	links := []model.MaterialLink{{ID: "link-1", MaterialID: material.ID, Name: "主页", URL: "https://go.dev"}}
	if err := repo.CreateMaterial(ctx, material, links); err != nil {
		t.Fatalf("CreateMaterial() error = %v", err)
	}
	if materials, err := repo.ListMaterials(ctx, task.ID); err != nil || len(materials) != 1 {
		t.Fatalf("ListMaterials() = (%+v, %v), want one material", materials, err)
	}
	if _, err := repo.GetMaterial(ctx, material.ID); err != nil {
		t.Fatalf("GetMaterial() error = %v", err)
	}
	material.Title = "Go 语言圣经（第二版）"
	replacementLinks := []model.MaterialLink{{ID: "link-2", MaterialID: material.ID, Name: "文档", URL: "https://pkg.go.dev"}}
	if err := repo.SaveMaterial(ctx, material, replacementLinks); err != nil {
		t.Fatalf("SaveMaterial() error = %v", err)
	}
	gotLinks, err := repo.ListMaterialLinks(ctx, material.ID)
	if err != nil || len(gotLinks) != 1 || gotLinks[0].ID != "link-2" {
		t.Fatalf("ListMaterialLinks() = (%+v, %v), want replacement link", gotLinks, err)
	}

	note := model.StudyNote{ID: "note-1", MaterialID: material.ID, Title: "第一章", Content: "笔记"}
	if err := repo.CreateNote(ctx, note); err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	if notes, err := repo.ListNotes(ctx, material.ID); err != nil || len(notes) != 1 {
		t.Fatalf("ListNotes() = (%+v, %v), want one note", notes, err)
	}
	note, err = repo.GetNote(ctx, note.ID)
	if err != nil {
		t.Fatalf("GetNote() error = %v", err)
	}
	note.Content = "更新后的笔记"
	if err := repo.SaveNote(ctx, note); err != nil {
		t.Fatalf("SaveNote() error = %v", err)
	}
	if err := repo.DeleteNote(ctx, note.ID); err != nil {
		t.Fatalf("DeleteNote() error = %v", err)
	}
	if err := repo.DeleteNote(ctx, note.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("DeleteNote() missing error = %v, want record not found", err)
	}

	checkIn := model.CheckIn{ID: "check-1", TaskID: task.ID, CheckInDate: "2026-08-01", Source: model.CheckInSourceManual}
	created, err := repo.CreateCheckInIfAbsent(ctx, checkIn)
	if err != nil || !created {
		t.Fatalf("CreateCheckInIfAbsent() = (%t, %v), want created", created, err)
	}
	created, err = repo.CreateCheckInIfAbsent(ctx, model.CheckIn{ID: "check-2", TaskID: task.ID, CheckInDate: checkIn.CheckInDate, Source: model.CheckInSourceNote})
	if err != nil || created {
		t.Fatalf("duplicate CreateCheckInIfAbsent() = (%t, %v), want not created", created, err)
	}
	if checkIns, err := repo.ListCheckInsForDate(ctx, checkIn.CheckInDate); err != nil || len(checkIns) != 1 {
		t.Fatalf("ListCheckInsForDate() = (%+v, %v), want one check-in", checkIns, err)
	}

	if err := repo.DeleteMaterial(ctx, material.ID); err != nil {
		t.Fatalf("DeleteMaterial() error = %v", err)
	}
	if _, err := repo.GetMaterial(ctx, material.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("GetMaterial() after delete error = %v, want record not found", err)
	}

	material.ID = "material-2"
	if err := repo.CreateMaterial(ctx, material, nil); err != nil {
		t.Fatalf("CreateMaterial() for task deletion error = %v", err)
	}
	if err := repo.CreateNote(ctx, model.StudyNote{ID: "note-2", MaterialID: material.ID, Title: "待级联删除"}); err != nil {
		t.Fatalf("CreateNote() for task deletion error = %v", err)
	}
	if err := repo.DeleteTask(ctx, task.ID); err != nil {
		t.Fatalf("DeleteTask() error = %v", err)
	}
	if _, err := repo.GetTask(ctx, task.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("GetTask() after delete error = %v, want record not found", err)
	}
	if notes, err := repo.ListNotes(ctx, material.ID); err != nil || len(notes) != 0 {
		t.Fatalf("ListNotes() after cascade = (%+v, %v), want none", notes, err)
	}
	if err := repo.DeleteTask(ctx, task.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("DeleteTask() missing error = %v, want record not found", err)
	}
}

func TestGormLearningRepositoryPropagatesDatabaseFailures(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "closed.db")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database connection: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	ctx := context.Background()
	repo := NewLearningRepository(db)
	task := model.StudyTask{ID: "task", Title: "任务", Status: model.TaskStatusInProgress}
	material := model.Material{ID: "material", TaskID: task.ID, Title: "教材", Type: model.MaterialTypeBook}
	note := model.StudyNote{ID: "note", MaterialID: material.ID, Title: "笔记"}
	checks := []struct {
		name string
		call func() error
	}{
		{"create task", func() error { return repo.CreateTask(ctx, task) }},
		{"list tasks", func() error { _, err := repo.ListTasks(ctx); return err }},
		{"get task", func() error { _, err := repo.GetTask(ctx, task.ID); return err }},
		{"save task", func() error { return repo.SaveTask(ctx, task) }},
		{"delete task", func() error { return repo.DeleteTask(ctx, task.ID) }},
		{"create material", func() error { return repo.CreateMaterial(ctx, material, nil) }},
		{"list materials", func() error { _, err := repo.ListMaterials(ctx, task.ID); return err }},
		{"get material", func() error { _, err := repo.GetMaterial(ctx, material.ID); return err }},
		{"list links", func() error { _, err := repo.ListMaterialLinks(ctx, material.ID); return err }},
		{"save material", func() error { return repo.SaveMaterial(ctx, material, nil) }},
		{"delete material", func() error { return repo.DeleteMaterial(ctx, material.ID) }},
		{"create note", func() error { return repo.CreateNote(ctx, note) }},
		{"list notes", func() error { _, err := repo.ListNotes(ctx, material.ID); return err }},
		{"get note", func() error { _, err := repo.GetNote(ctx, note.ID); return err }},
		{"save note", func() error { return repo.SaveNote(ctx, note) }},
		{"delete note", func() error { return repo.DeleteNote(ctx, note.ID) }},
		{"create check-in", func() error {
			_, err := repo.CreateCheckInIfAbsent(ctx, model.CheckIn{ID: "check", TaskID: task.ID, CheckInDate: "2026-08-01"})
			return err
		}},
		{"list check-ins", func() error { _, err := repo.ListCheckInsForDate(ctx, "2026-08-01"); return err }},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.call(); err == nil {
				t.Fatal("error = nil, want database error")
			}
		})
	}
}
