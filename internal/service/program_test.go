package service

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

func TestProgramUpgradeAndResume(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "position", Lesson: "flow", Step: "lab"})
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	a := tr.submit(3)
	v := tr.do(StudyCommand{Action: "note", Attempt: a.ID, Note: "检查两侧"})
	want := v.Reviews["flow"].Due
	g := &model.Goal{Minutes: 35, Weekdays: []int{1, 3}, ExamDate: "2027-05-01"}
	tr.do(StudyCommand{Action: "setGoal", Goal: g})
	tr.do(StudyCommand{Action: "startExam", Minutes: 5})
	tr.day = tr.day.AddDate(0, 0, 1)
	tr.do(StudyCommand{Action: "collect"})
	v = tr.do(StudyCommand{Action: "prepare"})
	require.NotNil(t, v.Scope)
	require.Equal(t, analyst.Edition, v.Scope.Version)
	require.Len(t, v.Scope.Areas, 33)
	require.Len(t, v.Exams, 1)
	require.Equal(t, want, v.Reviews["flow"].Due)
	require.Equal(t, g, v.Goal)
	require.Equal(t, "检查两侧", v.Notes[a.ID])
	require.Equal(t, "lab", v.Progress["flow"].Step)
	again := tr.do(StudyCommand{Action: "prepare"})
	require.Equal(t, v.Revision, again.Revision)
	require.Equal(t, len(v.Lessons), len(again.Lessons))
	v = tr.do(StudyCommand{Action: "leaveProgram"})
	require.Nil(t, v.Scope)
	require.Len(t, v.Exams, 1)
	require.Equal(t, "检查两侧", v.Notes[a.ID])
	require.NotNil(t, tr.do(StudyCommand{Action: "prepare"}).Scope)
	tr.createTask("another")
	other, err := tr.s.Workspace(context.Background(), "another", StudyCommand{Action: "prepare"})
	require.NoError(t, err)
	require.Equal(t, analyst.Edition, other.Scope.Version)
	require.Empty(t, other.History)
	require.Empty(t, other.Notes)
	require.Empty(t, other.Goal)
}

func TestProgramExperimentCanResumeWithoutScoring(t *testing.T) {
	tr := newTrial(t)
	v := tr.do(StudyCommand{Action: "prepare"})
	labs := 0
	for _, l := range v.Lessons {
		if l.Lab != nil {
			labs++
			require.NoError(t, l.Lab.Check())
			require.Empty(t, l.Questions)
		}
	}
	require.GreaterOrEqual(t, labs, 2)
	tr.do(StudyCommand{Action: "position", Lesson: "db", Step: "lab", Params: []int{2}})
	v = tr.do(StudyCommand{})
	require.Equal(t, []int{2}, v.Progress["db"].Params)
	require.Empty(t, v.History)
	tr.reject(StudyCommand{Action: "position", Lesson: "db", Step: "lab", Params: []int{12}})
	v = tr.do(StudyCommand{Action: "open", Lesson: "db"})
	require.NotNil(t, v.Open)
	require.Empty(t, v.Open.Hint)
	require.Equal(t, v.Open, tr.do(StudyCommand{}).Open)
}

func TestProgramReadingGradesBlanksSeparately(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "prepare"})
	first := tr.do(StudyCommand{Action: "open", Lesson: "k18-1"}).Open
	require.NotEmpty(t, first.Material)
	result := tr.submit(slices.Index(first.Options, "DNS"))
	require.True(t, result.Correct)
	second := tr.do(StudyCommand{Action: "open", Lesson: "k18-2"}).Open
	require.Equal(t, first.Material, second.Material)
	answer := tr.submit(slices.Index(second.Options, "index"))
	require.False(t, answer.Correct)
	require.Contains(t, answer.Question.Explanation, "第二句")
	require.Len(t, tr.state.History, 2)
	require.NotEqual(t, result.Lesson, answer.Lesson)
}

func TestUpgradeAddsPracticeWithoutConsumingReviewPool(t *testing.T) {
	tr := newTrial(t)
	plan, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	require.Len(t, findLesson(&plan.Data, "flow").Questions, 5)
	tr.do(StudyCommand{Action: "open", Lesson: "flow"})
	original := tr.submit(2)
	tr.do(StudyCommand{Action: "prepare"})
	for i := 0; i < 2; i++ {
		p, err := tr.repo.Study(t.Context(), tr.task)
		require.NoError(t, err)
		require.Equal(t, original.Question, p.History[0].Question)
		for _, l := range p.Data.Lessons {
			require.Len(t, l.Questions, 7, l.ID)
			pool, protected := practicePool(l, p.History)
			require.Len(t, pool, 3)
			require.Len(t, protected, 2)
			for _, q := range pool {
				require.NotContains(t, []string{"A", "B", "F", "G"}, q.ID)
			}
		}
		tr.do(StudyCommand{Action: "leaveProgram"})
		tr.do(StudyCommand{Action: "prepare"})
	}
}
