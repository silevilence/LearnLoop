package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"testing"
)

func TestReviewBoardHolidayAndSharedAttempt(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("tree", "flow")
	tr.do(StudyCommand{Action: "open", Lesson: "tree"})
	tr.answer(true)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.answer(false)
	g := &model.Goal{Weekdays: []int{1, 2, 3, 4, 5, 6, 0}, Minutes: 5, Paused: true}
	v := tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.Equal(t, "2026-12-29", v.Recall.Next)
	require.Len(t, v.Recall.Week, 2)
	tr.advance(6)
	require.Equal(t, 2, tr.state.Recall.Overdue)
	require.Equal(t, 2, tr.state.Recall.Deferred)
	today, err := tr.s.Today(t.Context())
	require.NoError(t, err)
	require.Empty(t, today)
	g.Paused = false
	v = tr.do(StudyCommand{Action: "setGoal", Goal: g})
	require.Equal(t, 2, v.Recall.Due)
	require.Equal(t, 1, v.Recall.Deferred)
	require.Equal(t, "flow", v.Agenda.Steps[0].Lesson)
	require.Equal(t, "flow", v.Daily.Proposed[0].Target)
	today, err = tr.s.Today(t.Context())
	require.NoError(t, err)
	require.Equal(t, 2, today[0].Count)
	require.Equal(t, "flow", today[0].Lesson)
	set := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	q := tr.do(StudyCommand{Action: "review", Lesson: "flow"}).Open
	r := tr.do(StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: "q:flow"})
	require.Equal(t, q.ID, r.Open.ID)
	tr.answer(true)
	require.Equal(t, 1, tr.state.Recall.Due)
	require.True(t, tr.state.Daily.Session.Items[0].Done)
	require.Equal(t, "2027-01-06", tr.state.Reviews["flow"].Due)
	require.Equal(t, 1, tr.state.Recall.Deferred)
}

func TestReviewBoardSharesPointWithDaily(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	w := tr.do(StudyCommand{Action: "startTopic", Kind: "case", Lesson: "C2-a"}).Writings[0]
	w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"a", "b", "c"}}).Writings[0]
	pt := w.Items[0].Points[0].ID
	tr.mark(w, pt, "missed")
	tr.advance(1)
	v := tr.do(StudyCommand{Action: "setGoal", Goal: &model.Goal{Minutes: 5, Weekdays: []int{2}}})
	require.Equal(t, "rewrite", v.Agenda.Steps[0].Kind)
	require.Equal(t, 1, v.Recall.Due)
	set := tr.do(StudyCommand{Action: "dailyStart"}).Daily.Session
	draft := tr.do(StudyCommand{Action: "rewrite", Attempt: w.ID, Point: pt}).Writings[0]
	require.Equal(t, draft.ID, tr.state.Daily.Session.Items[0].Attempt)
	v = tr.do(StudyCommand{Action: "dailyOpen", Attempt: set.ID, Item: set.Items[0].Key})
	require.Len(t, v.Writings, 2)
	v = tr.do(StudyCommand{Action: "handIn", Attempt: draft.ID, Texts: []string{"补充"}})
	require.Equal(t, 0, v.Recall.Due)
	require.Equal(t, 1, v.Points.PendingRetries)
	require.True(t, v.Daily.Session.Items[0].Done)
}
