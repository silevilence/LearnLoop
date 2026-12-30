package service

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

func (tr *studyTrial) sit(code string, wrong ...int) *MockReport {
	tr.t.Helper()
	v := tr.beginMock("practice", code)
	d := *v.Draft
	sheet := tr.savedRun().Sheet
	for i, it := range sheet.Choices {
		d.Choices[i] = it.Choice.Answer
		if slices.Contains(wrong, i+1) {
			d.Choices[i] = (d.Choices[i] + 1) % 4
		}
	}
	tr.day = tr.day.Add(125 * time.Minute)
	tr.do(tr.card("handKnowledge", d))
	v = tr.do(tr.mockAction("enterCases")).Simulation.Active
	d = *v.Draft
	d.Picks = []int{1, 2, 3}
	for i, row := range d.Texts {
		for j := range row {
			d.Texts[i][j] = "分析业务边界，给出验证步骤。"
		}
	}
	d.Texts[4][0] = "这份草稿不应收卷"
	tr.day = tr.day.Add(64 * time.Minute)
	tr.do(tr.card("handCases", d))
	v = tr.do(tr.mockAction("openEssay")).Simulation.Active
	d = *v.Draft
	d.Picks = []int{2}
	d.Texts[1][0] = "项目中我负责需求验证。"
	tr.day = tr.day.Add(85 * time.Minute)
	tr.do(tr.card("handEssay", d))
	return tr.report(v.ID)
}
func (tr *studyTrial) report(id string) *MockReport {
	tr.t.Helper()
	rev := tr.state.Revision
	r := tr.do(StudyCommand{Action: "mockReport", Attempt: id}).Simulation.Report
	require.NotNil(tr.t, r)
	require.Equal(tr.t, rev, tr.state.Revision)
	return r
}
func (tr *studyTrial) grade(r *MockReport, cases, essay int) *MockReport {
	tr.t.Helper()
	var marks []model.MockRating
	left := map[string]int{"case": cases, "essay": essay}
	for _, it := range r.Works {
		w := it.Work
		for _, item := range w.Items {
			if strings.TrimSpace(item.Text) == "" {
				continue
			}
			for _, pt := range item.Points {
				n := min(left[w.Kind], pt.Score)
				marks = append(marks, model.MockRating{Point: pt.ID, Score: n, Note: "核过原文"})
				left[w.Kind] -= n
			}
		}
	}
	return tr.do(StudyCommand{Action: "gradeMock", Attempt: r.ID, Ratings: marks}).Simulation.Report
}
func TestMockIndependentScores(t *testing.T) {
	tr := newTrial(t)
	r := tr.sit("A")
	require.Equal(t, "pending", r.Outcome)
	require.Equal(t, "pending", r.Scores[1].Status)
	require.Equal(t, "pending", r.Scores[2].Status)
	require.Equal(t, 75, r.Scores[0].Score)
	require.Len(t, r.Choices, 75)
	require.Len(t, r.Works, 4)
	require.Equal(t, []int{4, 5}, r.Unselected)
	require.Equal(t, 2, r.Works[3].Number)
	require.NotEmpty(t, r.Works[3].Example)
	for i, m := range []int{125, 64, 85} {
		require.Equal(t, m*60, r.Scores[i].Seconds)
	}
	tr.reject(StudyCommand{Action: "planMock", Attempt: r.ID, Confirmed: true})
	pt := r.Works[0].Work.Items[0].Points[0]
	for _, invalid := range []model.MockRating{{Point: "bad"}, {Point: pt.ID, Score: pt.Score + 1}, {Point: pt.ID, Score: -2}, {Point: pt.ID, Note: strings.Repeat("字", 501)}} {
		tr.reject(StudyCommand{Action: "gradeMock", Attempt: r.ID, Ratings: []model.MockRating{invalid}})
	}
	tr.reject(StudyCommand{Action: "gradeMock", Attempt: r.ID, Ratings: []model.MockRating{{Point: pt.ID}, {Point: pt.ID}}})
	r = tr.grade(r, 44, 75)
	require.Equal(t, "below", r.Outcome)
	require.Equal(t, "self", r.Scores[1].Status)
	require.Equal(t, 44, r.Scores[1].Score)
	require.Equal(t, 75, r.Scores[2].Score)
	require.Equal(t, 45, r.Rules.Line)
	require.NotEmpty(t, r.Losses)
	for _, loss := range r.Losses {
		require.Equal(t, "case", loss.Kind)
	}
	raw, err := json.Marshal(tr.state.Simulation)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "这份草稿不应收卷")
	require.NotContains(t, string(raw), analyst.PaperPlans()[1].Choices[1].Choice.Prompt)
	tr.do(StudyCommand{Action: "gradeMock", Attempt: r.ID, Ratings: []model.MockRating{{Point: pt.ID, Score: -1}}})
	require.Equal(t, "pending", tr.report(r.ID).Outcome)
	r = tr.grade(r, 44, 75)
	b := tr.sit("B")
	b = tr.grade(b, 75, 44)
	require.Equal(t, "below", b.Outcome)
	require.NotNil(t, b.Previous)
	require.Equal(t, r.ID, b.Previous.ID)
	require.Equal(t, 44, b.Previous.Scores[1].Score)
	require.Equal(t, "below", tr.report(r.ID).Outcome)
	b = tr.grade(b, 75, 45)
	require.Equal(t, "met", b.Outcome)
}
func TestMockAbsentAndUnselected(t *testing.T) {
	tr := newTrial(t)
	v := tr.essayStage("strict", "A")
	tr.tick(120)
	r := tr.report(v.ID)
	require.Equal(t, "absent", r.Outcome)
	require.Equal(t, "absent", r.Scores[1].Status)
	require.Equal(t, "blank", r.Scores[2].Status)
	require.Empty(t, r.Works)
	require.Equal(t, 75, r.Scores[0].Missing)
	require.Len(t, r.Losses, 75)
	tr.reject(StudyCommand{Action: "mockReport", Attempt: "unseen"})
	tr.beginMock("practice", "B")
	tr.reject(StudyCommand{Action: "mockReport", Attempt: v.ID})
	tr.reject(StudyCommand{Action: "planMock", Attempt: v.ID, Confirmed: true})
}
func TestMockPlanAppliesOnce(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("k1-1")
	g := &model.Goal{ExamDate: "2027-06-01", Minutes: 120, Weekdays: []int{1, 2, 3, 4, 5}, Leave: []string{"2026-12-29"}}
	tr.do(StudyCommand{Action: "setGoal", Goal: g})
	r := tr.sit("A", 1, 2)
	r = tr.grade(r, 74, 70)
	require.Equal(t, 360, tr.state.Forecast.MockMinutes)
	require.Empty(t, tr.state.Points.Items)
	require.Empty(t, tr.state.Reviews)
	require.Len(t, r.Losses, 4)
	require.Equal(t, "review", r.Losses[0].Kind)
	require.Equal(t, "learn", r.Losses[1].Kind)
	cmd := StudyCommand{Action: "planMock", Attempt: r.ID}
	tr.reject(cmd)
	cmd.Confirmed = true
	v := tr.do(cmd)
	r = v.Simulation.Report
	require.True(t, r.Applied)
	require.Len(t, v.Points.Items, 2)
	require.True(t, v.Reviews["k1-1"].Strengthen)
	require.NotContains(t, v.Reviews, "k1-2")
	require.NotContains(t, v.Daily.Eligible, "k1-2")
	require.Equal(t, "k1-2", v.Path.Next)
	for _, row := range r.Losses {
		require.NotEmpty(t, row.Day, row.Name)
		require.NotEqual(t, "2026-12-29", row.Day)
	}
	require.Equal(t, v.Revision, tr.do(cmd).Revision)
	require.Len(t, tr.state.Writings, 2)
	tr.reject(StudyCommand{Action: "gradeMock", Attempt: r.ID, Ratings: []model.MockRating{{Point: r.Works[0].Work.Items[0].Points[0].ID}}})
	tr.advance(2)
	require.Equal(t, 3, tr.state.Recall.Due)
	require.NotEmpty(t, tr.state.Agenda.Steps)
	tr.do(StudyCommand{Action: "review", Lesson: "k1-1"})
	require.NotEqual(t, r.Choices[0].Question.Prompt, tr.state.Open.Prompt)
}
