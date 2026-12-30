package service

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"strings"
	"testing"
)

func (tr *studyTrial) card(action string, d model.MockDraft) StudyCommand {
	c := tr.mockAction(action)
	c.Card = &d
	return c
}
func (tr *studyTrial) openCases(code string) *SittingView {
	tr.t.Helper()
	tr.beginMock("practice", code)
	tr.do(tr.mockAction("handKnowledge"))
	return tr.do(tr.mockAction("enterCases")).Simulation.Active
}
func TestMockCardAndFlags(t *testing.T) {
	tr := newTrial(t)
	v := tr.beginMock("practice", "B")
	require.Len(t, v.Items, 75)
	require.NotEmpty(t, v.Items[70].Material)
	require.Len(t, v.Items[70].Options, 4)
	draft := *v.Draft
	require.Equal(t, -1, draft.Choices[2])
	draft.Flags[17] = true
	draft.Cursor = 18
	draft.Choices[17] = 3
	tr.do(tr.card("saveMock", draft))
	require.Equal(t, draft, *tr.tick(1).Draft)
	draft.Choices[0] = 4
	tr.reject(tr.card("saveMock", draft))
	draft.Choices[0] = 2
	draft.Cursor = 0
	tr.reject(tr.card("saveMock", draft))
	draft.Cursor = 1
	v = tr.do(tr.card("handKnowledge", draft)).Simulation.Active
	require.Empty(t, v.Items)
	require.Nil(t, v.Draft)
	require.Equal(t, 2, tr.savedRun().Knowledge.Choices[0])
	tr.reject(tr.card("saveMock", draft))
	v = tr.do(tr.mockAction("enterCases")).Simulation.Active
	require.Len(t, v.Items, 5)
	require.NotEmpty(t, v.Items[0].Trace)
	require.Len(t, v.Items[0].Parts, 3)
	tr.reject(tr.card("saveMock", draft))
	c := *v.Draft
	c.Texts[0][0] = strings.Repeat("题", 16001)
	tr.reject(tr.card("saveMock", c))
	c.Texts[0] = nil
	tr.reject(tr.card("saveMock", c))
}
func TestMockCaseSelection(t *testing.T) {
	tr := newTrial(t)
	d := *tr.openCases("A").Draft
	for _, row := range []struct {
		picks   []int
		message string
	}{
		{[]int{2, 3}, "第 1 题"}, {[]int{1, 2}, "3、4、5"}, {[]int{1, 2, 4, 5}, "2、4、5"}, {[]int{1, 2, 2}, "第 2 题"}, {[]int{1, 2, 6}, "第 6 题"},
	} {
		d.Picks = row.picks
		c := tr.card("handCases", d)
		c.Revision = tr.state.Revision
		_, err := tr.s.Workspace(t.Context(), tr.task, c)
		require.ErrorContains(t, err, row.message)
	}
	d.Picks = []int{1, 2, 3}
	d.Texts[1][1] = "旧稿保留"
	d.Cursor = 2
	d.Flags[1] = true
	tr.do(tr.card("saveMock", d))
	d.Picks = []int{1, 3, 4}
	d.Texts[3][2] = "新选"
	tr.do(tr.card("handCases", d))
	s := tr.savedRun()
	require.Equal(t, "旧稿保留", s.Cases.Texts[1][1])
	require.Equal(t, []int{1, 3, 4}, s.Cases.Picks)
	require.Equal(t, []int{2, 5}, tr.state.Simulation.Active.Unselected)
	require.Len(t, tr.state.Simulation.Active.Missing, 8)
	require.NotContains(t, fmt.Sprint(tr.state.Simulation.Active.Missing), "2.")
}
func TestMockPartialCaseTimeout(t *testing.T) {
	tr := newTrial(t)
	d := *tr.openCases("B").Draft
	d.Picks = []int{1, 4}
	d.Texts[0][0] = "正文"
	tr.do(tr.card("saveMock", d))
	v := tr.tick(240)
	require.True(t, v.CaseTimeout)
	require.Len(t, v.Missing, 5)
	require.Equal(t, []int{2, 3, 5}, v.Unselected)
	require.Equal(t, 1, v.Vacant)
}
