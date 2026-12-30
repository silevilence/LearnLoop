package analyst

import "learnloop/internal/model"

func scenarioA5() model.Writing {
	return model.Writing{Title: "互动沙盘的光照跟随", Brief: "展厅沙盘根据游客移开遮挡后的照度，自动调节投影亮度。给定试验要求是从照度变化到执行器首次完成亮度调整不超过 200 毫秒。传感器每 80 毫秒采样，上行延迟为 10 至 40 毫秒，云端排队及计算为 15 至 65 毫秒，下行最多 30 毫秒，执行器动作耗时 20 毫秒。各段串行，最大延迟可同时出现。下表为一次带时间戳的实测，设备时钟已同步。", Trace: []model.Observation{
		{Label: "0 ms", Actor: "采样器", Fact: "采样完成，游客紧接着移开遮挡"},
		{Label: "80 ms", Actor: "传感器", Fact: "采到新的照度值"},
		{Label: "120 ms", Actor: "云端入口", Fact: "收到数据"},
		{Label: "185 ms", Actor: "计算服务", Fact: "发出新亮度指令"},
		{Label: "215 ms", Actor: "投影端", Fact: "收到指令"},
		{Label: "235 ms", Actor: "投影端", Fact: "动作完成"},
	}, Items: []model.WrittenItem{
		part("说明被控对象、反馈量和控制目标。画出从测量到下一次测量的闭环，标明三类节点各自的职责。",
			model.RubricPoint{ID: "mock-A5-1", Target: "c6-1", Score: 3, Name: "物理量与目标", Reference: "对象是投影覆盖的沙盘区域，观测实际照度，调节投影亮度使实际值接近目标并满足响应时限。"},
			model.RubricPoint{ID: "mock-A5-2", Target: "c6-2", Score: 3, Name: "反馈链", Reference: "照度传感器到控制器，控制器比较目标并输出指令，执行器改变现场照度，传感器再次测量实际结果。"},
			model.RubricPoint{ID: "mock-A5-3", Target: "c6-3", Score: 2, Name: "职责划分", Reference: "感知节点采集标时，计算节点决策，执行节点调节投影。能标出通信连接和物理反馈。"},
		),
		part("根据表格分解耗时并判断是否达标。保持其他上界不变，只调采样周期时周期最长可设为多少？",
			model.RubricPoint{ID: "mock-A5-4", Target: "c6-5", Score: 3, Name: "通信定位", Reference: "上行 40 毫秒，下行 30 毫秒，合计 70 毫秒。云端等待和计算的 65 毫秒不能算作链路延迟。"},
			model.RubricPoint{ID: "mock-A5-5", Target: "c6-4", Score: 4, Name: "最坏时延", Reference: "采样等待最多接近 80 毫秒，总上界为 80+40+65+30+20=235 毫秒，比要求长 35 毫秒，不能保证通过。"},
			model.RubricPoint{ID: "mock-A5-6", Target: "c6-4", Score: 2, Name: "可用周期", Reference: "其余环节上界共 155 毫秒，留给采样的时间为 45 毫秒，周期应不大于 45 毫秒。"},
		),
		part("假定边缘计算及其本地链路合计最多 25 毫秒。提出改造并设计一组覆盖网络波动的闭环验收。",
			model.RubricPoint{ID: "mock-A5-7", Target: "c6-3", Score: 3, Name: "边缘路径", Reference: "将快速调节放在边缘，云端异步统计。沿用原采样时最大为 80+25+20=125 毫秒，本地路径满足时限。"},
			model.RubricPoint{ID: "mock-A5-8", Target: "c6-6", Score: 3, Name: "回放与观测", Reference: "在采样刚结束后改变遮挡，施加高延迟、丢包及恢复，记录物理改变到动作完成的时间，逐次检查 200 毫秒门槛。"},
			model.RubricPoint{ID: "mock-A5-9", Target: "c6-6", Score: 2, Name: "实际反馈", Reference: "核查下一次照度反馈是否向目标移动，旧云端指令延迟到达不得覆盖最新动作，不能只根据已发出命令判定效果。"},
		),
	}}
}
