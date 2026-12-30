package analyst

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"strings"
	"testing"
)

func TestPaperPlansIndependentAndComplete(t *testing.T) {
	plans := PaperPlans()
	r := ExamBatches()[0]
	require.Len(t, plans, 2)
	require.Empty(t, CheckPlans(plans, r, nil))
	covered := map[string]bool{}
	for _, p := range plans {
		require.Len(t, p.Choices, 75)
		require.Len(t, p.Cases, 5)
		require.Len(t, p.Essays, 4)
		require.Len(t, CaseCombinations(), 6)
		for _, q := range p.Choices {
			covered[q.Target] = true
		}
		for _, pick := range CaseCombinations() {
			n := 0
			for _, k := range pick {
				n += p.Cases[k-1].Max
			}
			require.Equal(t, 75, n)
		}
	}
	require.Len(t, covered, 115)
	for _, test := range []struct {
		want string
		edit func([]model.PaperSet)
	}{
		{"A/案例", func(ps []model.PaperSet) { ps[0].Cases = ps[0].Cases[:4] }},
		{"B/论文4", func(ps []model.PaperSet) { ps[1].Essays[3].Max-- }},
		{"B/综合2", func(ps []model.PaperSet) { ps[1].Choices[1].Family = ps[0].Choices[1].Family }},
		{"A/案例3", func(ps []model.PaperSet) { ps[0].Cases[2].Max-- }},
	} {
		ps := PaperPlans()
		test.edit(ps)
		require.Contains(t, strings.Join(CheckPlans(ps, r, nil), "/"), test.want)
	}
	require.Contains(t, strings.Join(CheckPlans(plans, r, []string{plans[0].Choices[0].Family}), "/"), "A/综合1")
}
