package analyst

import "learnloop/internal/model"

func scenarioB3() model.Writing {
	return model.Writing{Title: "公共自行车的跨日计费报表", Brief: "服务商统计按还车时刻归属自然日的骑行分钟数，时区统一。每个行程编号只保留最高修订版本的完整记录，新版本可同时更正还车时刻和时长。12 月 30 日的运营快报在次日 00:05 封版，结算报表在次日 06:00 全量复核。下表是全部相关消息。旧汇总器只累加收到的时长，按到达日期分桶。", Trace: []model.Observation{
		{Label: "12-30 23:56", Actor: "行程 R1 版本 1", Fact: "还车 12-30 23:55，时长 18 分钟"},
		{Label: "12-30 23:58", Actor: "行程 R2 版本 1", Fact: "还车 12-30 23:57，时长 12 分钟"},
		{Label: "12-31 00:01", Actor: "行程 R1 版本 1", Fact: "重传，内容不变"},
		{Label: "12-31 00:03", Actor: "行程 R3 版本 1", Fact: "还车 12-30 23:59，时长 9 分钟"},
		{Label: "12-31 00:12", Actor: "行程 R2 版本 2", Fact: "更正还车为 12-31 00:02，时长 17 分钟"},
		{Label: "12-31 00:15", Actor: "行程 R1 版本 2", Fact: "还车时刻不变，更正为 20 分钟"},
	}, Items: []model.WrittenItem{
		part("按业务规则分别计算 12 月 30 日快报和结算结果，列出逐笔变化。",
			model.RubricPoint{ID: "mock-B3-1", Target: "c4-1", Score: 3, Name: "归属时点", Reference: "R3 虽次日到达但还车在 30 日且赶上封版。R1 重传不重复计算，快报为 18+12+9=39 分钟。"},
			model.RubricPoint{ID: "mock-B3-2", Target: "c4-4", Score: 3, Name: "修订差额", Reference: "结算中 R2 归到次日，扣除 12 分钟。R1 改为 20，增加 2 分钟，30 日结算为 29 分钟。"},
			model.RubricPoint{ID: "mock-B3-3", Target: "c4-4", Score: 2, Name: "跨日核对", Reference: "31 日应包含 R2 新版的 17 分钟，不能把 30 日原版本与新版本同时记入。"},
		),
		part("若改为分区流处理，如何保证修订重放、低版本迟到及跨日更正不造成重复累计？",
			model.RubricPoint{ID: "mock-B3-4", Target: "c4-3", Score: 4, Name: "版本状态", Reference: "按行程号管理最高版本、原归属日和贡献值。相同或较低版本直接忽略，同版本不同载荷单列核对。"},
			model.RubricPoint{ID: "mock-B3-5", Target: "c4-3", Score: 3, Name: "撤旧增新", Reference: "高版本到达先撤旧日期和旧贡献再加入新值，持久化版本进度与变更结果，失败重试不得重复冲销。"},
			model.RubricPoint{ID: "mock-B3-6", Target: "c4-1", Score: 2, Name: "迟到处理", Reference: "快报保留封版快照，封版后的修订进入更正流，仍能按事件时间调整结算。"},
		),
		part("设计次日批处理与对账流程，说明如何验证重算可以重复运行。",
			model.RubricPoint{ID: "mock-B3-7", Target: "c4-2", Score: 4, Name: "批流分工", Reference: "在线维护低延迟视图，批处理从可追溯明细中按编号选最新版本后按还车日重新聚合，不能先丢掉跨日记录。"},
			model.RubricPoint{ID: "mock-B3-8", Target: "c4-4", Score: 4, Name: "回归验收", Reference: "对同一截止时间重算两次，核对两天各自的行程集合、版本与合计。交换重传及低版本顺序，结果仍为 29 和 17。"},
		),
	}}
}
