package analyst

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/course"
)

func TestMockChoiceBatches(t *testing.T) {
	all := PaperPlans()
	ls, err := PublishedLessons()
	require.NoError(t, err)
	stems := map[string]string{}
	for id, q := range course.PaperQuestions() {
		stems[QuestionKey(q)] = "短练" + id
	}
	for _, l := range ls {
		for _, q := range append(l.Questions, l.Warmup) {
			stems[QuestionKey(q)] = l.ID
		}
	}
	for _, p := range all {
		for i := 1; i <= 8; i++ {
			t.Run(fmt.Sprintf("%s%02d", p.Code, i), func(t *testing.T) {
				count := 0
				for _, it := range p.Choices {
					if it.Batch != i {
						continue
					}
					count++
					q := it.Choice
					require.NotNil(t, q, it.Number)
					require.Len(t, q.Options, 4)
					require.Len(t, q.Feedback, 4)
					require.Equal(t, it.Family, q.Family)
					require.NotEmpty(t, q.Explanation)
					require.NotEmpty(t, q.Source)
					require.GreaterOrEqual(t, q.Answer, 0)
					require.Less(t, q.Answer, 4)
					require.NotContains(t, stems, QuestionKey(*q), q.ID)
					stems[QuestionKey(*q)] = q.ID
					for _, s := range q.Feedback {
						require.Greater(t, len([]rune(s)), 3)
					}
				}
				require.Equal(t, min(10, 75-(i-1)*10), count)
			})
		}
	}
}
func TestMockSharedMaterialsRequired(t *testing.T) {
	for _, p := range PaperPlans() {
		require.Empty(t, CheckChoices(p))
		require.Len(t, p.Materials, 2)
		delete(p.Materials, p.Code+"-reading")
		issues := strings.Join(CheckChoices(p), "\n")
		for i := 71; i <= 75; i++ {
			require.Contains(t, issues, fmt.Sprintf("%s/综合%d", p.Code, i))
		}
	}
}
