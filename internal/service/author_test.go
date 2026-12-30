package service

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"learnloop/internal/course"
)

func authorSample() *course.Draft {
	zero, one := 0, 1
	return &course.Draft{Title: "城市配送员入职", Goal: "选择合适的配送方式", Body: "先检查送达要求，再选择路线。", Source: "入职手册第 2 节", Image: "https://example.org/map.png", Alt: "城市路网", Link: "https://example.org/info", Template: "route", Questions: []course.DraftQuestion{
		{Prompt: "客户要求最少里程，应优先比较什么？", Options: []string{"总里程", "途经路口数"}, Answer: &zero, Hint: "量纲是什么？", Explanation: "各段长度相加。", Location: "lab"},
		{Prompt: "每公里费用相同，要减少支出应怎么做？", Options: []string{"优先少过路口", "选择总路程短的路线"}, Answer: &one, Hint: "看计费方式。", Explanation: "费用与里程成正比。", Location: "body"},
	}}
}
func TestStudyCustomLesson(t *testing.T) {
	tr := newTrial(t)
	tr.task = "delivery"
	tr.createTask(tr.task)
	tr.do(StudyCommand{})
	draft := authorSample()
	draft.Link = "javascript:invalid"
	tr.reject(StudyCommand{Action: "publish", Confirmed: true, Draft: draft})
	draft = authorSample()
	view := tr.do(StudyCommand{Action: "publish", Confirmed: true, Draft: draft})
	if view.Course != "personal" || len(view.Lessons) != 1 || view.Lessons[0].Warmup.ID == "" || len(view.Lessons[0].Questions) != 0 {
		t.Fatal("unexpected public lesson")
	}
	l := view.Lessons[0]
	tr.do(StudyCommand{Action: "read", Lesson: l.ID})
	tr.do(StudyCommand{Action: "open", Lesson: l.ID})
	a := tr.submit(1)
	if a.Correct || a.Question.Source != draft.Source || a.Question.Location != "lab" {
		t.Fatal("invalid source or location")
	}
	tr.advance(1)
	tr.do(StudyCommand{Action: "review", Lesson: l.ID})
	if b := tr.submit(1); !b.Correct || b.Question.ID == a.Question.ID || tr.state.Reviews[l.ID].Streak != 1 {
		t.Fatal("variant not scheduled")
	}
	other, err := tr.s.Workspace(context.Background(), "study", StudyCommand{})
	if err != nil || len(other.Lessons) != len(course.Analyst()) {
		t.Fatal("changed builtins")
	}
}
func TestStudyValidateCustom(t *testing.T) {
	tr := newTrial(t)
	for _, invalid := range []func(*course.Draft){
		func(d *course.Draft) { d.Image = "file:///tmp/img" },
		func(d *course.Draft) { d.Template = "unknown" },
		func(d *course.Draft) { d.Title = " " },
		func(d *course.Draft) { d.Questions[0].Answer = nil },
		func(d *course.Draft) { d.Questions[1].Prompt = d.Questions[0].Prompt },
		func(d *course.Draft) { d.Questions[0].Options = []string{"a", " a "} },
		func(d *course.Draft) { d.Template = "" },
	} {
		d := authorSample()
		invalid(d)
		tr.reject(StudyCommand{Action: "publish", Confirmed: true, Draft: d})
	}
}

func TestStudyBankPreviewAndApply(t *testing.T) {
	tr := newTrial(t)
	draft := authorSample()
	item := draft.Questions[1]
	item.Source = "作者第一次校对"
	draft.Questions = draft.Questions[:1]
	view := tr.do(StudyCommand{Action: "publish", Confirmed: true, Draft: draft})
	lesson := view.Current
	tr.do(StudyCommand{Action: "open", Lesson: lesson})
	a := tr.submit(1)
	if !tr.state.Reviews[lesson].NeedsVariant {
		t.Fatal("single question group not blocked")
	}
	tr.advance(1)
	invalid := item
	invalid.Answer = nil
	missing := item
	missing.Location = "image"
	missing.Prompt = "无插图"
	batch := []BankInput{
		{Lesson: lesson, DraftQuestion: invalid},
		{Lesson: lesson, DraftQuestion: item},
		{Lesson: lesson, DraftQuestion: item},
		{Lesson: "unknown", DraftQuestion: item},
		{Lesson: "flow", DraftQuestion: missing},
	}
	version := tr.state.Revision
	preview := tr.do(StudyCommand{Action: "previewBank", Bank: batch}).Preview
	if len(preview) != 5 || preview[0].Problem == "" || preview[1].Problem != "" || preview[2].Problem == "" || preview[3].Problem == "" || preview[4].Problem == "" {
		t.Fatalf("bad preview %+v", preview)
	}
	if v := tr.do(StudyCommand{}); v.Revision != version || !v.Reviews[lesson].NeedsVariant {
		t.Fatal("preview modified state")
	}
	v := tr.do(StudyCommand{Action: "importBank", Bank: batch})
	if v.Reviews[lesson].NeedsVariant || v.History[0].Version != 1 || v.History[0].ID != a.ID {
		t.Fatal("bad migration")
	}
	tr.reject(StudyCommand{Action: "importBank", Bank: batch})
	tr.do(StudyCommand{Action: "review", Lesson: lesson})
	b := tr.submit(1)
	if b.Question.Prompt != item.Prompt || !b.Correct || b.Version != 2 {
		t.Fatal("imported question not available")
	}
}

func TestStudyHintCannotRecycle(t *testing.T) {
	tr := newTrial(t)
	lesson := tr.do(StudyCommand{Action: "publish", Draft: authorSample(), Confirmed: true}).Current
	tr.do(StudyCommand{Action: "open", Lesson: lesson})
	tr.submit(1)
	tr.advance(1)
	q := tr.do(StudyCommand{Action: "review", Lesson: lesson}).Open
	tr.do(StudyCommand{Action: "hint", Attempt: q.ID})
	tr.submit(1)
	if !tr.state.Reviews[lesson].NeedsVariant {
		t.Error("hinted question can be repeated as independent")
	}
	tr.reject(StudyCommand{Action: "review", Lesson: lesson})
}

func TestStudyExampleBank(t *testing.T) {
	raw, err := os.ReadFile("../../docs/examples/analyst-flow.json")
	if err != nil {
		t.Fatal(err)
	}
	var bank []BankInput
	if err := json.Unmarshal(raw, &bank); err != nil {
		t.Fatal(err)
	}
	tr := newTrial(t)
	preview := tr.do(StudyCommand{Action: "previewBank", Bank: bank})
	if len(preview.Preview) != 3 || preview.Revision != 1 {
		t.Fatalf("preview should have three rows without saving: %+v", preview.Preview)
	}
	for _, row := range preview.Preview {
		if row.Problem != "" {
			t.Fatalf("%s: %s", row.Source, row.Problem)
		}
	}
	tr.do(StudyCommand{Action: "importBank", Bank: bank})
	second := tr.do(StudyCommand{Action: "previewBank", Bank: bank})
	for _, row := range second.Preview {
		if row.Problem == "" {
			t.Fatalf("duplicate %s would be added twice", row.Source)
		}
	}
}
