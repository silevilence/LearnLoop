package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"slices"
	"testing"
)

func TestOrderLearningPath(t *testing.T) {
	tr := newTrial(t)
	v := tr.do(StudyCommand{Action: "prepare"})
	require.NotNil(t, v.Path)
	require.Equal(t, v.NextLesson, v.Path.Next)
	require.Contains(t, v.Path.Next, "k1-")
	require.NotEmpty(t, v.Path.Reason)
	require.Len(t, v.Path.Items, len(v.Lessons)+len(v.Topics))
	ids := map[string]int{}
	for i, n := range v.Path.Items {
		require.NotContains(t, ids, n.ID)
		ids[n.ID] = i
		if n.ID == "C1-a" {
			require.Contains(t, n.Missing, "k3-4")
		}
	}
	for _, n := range v.Path.Items {
		for _, need := range n.Needs {
			if pos, ok := ids[need]; ok {
				require.Less(t, pos, ids[n.ID], n.ID)
			}
		}
	}
	require.Less(t, ids["dfd"], ids["k3-4"])
	require.Less(t, ids["k3-4"], ids["C1-a"])
	require.Less(t, ids["C1-a"], ids["E2-a"])
	require.Less(t, ids["k9-8"], ids["k10-6"])
	require.Less(t, ids["k10-6"], ids["k11-5"])
	require.Less(t, ids["k12-3"], ids["k13-7"])
	tr.do(StudyCommand{Action: "position", Lesson: "dfd", Step: "intro"})
	v = tr.do(StudyCommand{})
	require.Equal(t, "dfd", v.NextLesson)
	require.False(t, v.Progress["dfd"].Read)
	require.Empty(t, v.History)
	for _, pair := range [][2]string{{"dfd", "k3-4"}, {"k3-4", "db"}, {"db", "C1-a"}} {
		v = tr.do(StudyCommand{Action: "read", Lesson: pair[0]})
		require.Equal(t, pair[1], v.Path.Next)
	}
	today, err := tr.s.Today(t.Context())
	require.NoError(t, err)
	require.Equal(t, "topic", today[0].Mode)
	require.Equal(t, "C1-a", today[0].Lesson)
	w := tr.do(StudyCommand{Action: "startTopic", Lesson: "C1-a", Kind: "case"}).Writings[0]
	v = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"定位", "扣减", "验证"}})
	require.Equal(t, "E2-a", v.Path.Next)
	v = tr.do(StudyCommand{Action: "setGoal", Goal: &model.Goal{Minutes: 20, Weekdays: []int{1}}})
	require.True(t, slices.ContainsFunc(v.Agenda.Steps, func(s Step) bool { return s.Lesson == "E2-a" }))
	paragraph := tr.do(StudyCommand{Action: "startTopic", Lesson: v.Path.Next, Kind: "paragraph"}).Writings[0]
	require.Contains(t, paragraph.Items[0].Prompt, "并发")
}

func TestProgramDiagnosticOnlyWaivesOneLesson(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "prepare"})
	tr.do(StudyCommand{Action: "diagnose", Lesson: "flow"})
	plan, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	require.True(t, tr.submit(plan.Data.Open.Question.Answer).Correct)
	tr.reject(StudyCommand{Action: "skip", Lesson: "route"})
	v := tr.do(StudyCommand{Action: "skip", Lesson: "flow"})
	require.True(t, v.Progress["flow"].Skipped)
	require.False(t, v.Progress["flow"].Read)
	require.False(t, v.Progress["route"].Skipped)
	require.NotEqual(t, "flow", v.Path.Next)
}
