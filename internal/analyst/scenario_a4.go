package analyst

import "learnloop/internal/model"

func scenarioA4() model.Writing {
	return model.Writing{Title: "研学活动的跨服务取消", Brief: "报名、车票和积分三个服务各有独立数据库。报名成功前先锁定车位并冻结积分，任一失败须恢复已经占用的资源。事件总线至少投递一次，不保证不同分区间有序。活动号 L9 下每次报名有独立业务号，已取消报名不可自动恢复。当前实现将超时一律视为失败，补偿操作只按会员号执行。", Trace: []model.Observation{
		{Label: "14:00:00", Actor: "报名服务", Fact: "为业务 R8 建立处理中记录"},
		{Label: "14:00:01", Actor: "车票服务", Fact: "锁定车位 V3，发出锁定成功"},
		{Label: "14:00:02", Actor: "积分服务", Fact: "冻结 300 积分，本地已提交，响应延迟"},
		{Label: "14:00:05", Actor: "报名服务", Fact: "等待超时，标记取消并只通知车票解锁"},
		{Label: "14:00:06", Actor: "总线", Fact: "解锁消息到达两次"},
		{Label: "14:00:09", Actor: "报名服务", Fact: "收到迟到的积分冻结成功消息"},
	}, Items: []model.WrittenItem{
		part("画出服务与数据归属，指出表中至少两处不能用报名库本地事务解决的风险。",
			model.RubricPoint{ID: "mock-A4-1", Target: "c5-1", Score: 3, Name: "数据边界", Reference: "报名库管业务状态，车票库管车位持有记录，积分库管冻结与余额，跨服务通过接口或事件协作。"},
			model.RubricPoint{ID: "mock-A4-2", Target: "c5-2", Score: 3, Name: "未知结果", Reference: "响应延迟时积分冻结已经提交，报名方的本地取消无法回滚积分库，可能留下长期冻结。"},
			model.RubricPoint{ID: "mock-A4-3", Target: "c5-2", Score: 2, Name: "补偿冲突", Reference: "重复释放可能多返车位。仅用会员号还可能错误释放同一会员另一笔报名的资源。"},
		),
		part("给出改造后的取消状态机和补偿机制，说明如何应对晚到成功消息和重复解锁。",
			model.RubricPoint{ID: "mock-A4-4", Target: "c5-3", Score: 4, Name: "取消流程", Reference: "把超时结果标为待核实，以报名业务号查询两个资源的状态。对确认成功的资源分别发起补偿，全部完成后进入已取消。"},
			model.RubricPoint{ID: "mock-A4-5", Target: "c5-3", Score: 3, Name: "迟到事件", Reference: "取消中或已取消收到晚到成功只能触发核对与对应释放，不能直接改回成功。失败可重试，超过限制转人工。"},
			model.RubricPoint{ID: "mock-A4-6", Target: "c5-4", Score: 3, Name: "幂等保护", Reference: "按业务号、资源标识和操作种类登记补偿，状态从持有改为已释放与返还资源在同一事务中完成，重复请求返回原结果。"},
		),
		part("写出故障注入序列，说明怎样验证资源没有多退或少退。",
			model.RubricPoint{ID: "mock-A4-7", Target: "c5-4", Score: 4, Name: "验收断言", Reference: "重放双解锁及迟到成功，最终 R8 已取消，V3 恰好释放一次，冻结净额为零，同会员其他订单不受影响。"},
			model.RubricPoint{ID: "mock-A4-8", Target: "c5-3", Score: 3, Name: "中断后恢复", Reference: "在补偿提交后、确认消息前停止消费者再重启。检查持久化进度或待发事件能恢复，最终库存与积分账一致。"},
		),
	}}
}
