package analyst

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestMockCaseBatches(t *testing.T) {
	scope := PublicScope()
	seen := map[string]bool{}
	for _, topic := range Topics() {
		seen[topic.Work.Brief] = true
	}
	for _, p := range PaperPlans() {
		for _, it := range p.Cases {
			t.Run(fmt.Sprintf("%s%d", p.Code, it.Number), func(t *testing.T) {
				require.NotNil(t, it.Work)
				w := *it.Work
				require.False(t, seen[w.Brief])
				seen[w.Brief] = true
				require.GreaterOrEqual(t, len(w.Trace), 3)
				for _, row := range w.Trace {
					require.NotEmpty(t, row.Label)
					require.NotEmpty(t, row.Actor)
					require.NotEmpty(t, row.Fact)
				}
				require.GreaterOrEqual(t, len(w.Items), 3)
				covered := map[string]bool{}
				ids := map[string]bool{}
				sum := 0
				for _, item := range w.Items {
					require.NotEmpty(t, item.Prompt)
					require.NotEmpty(t, item.Points)
					for _, pt := range item.Points {
						require.False(t, ids[pt.ID])
						ids[pt.ID] = true
						target, ok := scope.Lookup(pt.Target)
						require.True(t, ok)
						require.Equal(t, it.Target, target.Area)
						require.NotEmpty(t, pt.Reference)
						require.NotEmpty(t, pt.Name)
						require.Positive(t, pt.Score)
						covered[pt.Target] = true
						sum += pt.Score
					}
				}
				for _, id := range it.Rubrics {
					require.True(t, covered[id], id)
				}
				require.Equal(t, 25, sum)
			})
		}
	}
}
func TestMockCaseCombinations(t *testing.T) {
	for _, p := range PaperPlans() {
		for _, pick := range CaseCombinations() {
			total := 0
			for _, id := range pick {
				it := p.Cases[id-1]
				require.NotNil(t, it.Work)
				for _, item := range it.Work.Items {
					for _, pt := range item.Points {
						total += pt.Score
					}
				}
			}
			require.Equal(t, 75, total)
		}
	}
}
