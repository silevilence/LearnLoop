package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
)

func TestLearningWorkflow(t *testing.T) {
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

	server, err := NewServer(config.Default(), db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	task := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title": "学习 Go", "description": "完成并发章节", "status": "in_progress",
	})
	taskID := getID(t, task)
	requestLearning(t, server.Handler, http.MethodPatch, "/api/v1/tasks/"+taskID, map[string]any{
		"title": "学习 Go（更新）", "description": "完成并发章节", "status": "completed",
	})
	secondTask := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title": "复盘系统设计", "description": "", "status": "in_progress",
	})
	secondTaskID := getID(t, secondTask)

	material := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks/"+taskID+"/materials", map[string]any{
		"title": "Go 并发实战", "type": "book", "links": []map[string]string{{"name": "目录", "url": "https://go.dev"}},
	})
	materialID := getID(t, material)
	requestLearning(t, server.Handler, http.MethodPatch, "/api/v1/materials/"+materialID, map[string]any{
		"title": "Go 并发实战（更新）", "type": "book", "links": []map[string]string{{"name": "包文档", "url": "https://pkg.go.dev"}},
	})

	note := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/materials/"+materialID+"/notes", map[string]any{
		"title": "channel 要点", "content": "# channel\n\n只传递所有权。",
	})
	noteID := getID(t, note)
	listedNotes := requestLearning(t, server.Handler, http.MethodGet, "/api/v1/materials/"+materialID+"/notes", nil)
	var noteList []struct {
		ID string `json:"id"`
	}
	decodeData(t, listedNotes, &noteList)
	if len(noteList) != 1 || noteList[0].ID != noteID {
		t.Fatalf("notes = %+v, want created note", noteList)
	}
	requestLearning(t, server.Handler, http.MethodPatch, "/api/v1/notes/"+noteID, map[string]any{
		"title": "channel 要点（更新）", "content": "- 不要用共享内存通信",
	})
	requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks/check-ins", map[string]any{
		"taskIds": []string{taskID, secondTaskID},
	})

	tasks := requestLearning(t, server.Handler, http.MethodGet, "/api/v1/tasks", nil)
	var taskList []struct {
		ID             string `json:"id"`
		CheckedInToday bool   `json:"checkedInToday"`
	}
	decodeData(t, tasks, &taskList)
	checkedIn := make(map[string]bool, len(taskList))
	for _, listedTask := range taskList {
		checkedIn[listedTask.ID] = listedTask.CheckedInToday
	}
	if len(taskList) != 2 || !checkedIn[taskID] || !checkedIn[secondTaskID] {
		t.Fatalf("task list = %+v, want auto checked-in task", taskList)
	}

	materials := requestLearning(t, server.Handler, http.MethodGet, "/api/v1/tasks/"+taskID+"/materials", nil)
	var materialList []struct {
		ID    string `json:"id"`
		Links []struct {
			Name string `json:"name"`
		} `json:"links"`
	}
	decodeData(t, materials, &materialList)
	if len(materialList) != 1 || materialList[0].ID != materialID || len(materialList[0].Links) != 1 {
		t.Fatalf("materials = %+v, want material with updated named link", materialList)
	}
	if materialList[0].Links[0].Name != "包文档" {
		t.Fatalf("material links = %+v, want updated named link", materialList[0].Links)
	}

	requestLearning(t, server.Handler, http.MethodDelete, "/api/v1/notes/"+noteID, nil)
	secondMaterial := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks/"+taskID+"/materials", map[string]any{
		"title": "待删除教材", "type": "article", "links": []map[string]string{},
	})
	requestLearning(t, server.Handler, http.MethodDelete, "/api/v1/materials/"+getID(t, secondMaterial), nil)
	requestLearning(t, server.Handler, http.MethodDelete, "/api/v1/tasks/"+taskID, nil)
	missing := httptest.NewRecorder()
	server.Handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+taskID+"/materials", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("deleted task materials status = %d, want 404", missing.Code)
	}
}

func TestTaskResponseUsesJavaScriptFriendlyJSONFields(t *testing.T) {
	db, err := database.Open(config.DatabaseConfig{Driver: "sqlite", DSN: filepath.Join(t.TempDir(), "contract.db")})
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
	server, err := NewServer(config.Default(), db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	response := requestLearning(t, server.Handler, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title": "前端可见的任务", "description": "", "status": "in_progress",
	})
	var fields map[string]any
	decodeData(t, response, &fields)
	if fields["id"] == nil || fields["title"] != "前端可见的任务" {
		t.Fatalf("task JSON = %s, want lower-camel id and title", response.Data)
	}
}

type learningResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func requestLearning(t *testing.T, handler http.Handler, method, path string, input any) learningResponse {
	t.Helper()
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, body)
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	handler.ServeHTTP(recorder, request)
	if recorder.Code < http.StatusOK || recorder.Code >= http.StatusMultipleChoices {
		t.Fatalf("%s %s = %d, body %s", method, path, recorder.Code, recorder.Body.String())
	}
	var response learningResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Code != 0 {
		t.Fatalf("response code = %d, message = %q", response.Code, response.Message)
	}
	return response
}

func getID(t *testing.T, response learningResponse) string {
	t.Helper()
	var item struct {
		ID string `json:"id"`
	}
	decodeData(t, response, &item)
	if item.ID == "" {
		t.Fatal("response data is missing ID")
	}
	return item.ID
}

func decodeData(t *testing.T, response learningResponse, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Data, target); err != nil {
		t.Fatalf("decode response data: %v", err)
	}
}
