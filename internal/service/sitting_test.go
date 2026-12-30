package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
)

func (tr *studyTrial) beginMock(mode, code string) *SittingView {
	tr.t.Helper()
	if tr.state.Simulation == nil {
		tr.prepare()
	}
	v := tr.state.Simulation
	if mode != v.Mode {
		tr.do(StudyCommand{Action: "mockRules", Kind: mode, Version: v.Rules.Version})
	}
	return tr.do(StudyCommand{Action: "beginMock", Kind: mode, Version: v.Rules.Version, Item: code, Confirmed: true}).Simulation.Active
}
func (tr *studyTrial) mockAction(action string) StudyCommand {
	tr.t.Helper()
	return StudyCommand{Action: action, Attempt: tr.state.Simulation.Active.ID, Confirmed: true}
}
func (tr *studyTrial) tick(n int) *SittingView {
	tr.t.Helper()
	tr.day = tr.day.Add(time.Duration(n) * time.Minute)
	return tr.do(StudyCommand{}).Simulation.Active
}
func (tr *studyTrial) savedRun() *model.Sitting {
	tr.t.Helper()
	p, err := tr.repo.Study(tr.t.Context(), tr.task)
	require.NoError(tr.t, err)
	return p.Data.ActiveMock()
}
func TestSittingJointClock(t *testing.T) {
	for _, at := range []int{120, 135, 150} {
		t.Run(fmt.Sprint(at), func(t *testing.T) {
			tr := newTrial(t)
			start := tr.day
			v := tr.beginMock("strict", "A")
			require.Equal(t, "knowledge", v.Phase)
			require.Equal(t, start.Add(150*time.Minute).UnixMilli(), v.Deadline)
			rows, err := tr.s.Timers(t.Context())
			require.NoError(t, err)
			require.Len(t, rows, 1)
			require.Equal(t, v.Deadline, rows[0].Deadline)
			tr.tick(119)
			hand := tr.mockAction("handKnowledge")
			tr.reject(hand)
			v = tr.tick(at - 119)
			if at < 150 {
				v = tr.do(hand).Simulation.Active
			}
			require.Equal(t, "case", v.Phase)
			require.Equal(t, int64(240-at), (v.Deadline-tr.day.UnixMilli())/60000)
			require.Equal(t, start.Add(180*time.Minute).UnixMilli(), v.Earliest)
			require.Equal(t, at == 150, v.KnowledgeTimeout)
			tr.reject(hand)
			tr.do(tr.mockAction("enterCases"))
			tr.reject(tr.mockAction("skipCases"))
			tr.tick(179 - at)
			card := *tr.state.Simulation.Active.Draft
			card.Picks = []int{1, 2, 3}
			finish := tr.card("handCases", card)
			tr.reject(finish)
			tr.tick(1)
			tr.do(finish)
			require.Equal(t, "break", tr.state.Simulation.Active.Phase)
			require.Equal(t, start.Add(180*time.Minute).UnixMilli(), tr.savedRun().CaseEnd)
			tr.reject(finish)
		})
	}
}
func TestSittingTimeoutAndAbsence(t *testing.T) {
	tr := newTrial(t)
	tr.beginMock("strict", "B")
	v := tr.tick(240)
	require.Equal(t, "break", v.Phase)
	require.True(t, v.CaseTimeout)
	require.True(t, v.KnowledgeTimeout)
	require.Equal(t, tr.day.UnixMilli(), tr.savedRun().CaseEnd)
	tr = newTrial(t)
	tr.beginMock("practice", "B")
	tr.do(tr.mockAction("handKnowledge"))
	skip := tr.mockAction("skipCases")
	skip.Confirmed = false
	tr.reject(skip)
	skip.Confirmed = true
	v = tr.do(skip).Simulation.Active
	require.Equal(t, "break", v.Phase)
	require.True(t, v.CaseAbsent)
	require.False(t, v.CaseTimeout)
	require.Zero(t, v.Deadline)
}
func TestSittingGuards(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	r := tr.state.Simulation.Rules
	cmd := StudyCommand{Action: "beginMock", Kind: "strict", Item: "A", Version: r.Version}
	tr.reject(cmd)
	cmd.Confirmed = true
	cmd.Version = "obsolete"
	tr.reject(cmd)
	cmd.Version = r.Version
	cmd.Item = "Z"
	tr.reject(cmd)
	cmd.Item = "B"
	cmd.Kind = "practice"
	tr.reject(cmd)
	tr.beginMock("strict", "A")
	for _, action := range []string{"startExam", "beginMock", "previewBank", "leaveProgram", "mockRules", "enterCases", "handCases", "read"} {
		bad := tr.mockAction(action)
		bad.Minutes = 10
		bad.Kind = "practice"
		bad.Version = r.Version
		bad.Lesson = "flow"
		tr.reject(bad)
	}
	require.Empty(t, tr.state.Lessons)
	require.Empty(t, tr.state.History)
	require.Nil(t, tr.state.Scope)
	require.True(t, tr.savedRun().Sheet.Code == "A")
	items, err := tr.s.Today(t.Context())
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "exam", items[0].Mode)
}
