package analyst_test

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"testing"
)

func TestPublishedScopeMapsSixExistingLessons(t *testing.T) {
	scope := analyst.PublicScope()
	groups := map[string]int{}
	for _, g := range scope.Areas {
		groups[g.Subject]++
	}
	require.Equal(t, map[string]int{"knowledge": 18, "case": 6, "essay": 9}, groups)
	for _, l := range course.Analyst() {
		topic, ok := scope.Lookup(l.ID)
		require.True(t, ok, l.ID)
		require.NotEmpty(t, topic.Goal)
		require.NotEmpty(t, topic.Textbook)
		require.NotEmpty(t, topic.Ref)
	}
	flow, _ := scope.Lookup("flow")
	require.Equal(t, "17", flow.Ref)
	require.Equal(t, "2.2.3", flow.Textbook)
	require.Equal(t, "2024-public.1", scope.Version)
	require.NotEmpty(t, scope.Sources)
	require.Empty(t, scope.Check())
	require.NotEmpty(t, scope.Pending["C1.2"])
	require.NotEmpty(t, scope.Pending["C1.3"])
	require.NotEmpty(t, scope.Pending["K17"])
}

func TestOutlineLocatesErrors(t *testing.T) {
	s := analyst.PublicScope()
	s.Targets[0].Needs = []string{s.Targets[1].ID}
	s.Targets[1].Needs = []string{s.Targets[0].ID}
	s.Targets[2].Goal = s.Targets[0].Goal
	s.Targets[3].Ref = ""
	s.Targets[4].Needs = []string{"absent"}
	s.Targets[5].Textbook = ""
	s.Targets = append(s.Targets, s.Targets[1])
	errors := s.Check()
	for _, id := range []string{s.Targets[0].ID, s.Targets[1].ID, s.Targets[2].ID, s.Targets[3].ID, s.Targets[4].ID, s.Targets[5].ID} {
		require.NotEmpty(t, errors[id], id)
	}
	require.Empty(t, analyst.PublicScope().Check())
}
