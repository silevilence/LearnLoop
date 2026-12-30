package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
)

func TestWebCaseSeparatesMissingEvidence(t *testing.T) {
	tr := newTrial(t)
	event := StudyCommand{Action: "startTopic", Lesson: "C1-a", Kind: "case"}
	tr.reject(event)
	v := tr.do(StudyCommand{Action: "prepare"})
	require.GreaterOrEqual(t, len(v.Topics), 2)
	w := tr.do(event).Writings[0]
	require.Equal(t, "订单超卖", w.Title)
	require.GreaterOrEqual(t, len(w.Trace), 4)
	tr.reject(event)
	texts := make([]string, len(w.Items))
	for j, i := range w.Items {
		require.Empty(t, i.Points)
		texts[j] = "加锁"
	}
	w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: texts}).Writings[0]
	total := 0
	for _, item := range w.Items {
		for _, point := range item.Points {
			total += point.Score
		}
	}
	require.Equal(t, 25, total)
	for _, p := range []string{"c1-1", "c1-2", "c1-5"} {
		tr.do(StudyCommand{Action: "rate", Attempt: w.ID, Point: p, Mark: "missed"})
	}
	v = tr.do(StudyCommand{Action: "rewrite", Attempt: w.ID, Point: "c1-2"})
	require.Equal(t, "c1-2", v.Writings[0].Focus)
	require.Len(t, v.Writings[0].Items, 1)
	require.Equal(t, w.Trace, v.Writings[0].Trace)
	require.Equal(t, "加锁", v.Writings[1].Items[0].Text)
	require.Equal(t, "限额预约", tr.do(StudyCommand{Action: "startTopic", Lesson: "C1-b", Kind: "case"}).Writings[0].Title)
}

func TestScenarioMaterials(t *testing.T) {
	tr := newTrial(t)
	v := tr.do(StudyCommand{Action: "prepare"})
	for _, pair := range []struct{ area, first, second, focus string }{
		{"C1", "订单超卖", "限额预约", "适用范围"},
		{"C2", "采集任务超时", "缓冲区积压", "截止时间"},
		{"C3", "弱网下重复提交", "双端离线改派", "去重依据"},
		{"C4", "迟到事件与统计偏差", "批处理补算", "迟到识别"},
		{"C5", "订单与库存不一致", "消息重复投递", "幂等条件"},
		{"C6", "传感与控制延迟", "传感数据丢失", "验证方法"},
	} {
		t.Run(pair.area, func(t *testing.T) {
			var all []model.Writing
			for _, info := range v.Topics {
				if info.Area != pair.area {
					continue
				}
				w := tr.do(StudyCommand{Action: "startTopic", Kind: "case", Lesson: info.ID}).Writings[0]
				require.GreaterOrEqual(t, len(w.Items), 2)
				require.NotEmpty(t, w.Trace)
				texts := make([]string, len(w.Items))
				for j := range texts {
					texts[j] = "独立作答"
				}
				w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: texts}).Writings[0]
				total := 0
				seen := map[string]bool{}
				for _, item := range w.Items {
					require.NotEmpty(t, item.Points)
					for _, p := range item.Points {
						require.NotEmpty(t, p.Reference)
						require.NotEmpty(t, p.Target)
						require.False(t, seen[p.ID])
						seen[p.ID] = true
						total += p.Score
					}
				}
				require.Equal(t, 25, total)
				all = append(all, w)
			}
			require.Len(t, all, 2)
			require.Equal(t, pair.first, all[0].Title)
			require.Equal(t, pair.second, all[1].Title)
			require.NotEqual(t, all[0].Brief, all[1].Brief)
			found := false
			for _, item := range all[0].Items {
				for _, p := range item.Points {
					if p.Name != pair.focus {
						continue
					}
					found = true
					tr.do(StudyCommand{Action: "rate", Attempt: all[0].ID, Point: p.ID, Mark: "missed"})
					practice := tr.do(StudyCommand{Action: "rewrite", Attempt: all[0].ID, Point: p.ID}).Writings[0]
					require.Equal(t, p.ID, practice.Focus)
					require.Len(t, practice.Items, 1)
				}
			}
			require.True(t, found, pair.focus)
		})
	}
}
