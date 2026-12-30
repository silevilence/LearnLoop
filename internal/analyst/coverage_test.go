package analyst

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/course"
	"slices"
	"strings"
	"testing"
)

func TestAllInteractiveLessons(t *testing.T) {
	ls, err := PublishedLessons()
	require.NoError(t, err)
	s := PublicScope()
	report := Worklist(s, ls, Topics())
	for _, r := range report.Rows {
		if !strings.HasPrefix(r.Target.Area, "K") {
			continue
		}
		t.Run(r.Target.Area+"/"+r.ID, func(t *testing.T) {
			require.True(t, r.Learnable, r.Target.Goal)
			require.True(t, r.Practice, r.Gaps)
			require.Contains(t, r.Questions, "A")
			require.Contains(t, r.Questions, "B")
			idx := slices.IndexFunc(s.Targets, func(x Target) bool { return x.ID == r.ID })
			require.GreaterOrEqual(t, idx, 0)
			for _, l := range ls {
				if l.ID != r.ID {
					continue
				}
				if l.Kind != "scene" {
					return
				}
				require.NotNil(t, l.Lab)
				require.NotEqual(t, l.Lab.Frames[0].Cells, l.Lab.Frames[1].Cells)
				require.Len(t, l.Questions, 7)
				for _, q := range l.Questions {
					require.NotEmpty(t, q.Explanation)
					require.Len(t, q.Focus, len(q.Options))
					require.NotEmpty(t, q.Focus[q.Answer])
				}
				return
			}
			t.Fatal("missing interactive lesson")
		})
	}
}

func TestReviewOldLessonsAndRejectInvalidFeedback(t *testing.T) {
	ls, err := PublishedLessons()
	require.NoError(t, err)
	s := PublicScope()
	s.Targets = s.Targets[:6]
	for _, x := range Inventory(s, ls, nil) {
		require.True(t, x.Learnable && x.Practice, x.ID)
	}
	for i := range ls {
		if ls[i].ID == "dfd" {
			ls[i].Questions[0].Focus[1] = ""
		}
	}
	for _, x := range Inventory(s, ls, nil) {
		require.Equal(t, x.ID != "dfd", x.Practice)
	}
}

func TestIndependentConditionsTravelWithQuestion(t *testing.T) {
	ls, err := Lessons()
	require.NoError(t, err)
	for _, tc := range []struct{ id, key string }{{"k11-2", "500"}, {"k7-5", "60"}, {"k15-2", "7 月"}, {"k17-3", "甲"}, {"k7-7", "独立"}} {
		t.Run(tc.id, func(t *testing.T) {
			for _, l := range ls {
				if l.ID != tc.id {
					continue
				}
				for _, q := range l.Questions {
					require.Contains(t, q.Material, tc.key, q.ID)
				}
				return
			}
			t.Fatal("lesson missing")
		})
	}
}

func TestFiveFreshVariantsForEachTarget(t *testing.T) {
	ls, err := PublishedLessons()
	require.NoError(t, err)
	require.Len(t, ls, 115)
	s := PublicScope()
	p := Worklist(s, ls, Topics())
	require.Zero(t, p.MissingVariants)
	for _, row := range p.Rows {
		if !strings.HasPrefix(row.Target.Area, "K") {
			continue
		}
		require.Equal(t, 5, row.Variants, row.ID)
		require.Len(t, row.Questions, 7, row.ID)
	}
	for _, l := range ls {
		require.NoError(t, course.Validate(l))
	}
}
