package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"learnloop/internal/config"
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

func uploadPractice(t *testing.T, h http.Handler, url, name, contents string, fields map[string]string, want int) practiceFileResponse {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := form.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, contents); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", url, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != want {
		t.Fatalf("upload %s: %d %s", name, w.Code, w.Body.String())
	}
	var stored practiceFileResponse
	if want == http.StatusCreated {
		var result learningResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		decodeData(t, result, &stored)
		if stored.ID == "" || strings.Contains(w.Body.String(), "storagePath") {
			t.Fatalf("file metadata: %s", w.Body.String())
		}
	}
	return stored
}

func TestStudyWithOfflineDocuments(t *testing.T) {
	cfg := config.Default()
	cfg.Storage.UploadDir = t.TempDir()
	h, url := studyAPIConfig(t, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	task := strings.TrimSuffix(url, "/study")
	requestLearning(t, h, "POST", url, map[string]string{"action": "enroll", "course": "analyst"})
	book := getID(t, requestLearning(t, h, "POST", task+"/materials", map[string]any{"type": "book", "title": "图论", "links": []any{}}))
	note := getID(t, requestLearning(t, h, "POST", "/api/v1/materials/"+book+"/notes", map[string]string{"title": "例题", "content": "先看每条路的容量"}))
	input := oldPracticeInput("线下样题")
	input.Associations = []service.PracticeAssociationInput{{ResourceType: "material", ResourceID: book}, {ResourceType: "note", ResourceID: note}}
	id := getID(t, requestLearning(t, h, "POST", task+"/practices", input))
	base := "/api/v1/practices/" + id
	input.Title = "线下样题 · 修订"
	input.Associations = append(input.Associations, input.Associations[0])
	var v service.PracticeView
	decodeData(t, requestLearning(t, h, "PATCH", base, input), &v)
	if v.Title != input.Title || len(v.Associations) != 2 {
		t.Fatalf("update did not keep associations: %+v", v)
	}
	var list []service.PracticeView
	decodeData(t, requestLearning(t, h, "GET", task+"/practices", nil), &list)
	if len(list) != 1 || list[0].ID != id {
		t.Fatal("old practice missing")
	}

	files := base + "/files"
	fields := map[string]string{"kind": "document", "role": "question"}
	const pdf = "%PDF-1.4\n% Local transfer fixture\n%%EOF"
	doc := uploadPractice(t, h, files, "讲义.PDF", pdf, fields, 201)
	if doc.ContentType != "application/pdf" || doc.Role != "question" {
		t.Fatalf("PDF metadata: %+v", doc)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", doc.URL, nil))
	if w.Code != 200 || w.Body.String() != pdf || w.Header().Get("Content-Type") != "application/pdf" {
		t.Fatal("could not read back original PDF")
	}
	var relabeled practiceFileResponse
	decodeData(t, requestLearning(t, h, "PATCH", doc.URL, map[string]string{"role": "answer"}), &relabeled)
	if relabeled.Role != "answer" {
		t.Fatal("PDF role was not saved")
	}
	for _, name := range []string{"图片.png", "讲义.docx", "讲义.verylongextension"} {
		uploadPractice(t, h, files, name, "wrong format", fields, 400)
	}
	uploadPractice(t, h, files, "练习.pdf", pdf, map[string]string{"kind": "document", "role": "unknown"}, 400)
	uploadPractice(t, h, files, "练习.pdf", pdf, map[string]string{"kind": "invalid"}, 400)
	practiceStatus(t, h, "PATCH", doc.URL, map[string]string{"role": "unknown"}, 400)
	practiceStatus(t, h, "POST", files, nil, 400)

	var start service.StartedPractice
	decodeData(t, requestLearning(t, h, "POST", base+"/start", nil), &start)
	instance := start.Instance.ID
	if instance == "" || start.Instance.TimerStatus != "running" || start.Question != nil {
		t.Fatalf("start: %+v", start)
	}
	timer := "/api/v1/practice-instances/" + instance
	for _, step := range []struct{ action, status string }{{"pause", "paused"}, {"resume", "running"}, {"end", "ended"}} {
		var state model.PracticeInstance
		decodeData(t, requestLearning(t, h, "POST", timer+"/"+step.action, nil), &state)
		if state.TimerStatus != step.status {
			t.Fatalf("%s: %+v", step.action, state)
		}
	}
	for _, op := range []string{"/pause", "/resume"} {
		practiceStatus(t, h, "POST", timer+op, nil, 400)
	}
	fields = map[string]string{"kind": "result_image", "instanceId": instance}
	uploadPractice(t, h, files, "result.txt", "text", fields, 400)
	uploadPractice(t, h, files, "result.jpg", "text", map[string]string{"kind": "result_image", "instanceId": "missing"}, 400)
	for extension, mime := range map[string]string{"JPG": "image/jpeg", "png": "image/png", "gif": "image/gif", "webp": "image/webp"} {
		img := uploadPractice(t, h, files, "答题."+extension, "mime-test", fields, 201)
		if img.ContentType != mime || img.InstanceID != instance {
			t.Fatalf("result image: %+v", img)
		}
		var images []practiceFileResponse
		decodeData(t, requestLearning(t, h, "GET", files+"?instanceId="+instance, nil), &images)
		if len(images) != 1 || images[0].ID != img.ID {
			t.Fatal("result image and PDF mixed")
		}
		practiceStatus(t, h, "PATCH", img.URL, map[string]string{"role": "answer"}, 400)
		requestLearning(t, h, "DELETE", img.URL, nil)
		practiceStatus(t, h, "GET", img.URL, nil, 404)
	}
	var docs []practiceFileResponse
	decodeData(t, requestLearning(t, h, "GET", files, nil), &docs)
	if len(docs) != 1 || docs[0].ID != doc.ID || docs[0].Role != "answer" {
		t.Fatalf("documents: %+v", docs)
	}

	part := base + "/instances/" + instance
	var result model.PracticeInstance
	decodeData(t, requestLearning(t, h, "POST", part+"/offline-submissions", map[string]any{"note": " 重新画图 ", "passed": false}), &result)
	if result.Status != "completed" || result.CompletionNote != "重新画图" || result.Passed == nil || *result.Passed {
		t.Fatalf("offline result: %+v", result)
	}
	practiceStatus(t, h, "POST", part+"/offline-submissions", map[string]any{}, 400)
	extra := getID(t, requestLearning(t, h, "POST", part+"/reschedule-tomorrow", nil))
	if again := getID(t, requestLearning(t, h, "POST", part+"/reschedule-tomorrow", nil)); extra != again {
		t.Fatal("duplicate reschedule")
	}
	ignored := "/api/v1/practice-instances/" + extra + "/ignore"
	requestLearning(t, h, "POST", ignored, nil)
	practiceStatus(t, h, "POST", ignored, nil, 400)
	requestLearning(t, h, "POST", base+"/frequency", map[string]any{"frequency": map[string]string{"kind": "daily"}, "note": "考前每天练"})
	var after service.PracticeView
	decodeData(t, requestLearning(t, h, "GET", base, nil), &after)
	if after.ReviewStep != 1 || after.Frequency.Kind != "ebbinghaus" || after.PendingFrequency == nil || after.PendingFrequency.Kind != "daily" {
		t.Fatalf("frequency applied too early: %+v", after)
	}
	var history struct {
		Instances        []model.PracticeInstance
		FrequencyChanges []model.PracticeFrequencyChange
	}
	decodeData(t, requestLearning(t, h, "GET", base+"/history", nil), &history)
	if len(history.Instances) != 2 || len(history.FrequencyChanges) != 1 || history.FrequencyChanges[0].Note != "考前每天练" {
		t.Fatalf("history: %+v", history)
	}
	requestLearning(t, h, "DELETE", base, nil)
	practiceStatus(t, h, "GET", base, nil, 404)
	entries, err := os.ReadDir(cfg.Storage.UploadDir)
	if err != nil || len(entries) > 0 {
		t.Fatalf("temporary upload area %v: %v", entries, err)
	}
	var state service.StudyView
	decodeData(t, requestLearning(t, h, "GET", url, nil), &state)
	if state.Course != "analyst" || len(state.Lessons) == 0 {
		t.Fatal("practice deletion removed course")
	}
}

func TestStudyInvalidLegacyPracticeRequests(t *testing.T) {
	h, url := studyAPI(t)
	task := strings.TrimSuffix(url, "/study")
	requestLearning(t, h, "POST", url, map[string]string{"action": "enroll", "course": "analyst"})
	input := oldPracticeInput("复习")
	id := getID(t, requestLearning(t, h, "POST", task+"/practices", input))
	base := "/api/v1/practices/" + id
	for _, tc := range []struct {
		method, url string
		payload     any
		status      int
	}{
		{"GET", "/api/v1/tasks/missing/practices", nil, 404},
		{"GET", "/api/v1/practices/missing/history", nil, 404},
		{"DELETE", "/api/v1/practices/missing", nil, 404},
		{"POST", "/api/v1/practice-instances/missing/end", nil, 404},
		{"DELETE", "/api/v1/practice-files/missing", nil, 404},
		{"POST", base + "/start", "invalid", 400},
		{"POST", base + "/start", map[string]string{"instanceId": "missing"}, 404},
		{"PATCH", base, map[string]string{"title": ""}, 400},
		{"POST", base + "/frequency", map[string]any{"frequency": map[string]string{"kind": "daily"}}, 400},
		{"POST", base + "/frequency", map[string]any{"frequency": map[string]string{"kind": "invalid"}, "note": "调整"}, 400},
		{"POST", task + "/practices", map[string]any{"title": ""}, 400},
		{"POST", task + "/practices", "invalid", 400},
	} {
		practiceStatus(t, h, tc.method, tc.url, tc.payload, tc.status)
	}
	var state service.StudyView
	decodeData(t, requestLearning(t, h, "GET", url, nil), &state)
	if state.Revision != 1 || len(state.History) != 0 {
		t.Fatal("invalid practice action changed study")
	}
}
