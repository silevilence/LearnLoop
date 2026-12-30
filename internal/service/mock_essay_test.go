package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"testing"
	"time"
)

func (tr *studyTrial) essayStage(mode, code string) *SittingView {
	tr.t.Helper()
	tr.beginMock(mode, code)
	if mode == "strict" {
		tr.tick(120)
	}
	tr.do(tr.mockAction("handKnowledge"))
	tr.do(tr.mockAction("skipCases"))
	return tr.do(tr.mockAction("openEssay")).Simulation.Active
}
func (tr *studyTrial) latestRun() model.Sitting {
	p, err := tr.repo.Study(tr.t.Context(), tr.task)
	require.NoError(tr.t, err)
	require.NotEmpty(tr.t, p.Data.Program.Runs)
	return p.Data.Program.Runs[0]
}
func TestEssayStageDeadline(t *testing.T) {
	tr := newTrial(t)
	tr.beginMock("strict", "A")
	tr.reject(tr.mockAction("openEssay"))
	tr.tick(135)
	tr.do(tr.mockAction("handKnowledge"))
	tr.do(tr.mockAction("skipCases"))
	tr.advance(1)
	v := tr.do(tr.mockAction("openEssay")).Simulation.Active
	require.Equal(t, tr.day.Add(120*time.Minute).UnixMilli(), v.Deadline)
	require.Equal(t, v.Deadline, v.Earliest)
	tr.reject(tr.mockAction("openEssay"))
	require.Len(t, v.Items, 4)
	d := *v.Draft
	d.Picks = []int{1}
	d.Texts[0][0] = "第一题草稿"
	tr.do(tr.card("saveMock", d))
	tr.tick(119)
	d.Picks = []int{4}
	d.Cursor = 4
	d.Texts[3][0] = "第四题定稿"
	tr.do(tr.card("saveMock", d))
	tr.reject(tr.card("handEssay", d))
	require.Nil(t, tr.tick(1))
	r := tr.latestRun()
	require.True(t, r.EssayTimeout)
	require.Equal(t, tr.day.UnixMilli(), r.EssayEnd)
	require.Equal(t, []int{4}, r.Essay.Picks)
	require.Equal(t, "第四题定稿", r.Essay.Texts[3][0])
	require.Empty(t, r.Essay.Texts[0][0])
	require.Nil(t, tr.savedRun())
	require.Equal(t, "B", tr.state.Simulation.Papers[0].Code)
}
func TestEssaySelection(t *testing.T) {
	for _, code := range []string{"A", "B"} {
		tr := newTrial(t)
		for i := 0; i < 4; i++ {
			v := tr.essayStage("practice", code)
			d := *v.Draft
			tr.reject(tr.card("handEssay", d))
			for _, bad := range [][]int{{0}, {5}, {1, 2}} {
				d.Picks = bad
				tr.reject(tr.card("saveMock", d))
			}
			d.Picks = []int{i + 1}
			d.Texts[i][0] = "备考项目总结"
			tr.do(tr.card("saveMock", d))
			require.Equal(t, d, *tr.tick(1).Draft)
			tr.do(tr.card("handEssay", d))
			require.Nil(t, tr.state.Simulation.Active)
			r := tr.latestRun()
			require.False(t, r.EssayTimeout)
			require.Equal(t, d, r.Essay)
			require.Equal(t, i > 0, r.Seen)
		}
	}
}
