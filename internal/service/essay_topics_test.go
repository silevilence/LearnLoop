package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/model"
	"testing"
	"time"
)

func TestEssayTopics(t *testing.T) {
	for _, pair := range []struct{ area, first, second, check1, check2 string }{
		{"E1", "需求变化下的范围决策", "迭代交付与验收", "项目动作", "实际结果"},
		{"E2", "订单数据模型取舍", "历史订单迁移", "约束依据", "对账证据"},
		{"E3", "网络容量规划", "故障切换与业务可用性", "规模依据", "验证指标"},
		{"E4", "权限治理与审计", "恢复演练与业务连续性", "风险依据", "验证结果"},
		{"E5", "异构接口改造", "跨系统一致性", "异常处理", "补偿边界"},
		{"E6", "库存协同与周转改善", "订单履约与服务水平", "业务效果", "履约成效"},
		{"E7", "分批上线与切换", "跨部门推广与培训", "个人职责", "团队分工"},
		{"E8", "开源组件选型", "开源版本替换", "比较过程", "替代方案"},
		{"E9", "新技术引入决策", "技术试点复盘", "项目决策", "效果证据"},
	} {
		t.Run(pair.area, func(t *testing.T) {
			tr := newTrial(t)
			v := tr.do(StudyCommand{Action: "prepare"})
			var all []model.Writing
			for _, info := range v.Topics {
				if info.Area != pair.area {
					continue
				}
				ev := StudyCommand{Action: "startTopic", Lesson: info.ID, Kind: "essay", Minutes: 90}
				w := tr.do(ev).Writings[0]
				require.Positive(t, w.Deadline)
				require.Empty(t, w.Items[0].Points)
				require.Len(t, w.Items, 1)
				tr.reject(ev)
				w = tr.do(StudyCommand{Action: "handIn", Attempt: w.ID, Texts: []string{"概念定义"}}).Writings[0]
				all = append(all, w)
			}
			require.Len(t, all, 2)
			require.Equal(t, pair.first, all[0].Title)
			require.Equal(t, pair.second, all[1].Title)
			require.NotEqual(t, all[0].Brief, all[1].Brief)
			for idx, w := range all {
				pts := w.Items[0].Points
				require.Len(t, pts, 5)
				target := []string{pair.check1, pair.check2}[idx]
				matched := ""
				total := 0
				for _, pt := range pts {
					require.NotEmpty(t, pt.Reference)
					require.NotEmpty(t, pt.Target)
					require.Empty(t, pt.Mark)
					total += pt.Score
					if pt.Name == target {
						matched = pt.ID
					}
				}
				require.Equal(t, 75, total)
				require.NotEmpty(t, matched)
				tr.do(StudyCommand{Action: "rate", Attempt: w.ID, Point: matched, Mark: "missed"})
				child := tr.do(StudyCommand{Action: "rewrite", Attempt: w.ID, Point: matched}).Writings[0]
				require.Equal(t, matched, child.Focus)
				require.Contains(t, child.Items[0].Prompt, target)
				require.Equal(t, "概念定义", child.Items[0].Text)
				copy := tr.do(StudyCommand{Action: "newDraft", Attempt: w.ID}).Writings[0]
				require.Equal(t, 2, copy.Version)
				require.Equal(t, w.Title, copy.Title)
				require.Equal(t, w.ID, copy.Parent)
			}
		})
	}
}

func TestEssayTopicFormatsAndClock(t *testing.T) {
	tr := newTrial(t)
	tr.do(StudyCommand{Action: "prepare"})
	ev := StudyCommand{Action: "startTopic", Lesson: "E1-a", Kind: "case"}
	tr.reject(ev)
	ev.Kind = "outline"
	outline := tr.do(ev).Writings[0]
	require.Len(t, outline.Items, 5)
	ev.Kind = "paragraph"
	segment := tr.do(ev).Writings[0]
	require.Len(t, segment.Items, 1)
	require.Zero(t, segment.Deadline)
	ev.Kind = "essay"
	tr.reject(ev)
	ev.Minutes = 241
	tr.reject(ev)
	ev.Minutes = 1
	full := tr.do(ev).Writings[0]
	tr.reject(StudyCommand{Action: "startTopic", Lesson: "E1-b", Kind: "essay", Minutes: 1})
	tr.reject(StudyCommand{Action: "startWriting", Kind: "essay", Minutes: 1})
	tr.do(StudyCommand{Action: "saveWriting", Attempt: full.ID, Texts: []string{"保存的文章"}})
	tr.day = tr.day.Add(time.Minute)
	require.NotEmpty(t, tr.do(StudyCommand{}).Writings[0].Submitted)
}
