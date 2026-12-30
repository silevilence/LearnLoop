package analyst

import "learnloop/internal/model"

func scenarioA3() model.Writing {
	return model.Writing{Title: "城市示范馆入场屏", Brief: "展馆每十分钟显示一次各区入场人次。业务按刷卡时间划窗，以设备号和本地事件号组合作为唯一事件。在线屏在窗口结束后 2 分钟封版，次日账单按完整原始数据重算。表中列出唯一需要处理的数据，所有事件均来自同一区。统计窗口从 09:00（含）到 09:10（不含），设备时间已校准。", Trace: []model.Observation{
		{Label: "09:03 到达", Actor: "闸机 M", Fact: "事件 701，刷卡 09:02"},
		{Label: "09:04 到达", Actor: "闸机 N", Fact: "事件 701，刷卡 09:03"},
		{Label: "09:09 到达", Actor: "闸机 M", Fact: "重传事件 701，刷卡 09:02"},
		{Label: "09:11 到达", Actor: "闸机 M", Fact: "事件 702，刷卡 09:10"},
		{Label: "09:11 到达", Actor: "闸机 N", Fact: "事件 702，刷卡 09:09"},
		{Label: "09:15 到达", Actor: "闸机 N", Fact: "事件 703，刷卡 09:07"},
	}, Items: []model.WrittenItem{
		part("给出该窗口封版的人次和次日账单人次。列出使两个结果不同的事件，说明每个边界的处理。",
			model.RubricPoint{ID: "mock-A3-1", Target: "c4-1", Score: 3, Name: "窗口归属", Reference: "按刷卡时间而非到达时间分组。M 的 702 恰在右边界，进入后一窗口。N 的 702 虽延迟但在 09:12 前抵达。"},
			model.RubricPoint{ID: "mock-A3-2", Target: "c4-3", Score: 2, Name: "组合去重", Reference: "M 的 701 重传仅计一次，N 的同号事件属于另一设备，应另计一次。"},
			model.RubricPoint{ID: "mock-A3-3", Target: "c4-4", Score: 4, Name: "结果核对", Reference: "在线包括 M701、N701、N702，共 3 人次。次日补入 N703，共 4 人次，差额仅来自超出等待期的一条记录。"},
		),
		part("设计在线流、原始存储和次日重算的分工。要求现场查询延迟低，同时保留可核对的证据。",
			model.RubricPoint{ID: "mock-A3-4", Target: "c4-2", Score: 3, Name: "在线路径", Reference: "流处理按业务时间分区聚合并维护去重状态，在 09:12 封版。封版后到达的事件进迟到记录，不静默覆盖原屏数据。"},
			model.RubricPoint{ID: "mock-A3-5", Target: "c4-2", Score: 3, Name: "离线路径", Reference: "原始层保留到达与刷卡时间、标识和原始载荷。次日按同一窗口定义扫描、去重及重算。"},
			model.RubricPoint{ID: "mock-A3-6", Target: "c4-3", Score: 3, Name: "重复重算", Reference: "结果按区域、窗口与版本唯一写入，重跑替换同版结果或生成可比较的新版本，不能累加历史聚合。"},
		),
		part("后续某日在线屏比账单多 20 人次。设计可把原因定位到事件的排查和回归办法。",
			model.RubricPoint{ID: "mock-A3-7", Target: "c4-4", Score: 4, Name: "差集证据", Reference: "固定同一统计截点和版本，比较两侧唯一事件集合的双向差集，按设备核对漏数、重复和窗口偏移。"},
			model.RubricPoint{ID: "mock-A3-8", Target: "c4-3", Score: 3, Name: "回放检查", Reference: "用乱序、重传、跨设备同号和右边界样本重复回放。封版与重算结果应分别符合预期，多次运行保持不变。"},
		),
	}}
}
