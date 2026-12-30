package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"strings"
	"testing"
)

func TestForecastReshufflesOnlyRemainingWork(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow")
	g := &model.Goal{Minutes: 20, Weekdays: []int{1, 2, 3}, ExamDate: "2026-12-31"}
	f := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Forecast
	require.Equal(t, 3, f.Days)
	require.Equal(t, 60, f.Available)
	require.Equal(t, 720, f.MockMinutes)
	require.Equal(t, f.Required-60, f.Gap)
	require.NotEmpty(t, f.Unplaced)
	set := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	tr.do(StudyCommand{Action: "dailyOpen", Item: set.Items[0].Key, Attempt: set.ID})
	a := tr.answer(false)
	g.Leave = []string{"2026-12-29"}
	v := tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.Contains(t, v.Forecast.Reason, "请假")
	require.Equal(t, 2, v.Forecast.Days)
	require.Equal(t, 35, v.Forecast.Available)
	require.Equal(t, 20, v.Goal.Minutes)
	require.Equal(t, 5, v.Agenda.Spent)
	require.Equal(t, a.ID, v.History[0].ID)
	require.True(t, v.Daily.Session.Items[0].Done)
	require.Equal(t, set.ID, v.Daily.Session.ID)
	tr.advance(1)
	require.True(t, tr.state.Agenda.Rest)
	require.Empty(t, tr.state.Daily.Proposed)
	g.Paused = true
	v = tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.Zero(t, v.Forecast.Available)
	tr.advance(1)
	require.Empty(t, tr.state.Agenda.Steps)
	require.Empty(t, tr.state.Daily.Proposed)
	g.Paused = false
	g.ExamDate = ""
	v = tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.False(t, v.Forecast.Dated)
	require.Zero(t, v.Forecast.Gap)
	require.Equal(t, "review", v.Agenda.Steps[0].Kind)
	require.Equal(t, "2026-12-29", v.Reviews["flow"].Due)
	g.Leave = []string{"2026-02-30"}
	tr.reject(StudyCommand{Action: "setGoal", Goal: g})
}
func TestForecastRequiresContinuousSlots(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	g := &model.Goal{Minutes: 90, Weekdays: []int{1, 3, 6}, ExamDate: "2028-01-01"}
	f := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Forecast
	require.Zero(t, f.Gap)
	require.GreaterOrEqual(t, f.Blocked, 720)
	for _, it := range f.Unplaced {
		require.GreaterOrEqual(t, it.Minutes, 120)
	}
	sat := 6
	g.LongDay = &sat
	g.LongMinutes = 360
	f = tr.do(StudyCommand{Action: "setGoal", Goal: g}).Forecast
	require.Empty(t, f.Unplaced)
	var mocks []string
	for _, it := range f.Placed {
		if strings.Contains(it.Name, "卷 ·") {
			mocks = append(mocks, it.Day)
		}
	}
	require.Len(t, mocks, 4)
	require.LessOrEqual(t, mocks[0], mocks[1])
	require.LessOrEqual(t, mocks[1], mocks[2])
	require.LessOrEqual(t, mocks[2], mocks[3])
}

func TestForecastKeepsPapersInSittingOrder(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	g := &model.Goal{Minutes: 240, Weekdays: []int{1, 2, 3, 4}, ExamDate: "2027-01-01"}
	for _, days := range []int{4, 3} {
		if days == 3 {
			g.Leave = []string{"2026-12-29"}
		}
		f := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Forecast
		var placed, blocked []string
		for _, x := range f.Placed {
			if x.Target == "" {
				placed = append(placed, x.Name)
			}
		}
		for _, x := range f.Unplaced {
			if x.Target == "" {
				blocked = append(blocked, x.Name)
			}
		}
		names := []string{"甲卷 · 综合与案例", "甲卷 · 论文", "乙卷 · 综合与案例", "乙卷 · 论文"}
		require.Equal(t, names[:days], placed)
		require.ElementsMatch(t, names[days:], blocked)
	}
}
