package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

func TestPublishedReviewRotation(t *testing.T) {
	lessons, err := analyst.PublishedLessons()
	require.NoError(t, err)
	require.Len(t, lessons, 115)
	for _, l := range lessons {
		t.Run(l.ID, func(t *testing.T) {
			now := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
			p := model.StudyPlan{Data: model.StudyData{Program: &model.Program{Active: true, Edition: analyst.Edition}, Lessons: []course.Lesson{l}}}
			save := func(q course.Question, mode string) {
				a := model.StudyAnswer{Lesson: l.ID, Question: q, Date: now.Format(time.DateOnly), Mode: mode, Correct: true}
				updateReview(&p.Data, a, now)
				p.History = append([]model.StudyAnswer{a}, p.History...)
			}
			save(l.Questions[0], "first")
			_, repeat, ok := pickPractice(&p, &l, "extra", now.Format(time.DateOnly))
			require.True(t, ok && !repeat, "no extra practice")
			for i := 0; i < 6; i++ {
				r := p.Data.Reviews[l.ID]
				require.False(t, r.NeedsVariant)
				due, e := time.Parse(time.DateOnly, r.Due)
				require.NoError(t, e)
				now = due
				q, repeat, ok := reviewQuestion(&p, &l)
				require.True(t, ok)
				require.Equal(t, i == 5, repeat)
				require.NotEqual(t, r.Last, q.ID)
				save(q, "review")
			}
		})
	}
}

func TestBlankMockKeepsRecall(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("k1-1")
	tr.do(StudyCommand{Action: "open", Lesson: "k1-1"})
	tr.answer(true)
	before := tr.state.Reviews["k1-1"]
	v := tr.essayStage("strict", "A")
	tr.tick(120)
	out := tr.do(StudyCommand{Action: "planMock", Attempt: v.ID, Confirmed: true})
	require.Equal(t, before, out.Reviews["k1-1"])
	require.Len(t, out.History, 1)
	require.NotEmpty(t, out.Simulation.Report.Losses)
}

func TestForecastExcludesFamiliarSitting(t *testing.T) {
	p := &model.Program{Runs: []model.Sitting{{Sheet: model.PaperSet{Code: "A"}, Seen: true, Essay: model.MockDraft{Picks: []int{2}}}}}
	require.Len(t, mockBlocks(p), 4)
	p.Runs[0].Seen = false
	require.Len(t, mockBlocks(p), 2)
}

func TestTodayFollowsDiagnosticAgenda(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.do(StudyCommand{Action: "diagnose", Lesson: "dfd"})
	tr.answer(true)
	g := &model.Goal{Minutes: 20, Weekdays: []int{1, 2}, Priority: "case"}
	a := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Agenda
	require.Equal(t, "case:C1-a:1", a.Steps[0].Item)
	items, err := tr.s.Today(t.Context())
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, a.Steps[0].Lesson, items[0].Lesson)
	require.Equal(t, a.Steps[0].Item, items[0].Item)
	require.Equal(t, a.Steps[0].Name, items[0].Name)
}

func TestDailyHidesMixedModel(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow", "route", "tree")
	v := tr.do(StudyCommand{Action: "mixed"})
	require.NotEmpty(t, v.Daily.Proposed)
	first := v.Daily.Proposed[0]
	require.Equal(t, v.Open.ID, first.Attempt)
	require.Equal(t, "图论混合练习", first.Title)
	require.Equal(t, "mixed", first.Target)
	require.Equal(t, "mixed", first.Key)
	set := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	require.Equal(t, first, set.Items[0])
	tr.answer(true)
	require.True(t, tr.state.Daily.Session.Items[0].Done)
}
func TestCasePartsUnlockEssay(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("dfd", "db", "k3-4", "k12-4")
	g := &model.Goal{Minutes: 90, Weekdays: []int{1, 2}, Priority: "case"}
	tr.do(StudyCommand{Action: "setGoal", Goal: g})
	for _, part := range []string{"1", "2", "3"} {
		require.False(t, tr.state.Path.lookup("C1-a").Done)
		w := tr.do(StudyCommand{Action: "openStep", Item: "case:C1-a:" + part}).Writings[0]
		tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"说明出处并分析影响"}})
	}
	require.True(t, tr.state.Path.lookup("C1-a").Done)
	for _, n := range tr.state.Daily.Subjects {
		if n.Topic == "E2-a" && n.Kind == "outline" {
			return
		}
	}
	t.Fatal("全部单问交齐后没有论文提纲")
}
