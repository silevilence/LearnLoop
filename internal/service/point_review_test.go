package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"testing"
)

func (tr *studyTrial) mark(w model.Writing, point, mark string) StudyView {
	tr.t.Helper()
	return tr.do(StudyCommand{Action: "rate", Attempt: w.ID, Point: point, Mark: mark})
}
func TestProgramPointReviewIndependent(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	w := tr.do(StudyCommand{Action: "startTopic", Kind: "case", Lesson: "C1-a"}).Writings[0]
	w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"时刻", "库存", "验收"}}).Writings[0]
	first, second := w.Items[0].Points[0].ID, w.Items[1].Points[0].ID
	tr.mark(w, first, "missed")
	v := tr.mark(w, second, "missed")
	require.Equal(t, 2, v.Points.Scheduled)
	require.Zero(t, v.Points.Due)
	tr.advance(1)
	require.Equal(t, 2, tr.state.Points.Due)
	alt := tr.do(StudyCommand{Action: "transfer", Attempt: w.ID, Point: first}).Writings[0]
	require.Equal(t, "C1-b", alt.MaterialID)
	require.NotEqual(t, w.Brief, alt.Brief)
	require.Empty(t, alt.Items[0].Points)
	tr.reject(StudyCommand{Action: "transfer", Attempt: w.ID, Point: first})
	v = tr.do(StudyCommand{Action: "handIn", Attempt: alt.ID, Texts: []string{"根据日志"}})
	require.Equal(t, 1, v.Points.Due)
	require.Equal(t, 1, v.Points.PendingRetries)
	v = tr.mark(alt, first, "met")
	require.Equal(t, 1, v.Points.Passed)
	require.Equal(t, 1, v.Points.Due)
	require.Equal(t, second, v.Points.Items[0].Point)
	require.Equal(t, 2, v.Points.Items[0].Part)
	require.Equal(t, w.ID, v.Points.Items[0].Origin)
	require.Equal(t, "missed", v.Writings[1].Items[0].Points[0].Mark)
}
func TestProgramEssayProofStaysDue(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	w := tr.do(StudyCommand{Action: "startTopic", Lesson: "E2-a", Kind: "paragraph"}).Writings[0]
	w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"只有方案"}}).Writings[0]
	pt := w.Items[0].Points[2].ID
	tr.mark(w, pt, "missed")
	child := tr.do(StudyCommand{Action: "rewrite", Attempt: w.ID, Point: pt}).Writings[0]
	tr.do(StudyCommand{Action: "handIn", Attempt: child.ID, Texts: []string{"还是没给数据"}})
	tr.advance(1)
	tr.mark(child, pt, "missed")
	tr.do(StudyCommand{Action: "open", Lesson: "db"})
	tr.answer(true)
	tr.advance(1)
	require.Equal(t, 1, tr.state.Points.Due)
	require.Equal(t, 1, tr.state.Points.Scheduled)
	require.Equal(t, child.ID, tr.state.Points.Items[0].Attempt)
	require.Equal(t, w.ID, tr.state.Points.Items[0].Origin)
}
