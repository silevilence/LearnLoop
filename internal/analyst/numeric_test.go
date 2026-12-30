package analyst

import (
	"fmt"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestMockNumericAndReadingKeys(t *testing.T) {
	ps := PaperPlans()
	for _, p := range ps {
		counts := [4]int{}
		for _, it := range p.Choices {
			counts[it.Choice.Answer]++
		}
		for _, n := range counts {
			require.InDelta(t, 18.75, n, 1)
		}
	}
	best := 0
	for x := 0; x <= 4; x++ {
		for y := 0; y <= 4; y++ {
			if 2*x+y <= 8 && x+2*y <= 8 {
				best = max(best, 5*x+4*y)
			}
		}
	}
	require.Equal(t, 23, best)
	// Enumerate the feasible path flows and independent single-path costs.
	sent := 0
	for u := 0; u <= 4; u++ {
		for v := 0; v <= 6; v++ {
			for cross := 0; cross <= 3; cross++ {
				if u+cross <= 8 && v+cross <= 7 {
					sent = max(sent, u+v+cross)
				}
			}
		}
	}
	a := map[int]string{
		5: fmt.Sprintf("%.2f 秒", 5.0*8/20+0.04), 28: fmt.Sprint(4+5-6, " 天"), 29: fmt.Sprintf("%s%d 万元、+%d 万元", "−", 90-81, 81-75),
		34: fmt.Sprintf("%.4f", (1-(1-0.9)*(1-0.9))*0.98),
		60: fmt.Sprintf("%.2f%%", (1-43.2/(30*24*60))*100), 65: fmt.Sprintf("%.1f 年", 84.0/24),
		66: fmt.Sprint(-10*2/10+20*5/10+50*3/10, " 万元"), 67: "甲 3 件、乙 2 件",
		68: fmt.Sprint(sent, " 件"), 69: fmt.Sprint(min(4+5, 2+8, 4+1+8)), 70: fmt.Sprint(1 + 2 + min(5, 8)),
		71: "DNS", 72: "transaction", 73: "roll back", 74: "unit", 75: "regressions",
	}
	b := map[int]string{
		2: fmt.Sprint(2048 - 24), 5: fmt.Sprint((3+1)*8/8, " 秒"), 36: fmt.Sprintf("%.5f", 0.99*0.98*0.95),
		67: fmt.Sprint((100 + 110 + 120) / 3), 68: fmt.Sprint(3+max(5, 4)+2, " 天"), 69: fmt.Sprintf("%.3f、%.3f", 42.0/45, 42.0/48),
		70: "第 3 年末", 71: "UDP", 72: "TCP", 73: "index", 74: "static", 75: "integration",
	}
	for i, keys := range []map[int]string{a, b} {
		for n, want := range keys {
			q := ps[i].Choices[n-1].Choice
			require.Equal(t, want, q.Options[q.Answer], q.ID)
		}
	}
}
