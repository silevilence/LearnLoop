package analyst_test

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"testing"
)

func TestSourceUsageIsExplicit(t *testing.T) {
	day := "2026-12-30"
	records := analyst.Sources()
	require.True(t, records["studio"].Publishable(day))
	require.Equal(t, "community", records["collector"].Parent)
	for _, id := range []string{"book", "recall", "collector", "community", "private", "draft", "licensed"} {
		require.False(t, records[id].Publishable(day), id)
	}
	s := records["licensed"]
	s.Reviewer = "复核样本"
	s.Permission = "许可样本，含题图及解析"
	s.Location = "题包第 1 项"
	s.Release = "learnloop"
	s.Until = "2026-12-31"
	require.True(t, s.Publishable(day))
	require.False(t, s.Publishable("2027-01-01"))
	s.Kind = "private"
	require.False(t, s.Publishable(day))
	s.Kind = "licensed"
	s.Release = "task"
	require.False(t, s.Publishable(day))
}
