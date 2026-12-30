package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"learnloop/internal/model"
)

func TestStudySharesCheckInWithLegacyPractice(t *testing.T) {
	for _, oldFirst := range []bool{false, true} {
		testName := "course first"
		if oldFirst {
			testName = "table first"
		}
		t.Run(testName, func(t *testing.T) {
			ctx := context.Background()
			tr := newTrial(t)
			legacy := NewPracticeService(tr.repo, t.TempDir())
			legacy.now = func() time.Time { return tr.day }
			input := SavePracticeInput{Title: "复习图论", Type: model.PracticeTypeTable,
				Frequency:   PracticeFrequency{Kind: model.FrequencyEbbinghaus, EbbinghausIntervals: []int{1, 3}},
				PassingMode: model.PassingCorrectCount, PassingValue: 1,
				Table: PracticeTable{Mode: "random", RandomCount: 1, Cells: [][]TableCell{{{State: "practice", Value: "capacity"}, {State: "practice", Value: "flow"}, {State: "empty"}}}},
			}
			practice, err := legacy.Create(ctx, tr.task, input)
			if err != nil {
				t.Fatal(err)
			}
			course := func() {
				tr.do(StudyCommand{Action: "open", Lesson: "flow"})
				tr.submit(3)
			}
			if !oldFirst {
				course()
			}
			first, err := legacy.Start(ctx, practice.ID, "")
			if err != nil {
				t.Fatal(err)
			}
			selected := questionIDs(*first.Question)
			if len(selected) != 1 {
				t.Fatalf("random question: %v", selected)
			}
			tr.day = tr.day.Add(7 * time.Second)
			paused, err := legacy.Pause(ctx, first.Instance.ID)
			if err != nil || paused.ActiveSeconds != 7 {
				t.Fatalf("pause %v: %v", paused.ActiveSeconds, err)
			}
			tr.day = tr.day.Add(time.Minute)
			if _, err := legacy.Resume(ctx, first.Instance.ID); err != nil {
				t.Fatal(err)
			}
			again, err := legacy.Start(ctx, practice.ID, first.Instance.ID)
			if err != nil {
				t.Fatal(err)
			}
			if ids := questionIDs(*again.Question); len(ids) != 1 || ids[0] != selected[0] {
				t.Fatalf("resuming changed cells %v -> %v", selected, ids)
			}
			tr.day = tr.day.Add(5 * time.Second)
			answers := []TableAnswer{{CellID: "0:0", Value: "CAPACITY"}, {CellID: "0:1", Value: " Flow "}}
			submit, err := legacy.SubmitTable(ctx, practice.ID, first.Instance.ID, answers)
			if err != nil || submit.Instance.ActiveSeconds != 12 || submit.Instance.Passed == nil || !*submit.Instance.Passed {
				t.Fatalf("table result %+v: %v", submit, err)
			}
			if oldFirst {
				course()
			}
			entries, err := tr.repo.ListCheckInsForDate(ctx, tr.state.Today)
			if err != nil || len(entries) != 1 || entries[0].TaskID != tr.task {
				t.Fatalf("check-ins %+v: %v", entries, err)
			}
			if tr.state.Reviews["flow"].Due != "2026-12-29" {
				t.Fatal("practice completion changed review")
			}
			pending, err := legacy.ChangeFrequency(ctx, practice.ID, PracticeFrequency{Kind: model.FrequencyDaily}, "考前加强")
			if err != nil || pending.PendingFrequency == nil || pending.Frequency.Kind != "ebbinghaus" {
				t.Fatalf("pending %+v: %v", pending, err)
			}
			tr.advance(1)
			applied, err := legacy.Get(ctx, practice.ID)
			if err != nil || applied.PendingFrequency != nil || applied.Frequency.Kind != "daily" {
				t.Fatalf("activation %+v: %v", applied, err)
			}
			today, err := tr.s.Today(ctx)
			if err != nil || len(today) != 1 || today[0].Mode != "review" || today[0].Count != 1 {
				t.Fatalf("course %+v: %v", today, err)
			}
		})
	}
}

func TestStudyLegacyScheduleBoundaries(t *testing.T) {
	day := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		f   PracticeFrequency
		due bool
	}{
		{PracticeFrequency{Kind: "weekly"}, true},
		{PracticeFrequency{Kind: "weekly", Weekdays: []int{2, 3}}, false},
		{PracticeFrequency{Kind: "weekly", Weekdays: []int{0, 1}}, true},
		{PracticeFrequency{Kind: "monthly"}, false},
		{PracticeFrequency{Kind: "monthly", MonthDays: []int{12, 28}}, true},
		{PracticeFrequency{Kind: "cron", Cron: "0 9 1,28 12 1-5"}, true},
		{PracticeFrequency{Kind: "cron", Cron: "0 9 2/2 * */1"}, true},
		{PracticeFrequency{Kind: "cron", Cron: "0 9 */2 * *"}, false},
	} {
		if err := validateFrequency(tc.f); err != nil {
			t.Fatal(err)
		}
		if schedulesOn(tc.f, day) != tc.due {
			t.Errorf("schedule %+v expected %v", tc.f, tc.due)
		}
	}
	for _, v := range []PracticeFrequency{
		{Kind: "weekly", Weekdays: []int{7}},
		{Kind: "monthly", MonthDays: []int{32}},
		{Kind: "cron", Cron: "* *"},
		{Kind: "ebbinghaus", EbbinghausIntervals: []int{0}},
		{Kind: "other"},
	} {
		if !errors.Is(validateFrequency(v), ErrInvalidInput) {
			t.Errorf("accepted invalid schedule %+v", v)
		}
	}
}
