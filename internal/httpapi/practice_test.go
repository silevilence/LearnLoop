package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
)

func TestTablePracticeWorkflow(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "practice.db")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	cfg := config.Default()
	cfg.Storage.UploadDir = t.TempDir()
	server, err := NewServer(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	task := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks", map[string]any{"title": "复习 Go", "description": "", "status": "in_progress"})
	practice := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks/"+getID(t, task)+"/practices", map[string]any{
		"title": "并发表格", "type": "table", "frequency": map[string]any{"kind": "daily"}, "passingMode": "accuracy", "passingValue": 100,
		"table": map[string]any{"mode": "all", "cells": [][]map[string]string{{{"value": "章节", "state": "fixed"}, {"value": "channel", "state": "practice"}}}}, "associations": []any{},
	})
	practiceID := getID(t, practice)
	todos := requestLearning(t, server.Handler, http.MethodGet, "/api/v1/practices/todos", nil)
	var todoItems []struct {
		Instance struct {
			ID string `json:"id"`
		} `json:"instance"`
	}
	decodeData(t, todos, &todoItems)
	if len(todoItems) != 1 || todoItems[0].Instance.ID == "" {
		t.Fatalf("todos = %+v, want one due instance", todoItems)
	}
	started := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/practices/"+practiceID+"/start", map[string]any{"instanceId": todoItems[0].Instance.ID})
	var startData struct {
		Instance struct {
			ID string `json:"id"`
		} `json:"instance"`
		Question struct {
			Cells [][]struct {
				ID       string `json:"id"`
				Required bool   `json:"required"`
			} `json:"cells"`
		} `json:"question"`
	}
	decodeData(t, started, &startData)
	if !startData.Question.Cells[0][1].Required {
		t.Fatal("practice cell should be required in table question")
	}
	completed := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/practices/"+practiceID+"/instances/"+startData.Instance.ID+"/table-submissions", map[string]any{"answers": []map[string]string{{"cellId": startData.Question.Cells[0][1].ID, "value": " CHANNEL "}}})
	var result struct {
		Instance struct {
			Status       string `json:"status"`
			Passed       bool   `json:"passed"`
			CorrectCount int    `json:"correctCount"`
		} `json:"instance"`
	}
	decodeData(t, completed, &result)
	if result.Instance.Status != "completed" || !result.Instance.Passed || result.Instance.CorrectCount != 1 {
		t.Fatalf("submission result = %+v, want completed passed answer", result)
	}
}
