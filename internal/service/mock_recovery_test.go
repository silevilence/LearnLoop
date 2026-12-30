package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"learnloop/internal/repository"
)

func TestMockTimerRecoveryAtHome(t *testing.T) {
	tr := newTrial(t)
	start := tr.day
	v := tr.beginMock("strict", "A")
	tr.day = start.Add(152 * time.Minute)
	timers, err := tr.s.Timers(t.Context())
	require.NoError(t, err)
	require.Len(t, timers, 1)
	require.Equal(t, start.Add(240*time.Minute).UnixMilli(), timers[0].Deadline)
	require.Equal(t, v.ID, tr.savedRun().ID)
	require.Equal(t, "case", tr.savedRun().Phase)
	tr.day = start.Add(241 * time.Minute)
	timers, err = tr.s.Timers(t.Context())
	require.NoError(t, err)
	require.Empty(t, timers)
	require.Equal(t, "break", tr.savedRun().Phase)
}
func TestMockDisconnectedSaveStaleWriteAndIdempotentTimeout(t *testing.T) {
	tr := newTrial(t)
	start := tr.day
	v := tr.beginMock("strict", "A")
	d := *v.Draft
	d.Cursor = 34
	d.Flags[33] = true
	d.Choices[33] = 2
	tr.day = tr.day.Add(147 * time.Minute)
	oldRev := tr.state.Revision
	got := tr.do(tr.card("saveMock", d)).Simulation.Active
	require.Equal(t, tr.day.UnixMilli(), got.SavedAt)
	bad := tr.card("saveMock", d)
	bad.Revision = oldRev
	bad.Card.Choices = []int{}
	_, err := tr.s.Workspace(t.Context(), tr.task, bad)
	require.ErrorIs(t, err, repository.ErrStudyConflict)
	require.Equal(t, d, *tr.tick(1).Draft)
	got = tr.tick(5)
	require.Equal(t, "case", got.Phase)
	require.Equal(t, int64(87), (got.Deadline-tr.day.UnixMilli())/60000)
	require.Equal(t, d, tr.savedRun().Knowledge)
	tr.reject(tr.card("saveMock", d))
	v = tr.do(tr.mockAction("enterCases")).Simulation.Active
	c := *v.Draft
	c.Picks = []int{1, 3, 4}
	c.Texts[3][0] = "最后同步"
	c.Flags[3] = true
	c.Cursor = 4
	tr.do(tr.card("saveMock", c))
	old, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	tr.day = start.Add(249 * time.Minute)
	v = tr.do(StudyCommand{Action: "collect"}).Simulation.Active
	require.Equal(t, "break", v.Phase)
	require.Equal(t, c, tr.savedRun().Cases)
	revision := tr.state.Revision
	require.NoError(t, tr.s.settle(t.Context(), &old, tr.day))
	require.Equal(t, revision, old.Revision)
	require.Equal(t, "break", old.Data.ActiveMock().Phase)
	require.Equal(t, revision, tr.do(StudyCommand{Action: "collect"}).Revision)
	tr.reject(tr.card("saveMock", c))
	v = tr.do(tr.mockAction("openEssay")).Simulation.Active
	e := *v.Draft
	e.Texts[1][0] = "记录"
	e.Picks = []int{2}
	tr.do(tr.card("saveMock", e))
	require.Nil(t, tr.tick(180))
	revision = tr.state.Revision
	tr.reject(StudyCommand{Action: "saveMock", Attempt: v.ID, Card: &e})
	for i := 0; i < 2; i++ {
		require.Equal(t, revision, tr.do(StudyCommand{Action: "collect"}).Revision)
	}
	p, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	require.Len(t, p.Data.Program.Runs, 1)
	require.Equal(t, e, p.Data.Program.Runs[0].Essay)
	require.Zero(t, p.TimerDeadline)
}

func assertSealed(t *testing.T, v StudyView, p model.PaperSet) {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	var obj map[string]interface{}
	require.NoError(t, json.Unmarshal(raw, &obj))
	var check func(interface{})
	check = func(value interface{}) {
		switch item := value.(type) {
		case []interface{}:
			for _, entry := range item {
				check(entry)
			}
		case map[string]interface{}:
			for k, x := range item {
				require.NotContains(t, []string{"answer", "explanation", "feedback", "hint", "reference", "rubrics", "points", "example", "correct", "library", "topics", "writings", "exams", "ai", "runs", "mark", "sheet", "goals"}, k)
				check(x)
			}
		}
	}
	check(obj)
	body := string(raw)
	require.NotContains(t, body, p.Choices[0].Choice.Explanation)
	require.NotContains(t, body, p.Cases[0].Work.Items[0].Points[0].Reference)
	require.NotContains(t, body, p.Essays[0].Example)
	require.NotContains(t, body, p.Essays[0].Work.Items[0].Points[0].Reference)
	require.NotContains(t, body, "上次论文")
}
func TestMockWholeSittingSealed(t *testing.T) {
	tr := newTrial(t)
	prev := tr.essayStage("practice", "A")
	e := *prev.Draft
	e.Texts[1][0] = "上次论文"
	e.Picks = []int{2}
	tr.do(tr.card("handEssay", e))
	tr.beginMock("strict", "A")
	sheet := tr.savedRun().Sheet
	assertSealed(t, tr.state, sheet)
	tr.tick(150)
	assertSealed(t, tr.state, sheet)
	tr.do(tr.mockAction("enterCases"))
	assertSealed(t, tr.state, sheet)
	tr.tick(90)
	assertSealed(t, tr.state, sheet)
	tr.do(tr.mockAction("openEssay"))
	assertSealed(t, tr.state, sheet)
}
