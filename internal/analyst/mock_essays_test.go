package analyst

import (
	"fmt"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestMockEssayBatches(t *testing.T) {
	titles := map[string]bool{}
	for _, it := range Topics() {
		titles[it.Title] = true
	}
	scope := PublicScope()
	for _, p := range PaperPlans() {
		for _, it := range p.Essays {
			t.Run(fmt.Sprintf("%s%d", p.Code, it.Number), func(t *testing.T) {
				require.NotNil(t, it.Work)
				w := it.Work
				require.False(t, titles[w.Title])
				titles[w.Title] = true
				require.NotEmpty(t, w.Brief)
				require.NotEmpty(t, it.Example)
				require.Len(t, w.Items, 1)
				require.Len(t, w.Items[0].Points, 5)
				sum := 0
				for i, pt := range w.Items[0].Points {
					require.Equal(t, it.Rubrics[i], pt.ID)
					require.Contains(t, w.Items[0].Prompt, fmt.Sprintf("（%d）", i+1))
					target, ok := scope.Lookup(pt.Target)
					require.True(t, ok)
					require.Equal(t, it.Target, target.Area)
					require.False(t, strings.Contains(w.Brief+w.Items[0].Prompt, pt.Reference))
					require.NotEmpty(t, pt.Reference)
					sum += pt.Score
				}
				require.Equal(t, 75, sum)
			})
		}
	}
}

func TestMockWritingReadiness(t *testing.T) {
	p := PaperPlans()[0]
	require.Empty(t, CheckWritings(p))
	p.Cases[0].Work.Trace = nil
	p.Cases[1].Work.Items[0].Points[0].Target = "e3"
	p.Essays[0].Example = ""
	p.Essays[1].Work.Items[0].Points[1].Score = 0
	p.Essays[2].Work.Items[0].Points[0].Reference = ""
	p.Essays[3].Work = nil
	got := strings.Join(CheckWritings(p), "\n")
	for _, loc := range []string{"A/案例1", "A/案例2", "A/论文1", "A/论文2", "A/论文3", "A/论文4"} {
		require.Contains(t, got, loc)
	}
}
