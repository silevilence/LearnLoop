package analyst

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReleaseAudit(t *testing.T) {
	a, err := CurrentContent()
	require.NoError(t, err)
	r := a.Audit("2026-12-30")
	require.Empty(t, r.Unreviewed)
	require.Empty(t, r.Issues)
	require.Empty(t, r.Conflicts)
	require.True(t, r.PublicUsable)
	require.False(t, r.Complete)
	require.Equal(t, 153, r.Unverified)
	require.Len(t, r.ToVerify, 153)
	require.Equal(t, 115, r.Stock.Lessons)
	require.Equal(t, 805, r.Stock.Choices)
	require.Equal(t, 575, r.Stock.Variants)
	require.Equal(t, 12, r.Stock.Cases)
	require.Equal(t, 18, r.Stock.Essays)
	require.Equal(t, 150, r.Stock.MockChoices)
	require.Equal(t, 10, r.Stock.MockCases)
	require.Equal(t, 8, r.Stock.MockEssays)
	require.Len(t, r.Combinations, 12)
	for _, pick := range r.Combinations {
		require.Equal(t, 75, pick.Score)
	}
}
func TestReleaseMissingEveryTarget(t *testing.T) {
	a, err := CurrentContent()
	require.NoError(t, err)
	for _, target := range a.Scope.Targets {
		t.Run(target.ID, func(t *testing.T) {
			if strings.HasPrefix(target.Area, "K") {
				for i := range a.Lessons {
					l := &a.Lessons[i]
					if l.ID != target.ID {
						continue
					}
					original := l.Questions
					l.Questions = l.Questions[:len(l.Questions)-1]
					defer func() { l.Questions = original }()
					break
				}
			} else {
				for i := range a.Topics {
					topic := &a.Topics[i]
					if topic.Area != target.Area || topic.Guided {
						continue
					}
					for _, part := range topic.Work.Items {
						for j := range part.Points {
							pt := &part.Points[j]
							if pt.Target != target.ID {
								continue
							}
							old := pt.Reference
							pt.Reference = ""
							defer func() { pt.Reference = old }()
						}
					}
				}
			}
			rows := Worklist(a.Scope, a.Lessons, a.Topics)
			for _, row := range rows.Rows {
				if row.ID == target.ID {
					require.Positive(t, row.Remaining)
					return
				}
			}
			t.Fatal("缺目标")
		})
	}
}
func TestReleaseRejectsIncompleteAndUnreviewed(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(*Content)
		check string
	}{
		{"互动", func(a *Content) { a.Lessons[6].Lab = nil }, "missing"},
		{"订正用途", func(a *Content) { a.Lessons[6].Questions[1].Correction = false }, "missing"},
		{"未登记改动", func(a *Content) {
			a.Papers[0].Choices[0].Choice.Answer = (a.Papers[0].Choices[0].Choice.Answer + 1) % 4
		}, "unreviewed"},
		{"未审来源", func(a *Content) { v := a.Sources["studio"]; v.Reviewer = ""; a.Sources["studio"] = v }, "unreviewed"},
		{"候选来源", func(a *Content) { a.Papers[1].Essays[0].Origin = "private" }, "unreviewed"},
		{"选题不足", func(a *Content) { a.Papers[0].Essays = a.Papers[0].Essays[:3] }, "issue"},
		{"假装只有33个目标", func(a *Content) {
			keep := map[string]bool{}
			a.Scope.Targets = slices.DeleteFunc(a.Scope.Targets, func(x Target) bool {
				if keep[x.Area] {
					return true
				}
				keep[x.Area] = true
				return false
			})
		}, "issue"},
		{"选答少分", func(a *Content) { a.Papers[1].Cases[3].Work.Items[1].Points[0].Score-- }, "issue"},
		{"跨卷换序", func(a *Content) {
			b := a.Papers[1].Choices[1].Choice
			b.Prompt = "第 2 题 " + a.Papers[0].Choices[0].Choice.Prompt
			slices.Reverse(b.Options)
		}, "conflict"},
		{"日常与整卷同源", func(a *Content) { a.Lessons[6].Questions[2].Family = strings.ToLower(a.Papers[1].Cases[1].Family) }, "conflict"},
		{"跨卷共用材料", func(a *Content) { a.Papers[1].Choices[69].Choice.Material = a.Papers[0].Choices[69].Choice.Material }, "conflict"},
		{"案例换标题", func(a *Content) { a.Papers[1].Cases[1].Work.Brief = a.Topics[0].Work.Brief }, "conflict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, err := CurrentContent()
			require.NoError(t, err)
			tc.edit(&a)
			r := a.Audit("2026-12-30")
			require.False(t, r.Complete)
			require.False(t, r.PublicUsable)
			switch tc.check {
			case "issue":
				require.NotEmpty(t, r.Issues)
			case "conflict":
				require.NotEmpty(t, r.Conflicts)
			case "unreviewed":
				require.NotEmpty(t, r.Unreviewed)
			case "missing":
				require.Positive(t, r.Remaining)
			}
		})
	}
}
