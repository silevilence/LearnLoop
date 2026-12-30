package analyst_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
)

func TestQuestionNumberIsNotItsData(t *testing.T) {
	key := func(prompt string) string { return analyst.StemKey("choice", "", prompt) }
	require.Equal(t, key("第12题： 依赖关系"), key("1.依赖关系"))
	require.NotEqual(t, key("1.5 倍"), key("2.5 倍"))
	require.NotEqual(t, key("第一台主机"), key("第二台主机"))
	require.NotEqual(t, key("同一题干"), analyst.StemKey("choice", "另一段材料", "同一题干"))
}
