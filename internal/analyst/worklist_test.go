package analyst

import (
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/course"
)

func TestWorklistPerTarget(t *testing.T) {
	s := PublicScope()
	ls, err := PublishedLessons()
	require.NoError(t, err)
	topics := Topics()
	all := Worklist(s, ls, topics)
	require.Len(t, all.Areas, 33)
	require.Len(t, all.Rows, len(s.Targets))
	require.Positive(t, all.Unverified)
	require.False(t, all.Complete)
	for _, row := range all.Rows {
		require.NotEmpty(t, row.Assignee)
		require.NotEmpty(t, row.Accept)
		require.NotEmpty(t, row.Target.Ref)
		require.NotEmpty(t, row.Use)
		require.NotEmpty(t, row.Tasks)
	}
	// Even if a single chapter teaches both, a new target needs its own assessment.
	split := s.Targets[0]
	split.ID = "other"
	split.Goal = "从最小生成树检查换边条件"
	s.Targets = append(s.Targets, split)
	missing := Worklist(s, ls, topics)
	last := missing.Rows[len(missing.Rows)-1]
	require.False(t, last.Practice)
	require.Equal(t, 8, last.Remaining)
	require.Equal(t, all.Remaining+8, missing.Remaining)
	l := ls[0]
	l.ID = split.ID
	l.Goal = split.Goal
	l.Questions = []course.Question{l.Questions[0]}
	duplicate := Worklist(s, append(ls, l), topics)
	require.Equal(t, missing.Remaining-1, duplicate.Remaining)
	l.Questions[0].Prompt = "改变一条边的条件后重新判断最优方案。"
	partial := Worklist(s, append(ls, l), topics)
	require.Equal(t, missing.Remaining-2, partial.Remaining)
	require.Equal(t, all.Rows[0], partial.Rows[0])
}
func TestInventoryExcludesDuplicateVariants(t *testing.T) {
	ls, err := Lessons()
	require.NoError(t, err)
	l := ls[0]
	s := PublicScope()
	target, ok := s.Lookup(l.ID)
	require.True(t, ok)
	s.Targets = []Target{target}
	start := Worklist(s, []course.Lesson{l}, nil)
	require.Zero(t, start.Remaining)
	l.Questions[6] = l.Questions[5]
	l.Questions[6].ID = "G"
	dup := l.Questions[6]
	dup.ID = "private"
	dup.Prompt = "仅供个人练习"
	l.Questions = append(l.Questions, dup)
	current := Worklist(s, []course.Lesson{l}, nil)
	require.Equal(t, 1, current.Remaining)
	require.Equal(t, 1, current.Areas[target.Area].Remaining)
	require.NotContains(t, current.Rows[0].Questions, dup.ID)
}
