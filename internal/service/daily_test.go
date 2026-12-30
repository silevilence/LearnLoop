package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
	"slices"
	"testing"
)

func (tr *studyTrial) prepare() {
	tr.t.Helper()
	tr.do(StudyCommand{Action: "prepare"})
}
func (tr *studyTrial) learn(ids ...string) StudyView {
	tr.t.Helper()
	for _, id := range ids {
		tr.do(StudyCommand{Action: "read", Lesson: id})
	}
	return tr.state
}
func (tr *studyTrial) answer(correct bool) model.StudyAnswer {
	tr.t.Helper()
	p, err := tr.repo.Study(tr.t.Context(), tr.task)
	require.NoError(tr.t, err)
	require.NotNil(tr.t, p.Data.Open)
	v := p.Data.Open.Question.Answer
	if !correct {
		v = (v + 1) % len(p.Data.Open.Question.Options)
	}
	return tr.submit(v)
}
func TestDailyOnlyUsesAcquiredSkills(t *testing.T) {
	tr := newTrial(t)
	require.Nil(t, tr.state.Daily)
	tr.prepare()
	require.Empty(t, tr.state.Daily.Eligible)
	tr.do(StudyCommand{Action: "position", Lesson: "dfd", Step: "intro"})
	require.Empty(t, tr.state.Daily.Eligible)
	v := tr.learn("db")
	require.Equal(t, []string{"db"}, v.Daily.Eligible)
	require.Empty(t, v.Daily.Subjects)
	require.NotEmpty(t, v.NextLesson)
	tr.do(StudyCommand{Action: "diagnose", Lesson: "flow"})
	tr.answer(true)
	require.Contains(t, tr.state.Daily.Eligible, "flow")
	tr.do(StudyCommand{Action: "diagnose", Lesson: "route"})
	tr.do(StudyCommand{Action: "hint", Attempt: tr.state.Open.ID})
	tr.answer(true)
	require.NotContains(t, tr.state.Daily.Eligible, "route")
	tr.createTask("another")
	other, err := tr.s.Workspace(t.Context(), "another", StudyCommand{Action: "prepare"})
	require.NoError(t, err)
	require.Empty(t, other.Daily.Eligible)
	d := model.StudyData{Progress: map[string]model.LessonProgress{"db": {Skipped: true}}}
	require.False(t, acquired("study", d, []model.StudyAnswer{{Lesson: "db", TaskID: "wrong", Correct: true, Diagnostic: true}})["db"])
}
func TestDailySubjectRequirements(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	v := tr.learn("dfd")
	has := func(kind, id string, part int) bool {
		return slices.ContainsFunc(v.Daily.Subjects, func(x SubjectOption) bool { return x.Kind == kind && x.Topic == id && x.Part == part })
	}
	require.True(t, has("case", "C1-a", 1))
	require.False(t, has("case", "C1-a", 2))
	v = tr.learn("db", "k3-4")
	require.True(t, has("case", "C1-a", 2))
	require.False(t, has("outline", "E2-a", 0))
	w := tr.do(StudyCommand{Action: "startTopic", Lesson: "C1-a", Kind: analyst.Case}).Writings[0]
	v = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"时序", "原子更新", "测试"}})
	require.True(t, has("outline", "E2-a", 0))
	require.False(t, has("essay", "E2-a", 0))
	w = tr.do(StudyCommand{Action: "startTopic", Lesson: "E2-a", Kind: "outline"}).Writings[0]
	v = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"a", "b", "c", "d", "e"}})
	require.True(t, has("paragraph", "E2-a", 0))
	require.False(t, has("outline", "E2-a", 0))
}

func TestDayComposition(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	tr.learn("flow", "route", "tree", "design")
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	tr.answer(false)
	tr.do(StudyCommand{Action: "open", Lesson: "tree"})
	tr.answer(true)
	tr.advance(1)
	v := tr.do(StudyCommand{Action: "dailyLimit", Limit: 2})
	require.Len(t, v.Daily.Proposed, 2)
	require.Equal(t, "review", v.Daily.Proposed[0].Kind)
	require.Equal(t, "flow", v.Daily.Proposed[0].Target)
	require.Equal(t, "review", v.Daily.Proposed[1].Kind)
	require.Equal(t, "tree", v.Daily.Proposed[1].Target)
	require.Equal(t, 10, v.Daily.Minutes)
	require.Equal(t, v.Daily, tr.do(StudyCommand{}).Daily)
	v = tr.do(StudyCommand{Action: "dailyLimit", Limit: 3})
	require.Equal(t, "first", v.Daily.Proposed[2].Kind)
	tr.reject(StudyCommand{Action: "dailyLimit", Limit: 0})
	tr.reject(StudyCommand{Action: "dailyLimit", Limit: 31})
	tr.do(StudyCommand{Action: "open", Lesson: "design"})
	v = tr.do(StudyCommand{})
	require.Equal(t, "resume", v.Daily.Proposed[0].Kind)
	require.Equal(t, v.Open.ID, v.Daily.Proposed[0].Attempt)
	require.Equal(t, "flow", v.Daily.Proposed[1].Target)
	tr.answer(true)
	v = tr.do(StudyCommand{Action: "dailyLimit", Limit: 10})
	seen := map[string]bool{}
	for _, item := range v.Daily.Proposed {
		require.False(t, seen[item.Target])
		seen[item.Target] = true
		require.NotEmpty(t, item.Reason)
	}
	require.NotContains(t, seen, "design")
}
func TestDailyPrioritizesWeaknessWithFixedBudget(t *testing.T) {
	d := model.StudyData{Lessons: course.Analyst(), Progress: map[string]model.LessonProgress{}}
	v := DailyView{Eligible: []string{"route", "flow", "tree"}, Day: "2026-12-30"}
	hs := []model.StudyAnswer{
		{Lesson: "route", Date: "2026-12-29", Correct: true, Mode: "first"},
		{Lesson: "tree", Date: "2026-12-29", Correct: false, Mode: "first"},
		{Lesson: "flow", Date: "2026-12-25", Correct: true, Mode: "first"},
	}
	v.Limit = 2
	propose(d, hs, &v)
	require.Len(t, v.Proposed, 2)
	require.Equal(t, "tree", v.Proposed[0].Target)
	require.Equal(t, "flow", v.Proposed[1].Target)
	d.Goal = &model.Goal{Weekdays: []int{3}, Minutes: 5}
	propose(d, hs, &v)
	require.Len(t, v.Proposed, 1)
	d.Goal.Weekdays = []int{2}
	propose(d, hs, &v)
	require.Empty(t, v.Proposed)
}
