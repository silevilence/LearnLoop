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
