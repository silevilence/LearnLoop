package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
)

func TestDailyAppendContinueAndDuplicates(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.reject(StudyCommand{Action: "dailyStart"})
	tr.learn("flow")
	v := tr.do(StudyCommand{Action: "dailyStart"})
	set := v.Daily.Session
	require.NotNil(t, set)
	require.Len(t, set.Items, 1)
	item := set.Items[0]
	require.Equal(t, "flow", item.Target)
	data, err := json.Marshal(set)
	require.NoError(t, err)
	require.NotContains(t, string(data), "explanation")
	open := StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: item.Key, Revision: v.Revision}
	q := tr.do(open).Open
	require.NotNil(t, q)
	again, err := tr.s.Workspace(t.Context(), tr.task, open)
	require.NoError(t, err)
	require.Equal(t, q.ID, again.Open.ID)
	tr.learn("route")
	v = tr.do(StudyCommand{Action: "dailyAppend", Attempt: set.ID})
	require.Len(t, v.Daily.Session.Items, 2)
	require.Equal(t, q.ID, v.Open.ID)
	require.Equal(t, q.ID, v.Daily.Session.Items[0].Attempt)
	require.Equal(t, "route", v.Daily.Session.Items[1].Target)
	tr.advance(1)
	require.Equal(t, q.ID, tr.state.Open.ID)
	require.Equal(t, set.ID, tr.state.Daily.Session.ID)
	require.NotEqual(t, set.Day, tr.state.Today)
	tr.reject(StudyCommand{Action: "dailyStart"})
	before := tr.state.Revision
	a := tr.answer(true)
	stale, err := tr.s.Workspace(t.Context(), tr.task, StudyCommand{Action: "submit", Attempt: q.ID, Choice: &a.Choice, Revision: before})
	require.NoError(t, err)
	require.Len(t, stale.History, 1)
	require.True(t, stale.Daily.Session.Items[0].Done)
	require.Equal(t, 1, stale.Daily.Session.Position)
	tr.do(StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: "q:route"})
	tr.reject(StudyCommand{Action: "dailyClose", Attempt: set.ID})
	v = tr.do(StudyCommand{Action: "dailyClose", Attempt: set.ID, Confirmed: true})
	require.Empty(t, v.Open)
	require.Nil(t, v.Daily.Session)
	require.Equal(t, a.ID, v.History[0].ID)
}
func TestDailySnapshotsAndSharedCase(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("dfd")
	v := tr.do(StudyCommand{Action: "dailyStart"})
	set := v.Daily.Session
	require.Len(t, set.Items, 2)
	require.Equal(t, 1, set.Items[1].Part)
	q := tr.do(StudyCommand{Action: "open", Lesson: "dfd"}).Open
	require.Equal(t, q.ID, tr.state.Daily.Session.Items[0].Attempt)
	tr.answer(true)
	c := StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: set.Items[1].Key}
	w := tr.do(c).Writings[0]
	require.Len(t, w.Items, 1)
	require.Equal(t, "C1-a", w.MaterialID)
	require.Equal(t, 1, w.Part)
	require.Empty(t, w.Items[0].Points)
	submit := StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"并发读取"}, Revision: tr.state.Revision}
	v = tr.do(submit)
	require.Equal(t, len(set.Items), v.Daily.Session.Position)
	copy, err := tr.s.Workspace(t.Context(), tr.task, submit)
	require.NoError(t, err)
	require.Equal(t, v.Revision, copy.Revision)
	require.Len(t, copy.Writings, 1)
	require.False(t, copy.Path.lookup("C1-a").Done)
	v = tr.learn("k3-4")
	v = tr.do(StudyCommand{Action: "dailyAppend", Attempt: set.ID})
	require.True(t, v.Daily.Session.Items[0].Done)
	require.True(t, v.Daily.Session.Items[1].Done)
	require.Greater(t, len(v.Daily.Session.Items), 2)
}
func TestDailyChargesOnlyOnSubmission(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("tree")
	tr.do(StudyCommand{Action: "setGoal", Goal: &model.Goal{Minutes: 10, Weekdays: []int{1, 2}}})
	set := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	tr.do(StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: set.Items[0].Key})
	require.Equal(t, 0, tr.state.Agenda.Spent)
	tr.advance(1)
	answer := tr.answer(true)
	require.Equal(t, 5, tr.state.Agenda.Spent)
	v := tr.do(StudyCommand{Action: "submit", Attempt: answer.ID, Choice: &answer.Choice})
	require.Equal(t, 5, v.Agenda.Spent)
	tr.advance(1)
	require.Nil(t, tr.state.Daily.Session)
}
