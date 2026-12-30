package analyst_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
)

func TestEditionReconcilesPublicNumbers(t *testing.T) {
	s := analyst.PublicScope()
	for subject, groups := range map[string][]int{
		"K": {6, 8, 8, 8, 8, 9, 9, 9, 8, 6, 7, 6, 8},
		"C": {5, 5, 5, 4, 4, 6},
	} {
		for i, n := range groups {
			area := fmt.Sprintf("%s%d", subject, i+1)
			for j := 1; j <= n; j++ {
				ref := fmt.Sprintf("%d.%d", i+1, j)
				require.Len(t, s.ByRef(area, ref), 1, area+" / "+ref)
			}
		}
	}
	require.Len(t, s.ByRef("K17", "17"), 6)
	require.Equal(t, "16.3", s.ByRef("C1", "1.3")[0].Textbook)
	require.Len(t, s.Targets, 153)
	require.Empty(t, s.Check())
}

func TestEditionChangeKeepsUnrelatedResults(t *testing.T) {
	prior := analyst.PublicScope()
	next := analyst.PublicScope()
	next.Version = "exercise-v2"
	initial := next.Targets[0]
	next.Targets = append(next.Targets[1:],
		analyst.Target{ID: "new-graph", Area: "K17", Ref: "17", Goal: "复核割集", Textbook: "2.2.3"},
		analyst.Target{ID: "sub", Area: "K1", Ref: "1.2", Goal: "计算缺失开销", Textbook: "3.2"})
	delta := prior.Compare(next)
	require.ElementsMatch(t, []string{"new-graph", "sub"}, delta.Added)
	require.Equal(t, []string{initial.ID}, delta.Removed)
	require.Contains(t, delta.Split, "K1/1.2")
	require.Len(t, prior.Targets, 153)
	require.Len(t, prior.ByRef("K1", "1.2"), 1)
}
