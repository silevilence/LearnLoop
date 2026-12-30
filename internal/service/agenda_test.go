package service

import (
	"context"
	"testing"

	"learnloop/internal/model"
)

func TestStudySchedule(t *testing.T) {
	tr := newTrial(t)
	g := &model.Goal{Weekdays: []int{2}, Minutes: 20, Priority: "route", ExamDate: "2027-03-01"}
	tr.do(StudyCommand{Action: "setGoal", Goal: g})
	if !tr.state.Agenda.Rest {
		t.Fatal("Monday was not chosen")
	}
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.submit(3)
	tr.advance(1)
	schedule := tr.state.Agenda
	if len(schedule.Steps) != 3 || schedule.Deferred == 0 || schedule.Planned != 20 || schedule.Steps[0].Kind != "review" || schedule.Steps[0].Minutes != 5 || schedule.Steps[1].Lesson != "route" || schedule.Steps[1].Minutes != 10 || schedule.Steps[2].Kind != "practice" {
		t.Fatalf("wrong plan %+v", schedule)
	}
	tr.do(StudyCommand{Action: "review", Lesson: "flow"})
	tr.submit(2)
	if tr.state.Agenda.Spent != 5 || tr.state.Agenda.Planned != 15 {
		t.Fatal("review budget reset")
	}
	g.Priority = "case"
	tr.do(StudyCommand{Action: "setGoal", Goal: g})
	if tr.state.Agenda.Steps[0].Kind != "case" {
		t.Fatal("cannot reprioritize")
	}
	items, err := tr.s.Today(context.Background())
	if err != nil || len(items) != 1 || items[0].Mode != "case" {
		t.Fatal("dashboard ignored plan")
	}
	tr.advance(1)
	if items, err = tr.s.Today(context.Background()); err != nil || len(items) != 0 {
		t.Fatal("rest day still scheduled")
	}
	g.Minutes = -1
	tr.reject(StudyCommand{Action: "setGoal", Goal: g})
	tr.reject(StudyCommand{Action: "setGoal", Goal: &model.Goal{Weekdays: []int{7}, Minutes: 20}})
	tr.reject(StudyCommand{Action: "setGoal", Goal: &model.Goal{Weekdays: []int{1}, Minutes: 20, ExamDate: "2026-02-30"}})
}
func TestStudyDiagnostic(t *testing.T) {
	tr := newTrial(t)
	tr.reject(StudyCommand{Action: "skip", Lesson: "flow"})
	tr.do(StudyCommand{Action: "diagnose", Lesson: "flow"})
	a := tr.submit(2)
	if !a.Diagnostic || a.Mode != "first" {
		t.Fatal("not an independent diagnostic")
	}
	tr.do(StudyCommand{Action: "skip", Lesson: "flow"})
	if p := tr.state.Progress["flow"]; !p.Skipped || p.Read {
		t.Fatal("skip counts as reading")
	}
	tr.do(StudyCommand{Action: "diagnose", Lesson: "route"})
	tr.do(StudyCommand{Action: "hint", Attempt: tr.state.Open.ID})
	tr.submit(0)
	tr.reject(StudyCommand{Action: "skip", Lesson: "route"})
}

func TestStudyTimers(t *testing.T) {
	tr := newTrial(t)
	ctx := context.Background()
	w := tr.do(StudyCommand{Action: "startWriting", Kind: "essay", Minutes: 20}).Writings[0]
	timers, err := tr.s.Timers(ctx)
	if err != nil || len(timers) != 1 || timers[0].Writing != w.ID || timers[0].Deadline != w.Deadline {
		t.Fatal("cannot return to essay", err)
	}
	tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"正文"}})
	timers, err = tr.s.Timers(ctx)
	if err != nil || len(timers) != 0 {
		t.Fatal("finished timer shown")
	}
	tr.do(StudyCommand{Action: "startExam", Minutes: 60})
	timers, err = tr.s.Timers(ctx)
	if err != nil || len(timers) != 1 || timers[0].Writing != "" {
		t.Fatal("no exam timer")
	}
	tr.advance(1)
	timers, err = tr.s.Timers(ctx)
	if err != nil || len(timers) != 0 {
		t.Fatal("expired timer shown")
	}
}
