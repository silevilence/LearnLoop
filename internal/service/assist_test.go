package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnloop/internal/config"
)

func TestStudyAssist(t *testing.T) {
	tr := newTrial(t)
	ctx := context.Background()
	req := AssistInput{Text: "选定的笔记摘录", Source: "配送手册 · 路程", Target: "lesson"}
	if _, err := tr.s.Assist(ctx, tr.task, req); err == nil {
		t.Fatal("provider required")
	}
	draft := authorSample()
	draft.Source = "不可信的来源"
	draft.Template = ""
	draft.Link = "javascript:invalid"
	var bad bool
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		if r.Header.Get("Authorization") != "Bearer local-test" || !strings.Contains(string(raw), req.Text) || strings.Contains(string(raw), "网络与最大流量") {
			t.Error("wrong payload")
		}
		body, err := json.Marshal(draft)
		if err != nil {
			t.Error(err)
			return
		}
		if bad {
			body = []byte("invalid")
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": string(body)}}}}); err != nil {
			t.Error(err)
		}
	}))
	defer provider.Close()
	tr.s.ConfigureAI(config.AIConfig{Endpoint: provider.URL, Model: "demo", Token: "local-test"})
	version := tr.state.Revision
	result, err := tr.s.Assist(ctx, tr.task, req)
	if err != nil || !strings.Contains(result.Source, req.Source) || result.Link != "" || len(result.Questions) < 2 {
		t.Fatal("invalid assistant draft", err)
	}
	if tr.do(StudyCommand{}).Revision != version {
		t.Fatal("generation published data")
	}
	tr.reject(StudyCommand{Action: "publish", Draft: &result})
	tr.do(StudyCommand{Action: "publish", Draft: &result, Confirmed: true})
	bad = true
	if _, err := tr.s.Assist(ctx, tr.task, req); err == nil || strings.Contains(err.Error(), "local-test") {
		t.Fatal("unhandled provider error")
	}
}
