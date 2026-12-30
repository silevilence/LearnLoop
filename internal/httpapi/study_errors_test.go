package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnloop/internal/config"
)

func postStudy(t *testing.T, h http.Handler, url, body string, want int) string {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s: want %d, got %d %s", url, want, rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}
func TestStudyAPIInvalidAndConflict(t *testing.T) {
	h, url := studyAPI(t)
	var blank struct{ Progress, Notes map[string]any }
	decodeData(t, requestLearning(t, h, "GET", url, nil), &blank)
	if blank.Progress == nil || blank.Notes == nil {
		t.Error("empty fields must be objects")
	}
	postStudy(t, h, url, "{", 400)
	postStudy(t, h, url+"/draft", "{", 400)
	postStudy(t, h, url+"/draft", "{}", 400)
	postStudy(t, h, url, `{"action":"publish","draft":{},"confirmed":true}`, 400)
	postStudy(t, h, "/api/v1/tasks/absent/study", `{"action":"unknown"}`, 404)
	postStudy(t, h, url, `{"action":"enroll","course":"analyst"}`, 200)
	postStudy(t, h, url, `{"action":"read","lesson":"flow"}`, 409)
	postStudy(t, h, url, `{"action":"review","revision":1,"lesson":"flow"}`, 400)
	var items []struct{ Mode string }
	decodeData(t, requestLearning(t, h, "GET", "/api/v1/study/today", nil), &items)
	if len(items) != 1 || items[0].Mode != "learn" {
		t.Fatal("recommendation missing")
	}
}

func TestStudyAIDraftAPI(t *testing.T) {
	draft := `{"title":"路线","goal":"计算","body":"距离比较","questions":[{"prompt":"短路","options":["1","2"],"hint":"比大小","answer":0,"explanation":"1 小于 2"},{"prompt":"长路","options":["2","3"],"answer":1,"hint":"比大小","explanation":"3 大于 2"}]}`
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/draft" {
			http.Error(w, "private-upstream", 500)
			return
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": draft}}}}); err != nil {
			t.Error(err)
		}
	}))
	defer provider.Close()
	cfg := config.Default()
	cfg.AI = config.AIConfig{Endpoint: provider.URL + "/draft", Token: "private-key", Model: "model"}
	valid := `{"source":"项目经历","target":"lesson","text":"private-snippet"}`
	h, url := studyAPIConfig(t, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	postStudy(t, h, url+"/draft", "{}", 400)
	out := postStudy(t, h, url+"/draft", valid, 200)
	if !strings.Contains(out, "项目经历") || strings.Contains(out, "private-key") {
		t.Fatal("wrong source")
	}
	var log bytes.Buffer
	cfg.AI.Endpoint = provider.URL + "/fail?secret=private-url"
	h, url = studyAPIConfig(t, cfg, slog.New(slog.NewJSONHandler(&log, nil)))
	out = postStudy(t, h, url+"/draft", valid, 502)
	if strings.Contains(log.String()+out, "private-") || !strings.Contains(log.String(), "request_id") {
		t.Fatal("unsafe log")
	}
}
