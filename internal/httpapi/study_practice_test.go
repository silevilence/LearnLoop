package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnloop/internal/model"
	"learnloop/internal/service"
)

func oldPracticeInput(title string) service.SavePracticeInput {
	return service.SavePracticeInput{Title: title, Type: model.PracticeTypeOffline,
		Frequency:   service.PracticeFrequency{Kind: model.FrequencyEbbinghaus, EbbinghausIntervals: []int{2, 4}},
		PassingMode: model.PassingAccuracy, PassingValue: 80}
}

func practiceStatus(t *testing.T, h http.Handler, method, url string, input any, want int) {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, url, bytes.NewReader(raw))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: want status %d, got %d %s", method, url, want, w.Code, w.Body.String())
	}
}

func TestStudyPracticeIsolation(t *testing.T) {
	h, url := studyAPI(t)
	task := strings.TrimSuffix(url, "/study")
	other := getID(t, requestLearning(t, h, "POST", "/api/v1/tasks", map[string]string{"title": "其他任务", "status": "in_progress"}))
	v := oldPracticeInput("线下答题")
	first := getID(t, requestLearning(t, h, "POST", task+"/practices", v))
	second := getID(t, requestLearning(t, h, "POST", "/api/v1/tasks/"+other+"/practices", v))
	var started service.StartedPractice
	decodeData(t, requestLearning(t, h, "POST", "/api/v1/practices/"+first+"/start", nil), &started)
	v.Type = model.PracticeTypeTable
	v.Table = service.PracticeTable{Mode: "all", Cells: [][]service.TableCell{{{State: service.TableCellPractice, Value: "订单"}}}}
	table := getID(t, requestLearning(t, h, "POST", "/api/v1/tasks/"+other+"/practices", v))
	practiceStatus(t, h, "POST", "/api/v1/practices/"+table+"/instances/"+started.Instance.ID+"/table-submissions", map[string]any{"answers": []any{}}, 400)
	practiceStatus(t, h, "POST", "/api/v1/practices/"+second+"/start", map[string]string{"instanceId": started.Instance.ID}, 400)
	bad := "/api/v1/practices/" + second + "/instances/" + started.Instance.ID
	for _, endpoint := range []string{"/offline-submissions", "/reschedule-tomorrow"} {
		practiceStatus(t, h, "POST", bad+endpoint, map[string]bool{"passed": true}, http.StatusBadRequest)
	}
}
