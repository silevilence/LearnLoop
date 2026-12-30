package service

import (
	"context"
	"reflect"
	"testing"
	"time"

	"learnloop/internal/model"
)

func TestStudyNextDayReplay(t *testing.T) {
	for _, tc := range []struct {
		name   string
		choice int
		streak int
		due    string
	}{
		{"wrong after correction", 3, 0, "2027-01-02"},
		{"independent pass", 2, 1, "2027-01-04"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := newTrial(t)
			tr.day = time.Date(2026, 12, 31, 23, 59, 59, 0, time.Local)
			ctx := context.Background()
			tr.do(StudyCommand{Action: "open", Lesson: "flow"})
			a := tr.submit(3)
			tr.do(StudyCommand{Action: "note", Attempt: a.ID, Note: "只看了出口"})
			tr.do(StudyCommand{Action: "correct", Attempt: a.ID})
			b := tr.submit(2)
			before := tr.do(StudyCommand{})
			if a.Correct || a.Question.ID != "A" || !b.Correct || b.Question.ID != "B" || b.OriginalID != a.ID || before.Reviews["flow"].Due != "2027-01-01" {
				t.Fatal("correction lost the initial mistake or changed its due date")
			}
			tr.reject(StudyCommand{Action: "review", Lesson: "flow"})
			tr.day = tr.day.Add(time.Second)
			items, err := tr.s.Today(ctx)
			if err != nil || len(items) != 1 || items[0].Mode != "review" || items[0].Lesson != "flow" || items[0].Count != 1 {
				t.Fatalf("expected one review at midnight: %+v, %v", items, err)
			}
			q := tr.do(StudyCommand{Action: "review", Lesson: items[0].Lesson}).Open
			if q == nil || q.Repeat || q.Hint != "" || q.Mode != "review" {
				t.Fatal("expected a fresh unassisted review")
			}
			c := tr.submit(tc.choice)
			after := tr.do(StudyCommand{})
			if c.Question.ID != "C" || c.Hinted || c.Date != "2027-01-01" || c.Correct != (tc.streak == 1) {
				t.Fatalf("unexpected review: %+v", c)
			}
			if len(after.History) != 3 || !reflect.DeepEqual(after.History[1:], before.History) || after.Notes[a.ID] != "只看了出口" {
				t.Fatal("review changed a prior answer or note")
			}
			if r := after.Reviews["flow"]; r.Due != tc.due || r.Streak != tc.streak {
				t.Fatalf("wrong follow-up: %+v", r)
			}
		})
	}
}

func TestStudyDueGroupsBudget(t *testing.T) {
	tr := newTrial(t)
	for _, sample := range []struct {
		lesson string
		wrong  int
	}{
		{"flow", 3}, {"route", 1}, {"tree", 0}, {"dfd", 0}, {"db", 2}, {"design", 0},
	} {
		tr.do(StudyCommand{Action: "read", Lesson: sample.lesson})
		tr.do(StudyCommand{Action: "open", Lesson: sample.lesson})
		if tr.submit(sample.wrong).Correct {
			t.Fatalf("need a mistake for %s", sample.lesson)
		}
	}
	tr.do(StudyCommand{Action: "setGoal", Goal: &model.Goal{Minutes: 20, Priority: "dfd", Weekdays: []int{2}}})
	tr.advance(1)
	items, err := tr.s.Today(context.Background())
	if err != nil || len(items) != 1 || items[0].Count != 6 || items[0].Lesson != "dfd" || items[0].Mode != "review" {
		t.Fatalf("wrong dashboard priority: %+v, %v", items, err)
	}
	a := tr.state.Agenda
	if a == nil || len(a.Steps) != 4 || a.Planned != 20 || a.Spent != 0 || a.Deferred != 3 || a.ExtraMinutes != 25 || a.Steps[0].Lesson != "dfd" {
		t.Fatalf("expected four reviews with two reviews and a case deferred: %+v", a)
	}
	for _, step := range a.Steps {
		if step.Kind != "review" || step.Minutes != 5 {
			t.Fatalf("unexpected step: %+v", step)
		}
	}
}
