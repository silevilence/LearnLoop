package analyst_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
)

func TestPublicLessons(t *testing.T) {
	lessons, err := analyst.Lessons()
	require.NoError(t, err)
	require.NotEmpty(t, lessons)
	seen := map[string]bool{}
	for _, l := range lessons {
		require.False(t, seen[l.ID])
		seen[l.ID] = true
		require.NoError(t, course.Validate(l), l.ID)
		require.NotNil(t, l.Lab, l.ID)
		require.NotEmpty(t, l.Body)
		require.Len(t, l.Questions, 7, l.ID)
		prompts := map[string]bool{l.Warmup.Prompt: true}
		for _, q := range l.Questions {
			require.NotEmpty(t, q.Source)
			require.False(t, prompts[q.Prompt], q.Prompt)
			prompts[q.Prompt] = true
			require.Equal(t, q.ID == "B", q.Correction)
			require.Len(t, q.Options, 4)
			require.Contains(t, q.Feedback[q.Answer], "判断正确")
			require.Contains(t, q.Focus[q.Answer], "lab:")
		}
	}
}

func TestSpotlightLabs(t *testing.T) {
	lessons, err := analyst.Lessons()
	require.NoError(t, err)
	for _, tc := range []struct {
		id           string
		frame, focus int
		cell, result string
	}{
		{"k1-2", 3, 3, "替换甲", "2 次未命中"},
		{"k2-2", 2, 1, "没有地址", "尚未到达应用"},
		{"k2-2", 4, 3, "无可用实例", "网关"},
		{"k3-4", 1, 2, "茶杯", "多对多"},
		{"k3-4", 2, 2, "？", "缺少订单号"},
		{"k4-7", 2, 3, "引用采购单", "分别负责"},
		{"k4-7", 3, 2, "审批缺失", "授权依据"},
		{"k5-7", 1, 3, "已取消", "允许取消"},
		{"k5-7", 3, 2, "直接取消", "禁止直接取消"},
		{"k6-3", 2, 2, "8 天", "工期 8 天"},
		{"k6-3", 4, 1, "9 天", "甲成为关键路径"},
		{"k7-4", 2, 1, "可批本人单", "冲突"},
		{"k7-4", 3, 1, "仍可查本人单", "保留查询"},
		{"k8-7", 1, 1, "90 万", "预算 10 万"},
		{"k8-7", 2, 2, "7 月", "超期"},
		{"k8-7", 4, 1, "80 万", "均可接受"},
		{"k9-8", 2, 2, "20 允许，21 拒绝", "地址不变"},
		{"k9-8", 3, 2, "11", "失效"},
		{"k10-6", 1, 2, "240 > 200", "响应超限"},
		{"k10-6", 3, 3, "99.99%", "未达标"},
		{"k11-5", 2, 3, "20 元", "接口不变"},
		{"k11-5", 3, 2, "额外输入", "检查接口"},
		{"k12-3", 1, 2, "真 → 加 2", "判定覆盖 50%"},
		{"k12-3", 3, 2, "真和假", "100%"},
		{"k13-7", 1, 2, "99", "未满足对账"},
		{"k13-7", 2, 3, "演练", "可切换"},
		{"k14-1", 1, 1, "4 < 5", "不兼容"},
		{"k14-1", 2, 3, "回归测试", "仍需验证"},
		{"k15-1", 1, 1, "缺少作者", "缺署名"},
		{"k15-1", 2, 2, "未列出处", "缺出处"},
		{"k15-1", 4, 3, "改写记录", "均已满足"},
		{"k16-1", 1, 3, "0 万元", "第 3 年末"},
		{"k16-1", 2, 4, "0 万元", "第 4 年末"},
		{"k17-1", 1, 3, "4 分钟", "4 分钟"},
		{"k17-1", 2, 3, "3 分钟", "3 分钟"},
		{"k18-1", 1, 3, "DNS", "address"},
		{"k18-1", 4, 3, "latency", "时间延迟"},
	} {
		t.Run(tc.id+"/"+strconv.Itoa(tc.frame), func(t *testing.T) {
			for _, l := range lessons {
				if l.ID == tc.id {
					require.GreaterOrEqual(t, len(l.Lab.Frames), tc.frame)
					f := l.Lab.Frames[tc.frame-1]
					require.Equal(t, tc.focus, f.Focus)
					require.Contains(t, f.Cells[tc.focus-1], tc.cell)
					require.Contains(t, f.Result, tc.result)
					return
				}
			}
			t.Fatal("missing lesson", tc.id)
		})
	}
}
