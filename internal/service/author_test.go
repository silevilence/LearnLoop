package service

import (
	"context"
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
	tr.reject(StudyCommand{Action: "publish", Draft: draft})
	draft = authorSample()
	view := tr.do(StudyCommand{Action: "publish", Draft: draft})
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
		tr.reject(StudyCommand{Action: "publish", Draft: d})
	}
}
