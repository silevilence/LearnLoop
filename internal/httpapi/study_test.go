package httpapi

import (
	"io"
	"learnloop/internal/config"
	"learnloop/internal/database"
	"log/slog"
	"net/http"
	"testing"
)

func studyAPI(t *testing.T) (http.Handler, string) {
	t.Helper()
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
	server, err := NewServer(config.Default(), db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	task := requestLearning(t, server.Handler, "POST", "/api/v1/tasks", map[string]string{"title": "备考", "status": "in_progress"})
	return server.Handler, "/api/v1/tasks/" + getID(t, task) + "/study"
}

func TestStudyEnrollment(t *testing.T) {
	h, url := studyAPI(t)
	var state struct {
		Revision int
		Lessons  []struct {
			ID        string
			Questions []any
		}
		Current  string
		Progress map[string]struct{ Read bool }
	}
	load := func(input any) {
		method := "POST"
		if input == nil {
			method = "GET"
		}
		decodeData(t, requestLearning(t, h, method, url, input), &state)
	}
	load(nil)
	if state.Revision != 0 || len(state.Lessons) > 0 {
		t.Fatal("new task enrolled automatically")
	}
	load(map[string]any{"action": "enroll", "course": "analyst"})
	if state.Revision != 1 || state.Lessons[0].ID != "flow" || len(state.Lessons[0].Questions) > 0 {
		t.Fatalf("bad lesson view: %+v", state)
	}
	load(map[string]any{"action": "read", "lesson": "flow", "revision": 1})
	load(map[string]any{"action": "enroll", "course": "analyst"})
	load(nil)
	if state.Revision != 2 || state.Current != "flow" || !state.Progress["flow"].Read {
		t.Fatal("did not resume")
	}
}
