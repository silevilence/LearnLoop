package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"testing"
)

func TestWeeklyReviewLearnPractice(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.answer(false)
	tr.advance(1)
	g := &model.Goal{Minutes: 20, Weekdays: []int{2}}
	a := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Agenda
	require.Len(t, a.Steps, 3)
	require.Equal(t, 20, a.Planned)
	require.Equal(t, "review", a.Steps[0].Kind)
	require.Equal(t, "learn", a.Steps[1].Kind)
	require.Equal(t, "practice", a.Steps[2].Kind)
	require.Equal(t, a.Steps[1].Lesson, a.Steps[2].Lesson)
}
func TestWeeklyWritingBlocks(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("dfd", "db", "k3-4")
	g := &model.Goal{Minutes: 20, Weekdays: []int{1, 2}, Priority: "case"}
	a := tr.do(StudyCommand{Action: "setGoal", Goal: g}).Agenda
	require.Equal(t, "case:C1-a:1", a.Steps[0].Item)
	w := tr.do(StudyCommand{Action: "openStep", Item: a.Steps[0].Item}).Writings[0]
	require.Len(t, w.Items, 1)
	tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"定位"}})
	require.Equal(t, 5, tr.state.Agenda.Spent)
	tr.reject(StudyCommand{Action: "openStep", Item: "essay:E2-a:0"})
	for _, v := range []struct {
		k, id string
		text  []string
	}{{"case", "C1-a", []string{"甲", "乙", "丙"}}, {"outline", "E2-a", []string{"1", "2", "3", "4", "5"}}, {"paragraph", "E2-a", []string{"证明"}}} {
		w := tr.do(StudyCommand{Action: "startTopic", Kind: v.k, Lesson: v.id}).Writings[0]
		tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: v.text})
	}
	a = tr.state.Agenda
	require.Equal(t, 40, a.Spent)
	require.NotEmpty(t, a.Long)
	require.Equal(t, 120, a.Long[0].Minutes)
	require.Empty(t, a.Long[0].Day)
	tue := 2
	g.LongDay = &tue
	g.LongMinutes = 119
	tr.reject(StudyCommand{Action: "setGoal", Goal: g})
	g.LongMinutes = 120
	a = tr.do(StudyCommand{Action: "setGoal", Goal: g}).Agenda
	require.Equal(t, "2026-12-29", a.Long[0].Day)
	tr.advance(1)
	a = tr.state.Agenda
	require.Equal(t, "essay:E2-a:0", a.Steps[0].Item)
	require.Equal(t, 120, a.Planned)
	v := tr.do(StudyCommand{Action: "openStep", Item: a.Steps[0].Item})
	require.Equal(t, int64(120*60000), v.Writings[0].Deadline-v.ServerNow)
	v = tr.do(StudyCommand{Action: "handIn", Attempt: v.Writings[0].ID, Texts: []string{"有始有终"}})
	require.Equal(t, 120, v.Agenda.Spent)
	require.Empty(t, v.Agenda.Long)
}
