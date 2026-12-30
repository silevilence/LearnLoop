package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"learnloop/internal/config"
	"learnloop/internal/database"
)

func studyAPI(t *testing.T) (http.Handler, string) {
	t.Helper()
	return studyAPIConfig(t, config.Default(), slog.New(slog.NewTextHandler(io.Discard, nil)))
}
func studyAPIConfig(t *testing.T, cfg config.Config, logger *slog.Logger) (http.Handler, string) {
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
	server, err := NewServer(cfg, db, logger)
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

func TestStudySubmission(t *testing.T) {
	h, url := studyAPI(t)
	var state struct {
		Revision int
		Open     map[string]any
		History  []struct {
			Correct bool
			Choice  int
		}
	}
	run := func(input map[string]any) {
		state.Open = nil
		decodeData(t, requestLearning(t, h, "POST", url, input), &state)
	}
	run(map[string]any{"action": "enroll", "course": "analyst"})
	run(map[string]any{"action": "open", "lesson": "flow", "revision": 1})
	id := state.Open["id"]
	if id == nil || state.Open["answer"] != nil || state.Open["explanation"] != nil {
		t.Fatalf("bad question: %v", state.Open)
	}
	answer := map[string]any{"action": "submit", "attempt": id, "choice": 2, "revision": 2}
	run(answer)
	run(answer)
	if len(state.History) != 1 || !state.History[0].Correct || state.Revision != 3 || state.Open != nil {
		t.Fatalf("bad result %+v", state)
	}
	run(map[string]any{"action": "open", "lesson": "flow", "revision": 3})
	if state.Open["id"] == id {
		t.Fatal("new question should be independent")
	}
	var tasks []struct{ CheckedInToday bool }
	decodeData(t, requestLearning(t, h, "GET", "/api/v1/tasks", nil), &tasks)
	if !tasks[0].CheckedInToday {
		t.Fatal("no check-in")
	}
}
