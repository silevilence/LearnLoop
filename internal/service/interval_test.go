package service

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestProgramRecallThroughDay85(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	v := tr.learn("flow")
	require.Empty(t, v.Reviews["flow"].Due)
	require.Equal(t, "first", v.Daily.Proposed[0].Kind)
	start := tr.day
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.answer(true)
	last := 0
	for i, n := range []int{1, 4, 11, 25, 55, 85} {
		r := tr.state.Reviews["flow"]
		require.Equal(t, start.AddDate(0, 0, n).Format(time.DateOnly), r.Due)
		require.Equal(t, i, r.Streak)
		tr.advance(n - last)
		tr.do(StudyCommand{Action: "review", Lesson: "flow"})
		tr.answer(true)
		last = n
	}
	require.Equal(t, start.AddDate(0, 0, 115).Format(time.DateOnly), tr.state.Reviews["flow"].Due)
}
func TestProgramRecallDiagnosticLateAndLegacy(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "open", Lesson: "route"})
	a := tr.answer(true)
	require.Empty(t, tr.state.Reviews["route"].Due)
	tr.prepare()
	require.Equal(t, "2026-12-29", tr.state.Reviews["route"].Due)
	require.Equal(t, a.ID, tr.state.History[0].ID)
	tr.do(StudyCommand{Action: "diagnose", Lesson: "tree"})
	tr.answer(true)
	require.Equal(t, "2026-12-29", tr.state.Reviews["tree"].Due)
	tr.advance(5)
	tr.do(StudyCommand{Action: "review", Lesson: "tree"})
	tr.answer(true)
	require.Equal(t, "2027-01-05", tr.state.Reviews["tree"].Due)
}

func TestProgramStrengtheningAndRelapse(t *testing.T) {
	for _, relapse := range []bool{false, true} {
		tr := newTrial(t)
		tr.prepare()
		tr.learn("flow")
		tr.do(StudyCommand{Action: "open", Lesson: "flow"})
		a := tr.answer(false)
		tr.do(StudyCommand{Action: "note", Attempt: a.ID, Note: "只看了出口"})
		tr.do(StudyCommand{Action: "correct", Attempt: a.ID})
		c := tr.answer(true)
		require.Equal(t, "2026-12-29", tr.state.Reviews["flow"].Due)
		require.True(t, tr.state.Reviews["flow"].Strengthen)
		tr.advance(1)
		tr.do(StudyCommand{Action: "review", Lesson: "flow"})
		b := tr.answer(!relapse)
		require.NotEqual(t, a.Question.ID, b.Question.ID)
		require.NotEqual(t, c.Question.ID, b.Question.ID)
		r := tr.state.Reviews["flow"]
		require.True(t, r.Strengthen)
		if relapse {
			require.Equal(t, "2026-12-30", r.Due)
			require.Zero(t, r.Streak)
			tr.advance(1)
			require.Len(t, tr.state.Daily.Proposed, 1)
			require.Len(t, tr.state.Reviews, 1)
			tr.do(StudyCommand{Action: "review", Lesson: "flow"})
			tr.answer(true)
		} else {
			require.Equal(t, "2027-01-01", r.Due)
		}
		tr.advance(3)
		tr.do(StudyCommand{Action: "review", Lesson: "flow"})
		tr.answer(true)
		r = tr.state.Reviews["flow"]
		require.False(t, r.Strengthen)
		require.Equal(t, tr.day.AddDate(0, 0, 7).Format(time.DateOnly), r.Due)
		require.Equal(t, 2, r.Streak)
		tr.advance(7)
		tr.do(StudyCommand{Action: "review", Lesson: "flow"})
		tr.answer(false)
		r = tr.state.Reviews["flow"]
		require.True(t, r.Strengthen)
		require.Zero(t, r.Streak)
		require.Equal(t, "只看了出口", tr.state.Notes[a.ID])
		require.Equal(t, a.ID, tr.state.History[len(tr.state.History)-1].ID)
		require.Equal(t, c.ID, tr.state.History[len(tr.state.History)-2].ID)
		require.True(t, tr.state.History[1].Correct)
	}
}
