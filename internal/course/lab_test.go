package course_test

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/course"
	"testing"
)

func TestLabBookmark(t *testing.T) {
	f := course.Frame{Label: "甲", Cells: []string{"一", "二"}, Focus: 1, Result: "已核", Note: "解释"}
	g := f
	g.Label = "乙"
	lab := course.Lab{Mode: "order", Columns: []string{"前", "后"}, Instruction: "排顺序", Frames: []course.Frame{f, g}}
	require.NoError(t, lab.Check())
	for _, b := range [][]int{nil, {2, 1, 2}, {1, 2, 1}} {
		require.True(t, lab.Accepts(b))
	}
	for _, b := range [][]int{{2, 1, 1}, {3, 2, 1}, {0}, {1, 1}, {2, 1, 3}} {
		require.False(t, lab.Accepts(b))
	}
	lab.Mode = "map"
	require.True(t, lab.Accepts([]int{1}))
	require.False(t, lab.Accepts([]int{1, 1}))
	lab.Frames[1].Focus = 3
	require.Error(t, lab.Check())
	lab.Frames[1] = g
	lab.Frames[1].Cells = []string{"", "二"}
	require.Error(t, lab.Check())
	lab.Mode = "unknown"
	require.Error(t, lab.Check())
	lab.Mode = "switch"
	lab.Frames = nil
	require.Error(t, lab.Check())
}
