package analyst

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAuditMaterialBoundaries(t *testing.T) {
	s := PublicScope()
	texts := Topics()
	require.Len(t, texts, 30)
	require.Empty(t, MaterialIssues(s, texts))
	t.Run("unrelated surplus", func(t *testing.T) {
		texts := Topics()
		texts[0] = texts[3]
		require.NotEmpty(t, MaterialIssues(s, texts)["C1"])
	})
	t.Run("lost reference", func(t *testing.T) {
		texts := Topics()
		texts[1].Work.Items[0].Points[0].Reference = ""
		require.NotEmpty(t, MaterialIssues(s, texts)["C1-b"])
	})
	t.Run("duplicate key", func(t *testing.T) {
		texts := Topics()
		texts[12].Work.Items[1].Points[0].ID = texts[12].Work.Items[0].Points[0].ID
		require.NotEmpty(t, MaterialIssues(s, texts)["E1-a"])
	})
	t.Run("unmapped addition", func(t *testing.T) {
		s.Targets = append(s.Targets, Target{ID: "c4-99", Area: "C4", Ref: "4.99"})
		require.NotEmpty(t, MaterialIssues(s, texts)["c4-99"])
	})
}
