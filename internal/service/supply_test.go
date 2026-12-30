package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
	"testing"
)

func TestSupplyReservesAndVoluntaryRepeat(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow", "route")
	for i := 0; i < 4; i++ {
		tr.do(StudyCommand{Action: "open", Lesson: "flow"})
		a := tr.answer(true)
		require.Equal(t, []string{"A", "C", "D", "E"}[i], a.Question.ID)
	}
	tr.advance(1)
	// Keep the next review in the future. Practice cannot consume its last two new variants.
	p, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	p.Data.Reviews = map[string]model.Review{"flow": {Due: "2027-01-01", Last: "A"}}
	p.Revision++
	require.NoError(t, tr.repo.SaveStudy(t.Context(), p))
	v := tr.do(StudyCommand{})
	require.Len(t, v.Daily.Proposed, 1)
	require.Len(t, v.Daily.Gaps, 1)
	gap := v.Daily.Gaps[0]
	require.Equal(t, "flow", gap.Target)
	require.Equal(t, 2, gap.Reserved)
	require.True(t, gap.CanRepeat)
	v = tr.do(StudyCommand{Action: "dailyRepeat", Lesson: "flow"})
	require.True(t, v.Open.Repeat)
	a := tr.answer(true)
	require.Equal(t, "C", a.Question.ID)
	require.Equal(t, "2027-01-01", tr.state.Reviews["flow"].Due)
}

func TestSupplyFamilyAndRefresh(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("route", "flow")
	v := tr.do(StudyCommand{Action: "dailyStart"})
	id := v.Daily.Session.ID
	current := v.Daily.Session.Items[0]
	tr.reject(StudyCommand{Action: "diagnose", Lesson: current.Target})
	q := tr.do(StudyCommand{Action: "dailyOpen", Attempt: id, Item: current.Key}).Open
	tr.learn("tree")
	v = tr.do(StudyCommand{Action: "dailyRefresh", Attempt: id})
	require.Equal(t, q.ID, v.Open.ID)
	require.Len(t, v.Daily.Session.Items, 3)
	require.Equal(t, q.ID, v.Daily.Session.Items[0].Attempt)
	p, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	l := findLesson(&p.Data, "flow")
	l.Questions[2].Family = "joint"
	l.Questions[3].Family = "joint"
	p.History = []model.StudyAnswer{{Lesson: "flow", Question: l.Questions[2]}}
	a, repeat, ok := dailyChoice(&p, l, model.DailyItem{Kind: "extra"}, "2026-12-31")
	require.True(t, ok)
	require.False(t, repeat)
	require.Equal(t, "E", a.ID)
	require.NotEqual(t, analyst.QuestionKey(l.Questions[2]), analyst.QuestionKey(a))
}
