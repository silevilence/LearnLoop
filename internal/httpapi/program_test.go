package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/config"
	"learnloop/internal/service"
)

func TestProgramTemplate(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		cfg := config.Default()
		cfg.StudyEnabled = enabled
		h, _ := studyAPIConfig(t, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
		var templates []string
		decodeData(t, requestLearning(t, h, "GET", "/api/v1/task-templates", nil), &templates)
		input := map[string]string{"title": "系分", "status": "in_progress", "template": "analyst"}
		reject := func() {
			body, err := json.Marshal(input)
			require.NoError(t, err)
			r := httptest.NewRequest("POST", "/api/v1/tasks", bytes.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.Equal(t, 400, w.Code)
		}
		if !enabled {
			require.Empty(t, templates)
			reject()
			continue
		}
		created := requestLearning(t, h, "POST", "/api/v1/tasks", input)
		require.Contains(t, templates, "analyst")
		require.Zero(t, created.Code)
		url := "/api/v1/tasks/" + getID(t, created) + "/study"
		var v service.StudyView
		decodeData(t, requestLearning(t, h, "GET", url, nil), &v)
		require.Equal(t, "analyst", v.Course)
		require.NotNil(t, v.Scope)
		require.Equal(t, 1, v.Revision)
		require.Empty(t, v.Lessons[0].Questions)
		input["template"] = "unknown"
		reject()
	}
}
