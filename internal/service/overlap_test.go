package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// Synthetic data only. The counts model the two observed candidate papers.
func TestBankDetectsCrossPaperOverlap(t *testing.T) {
	tr := newTrial(t)
	counts := map[string]int{}
	for paper := 0; paper < 2; paper++ {
		batch := make([]BankInput, 0, 82)
		for j := 1; j <= 75; j++ {
			n := j
			if paper == 1 && j > 24 {
				n += 51
			}
			q := authorSample().Questions[0]
			q.Source = "自编重叠样本"
			q.Location = "body"
			q.Prompt = fmt.Sprintf("%d.计算 %d 与 2 的和", j, n)
			answer := 0
			q.Options = []string{fmt.Sprint(n + 2), fmt.Sprint(n + 1)}
			if paper == 1 {
				q.Prompt = fmt.Sprintf("第 %d 题：计算%d与2的和", 76-j, n)
				q.Options[0], q.Options[1] = q.Options[1], q.Options[0]
				answer = 1
			}
			q.Answer = &answer
			batch = append(batch, BankInput{Lesson: "db", Kind: "choice", DraftQuestion: q})
		}
		for _, kind := range []string{"case", "essay"} {
			for i := 1; i <= map[string]int{"case": 3, "essay": 4}[kind]; i++ {
				item := trialBrief()
				item.Kind = kind
				item.Prompt = fmt.Sprintf("试题%d：改进第 %d 步", i+paper, i)
				batch = append(batch, item)
			}
		}
		require.Len(t, batch, 82)
		for _, r := range tr.do(StudyCommand{Action: "previewBank", Bank: batch}).Preview {
			if r.Problem == "" {
				counts[r.Kind]++
			} else {
				require.Contains(t, r.Problem, "相同材料")
			}
		}
		tr.do(StudyCommand{Action: "importBank", Bank: batch, Confirmed: true})
	}
	require.Equal(t, map[string]int{"choice": 126, "case": 3, "essay": 4}, counts)
	require.Equal(t, []int{24, 7, 4}, []int{150 - counts["choice"], 10 - counts["case"], 8 - counts["essay"]})
	require.Len(t, tr.state.Library, 133)
}
