package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
	"testing"
)

func TestRewriteEachPublishedPoint(t *testing.T) {
	checked := 0
	for _, info := range analyst.Topics() {
		w := info.Work
		if w.Kind == analyst.Essay {
			w = analyst.Manuscript(w, false)
		}
		w.ID = "parent"
		w.Submitted = "2026-12-30"
		for i := range w.Items {
			w.Items[i].Text = "原文"
		}
		for i, item := range w.Items {
			for _, point := range item.Points {
				d := model.StudyData{Writings: []model.Writing{w}}
				c := StudyCommand{Action: "rate", Point: point.ID, Mark: "missed"}
				require.NoError(t, markWriting(&d, &d.Writings[0], c))
				c.Action = "rewrite"
				require.NoError(t, markWriting(&d, &d.Writings[0], c), info.ID)
				next := d.Writings[0]
				require.Equal(t, w.MaterialID, next.MaterialID)
				require.Len(t, next.Items, 1)
				require.Len(t, next.Items[0].Points, 1)
				require.Equal(t, point.ID, next.Items[0].Points[0].ID)
				require.Empty(t, next.Items[0].Points[0].Mark)
				require.Contains(t, next.Items[0].Prompt, point.Name)
				require.Equal(t, item.Prompt, d.Writings[1].Items[i].Prompt)
				require.Error(t, markWriting(&d, &d.Writings[1], c))
				checked++
			}
		}
	}
	require.Equal(t, 148, checked)
}
