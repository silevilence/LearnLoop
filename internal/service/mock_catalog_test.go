package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
	"testing"
)

func TestMockCatalogRecommendsUnseenFirst(t *testing.T) {
	tr := newTrial(t)
	tr.prepare()
	opts := tr.state.Simulation.Papers
	require.Len(t, opts, 2)
	require.Equal(t, "A", opts[0].Code)
	require.False(t, opts[0].Seen)
	plan, err := tr.repo.Study(t.Context(), tr.task)
	require.NoError(t, err)
	sheets := analyst.PaperPlans()
	plan.Data.Library = []model.LibraryItem{{Entry: model.LibraryEntry{Family: sheets[0].Choices[2].Family}}}
	plan.Revision++
	require.NoError(t, tr.repo.SaveStudy(t.Context(), plan))
	opts = tr.do(StudyCommand{}).Simulation.Papers
	require.Equal(t, "B", opts[0].Code)
	require.False(t, opts[0].Seen)
	require.True(t, opts[1].Seen)
	require.Contains(t, opts[1].Reason, "同源")
}
