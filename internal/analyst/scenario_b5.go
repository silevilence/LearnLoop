package analyst

import "learnloop/internal/model"

func scenarioB5() model.Writing {
	return model.Writing{Title: "内容订阅升级的跨系统对账", Brief: "出版平台把订阅、收款和授权拆成三个服务，各自独立持久化。用户将月订阅升级为年度订阅时，只补一次差价。订阅服务在本地事务提交后直接向总线发布消息，收款服务处理成功后通知授权服务延长有效期。授权服务当前按收到的每个成功消息把现有到期日再加 11 个月。总线采用至少一次投递，平台要求已收款但无法完成升级的业务可核对和退款。", Trace: []model.Observation{
		{Label: "09:10", Actor: "订阅服务", Fact: "业务 U17 已写入，发消息前进程退出"},
		{Label: "09:12", Actor: "运维补发", Fact: "发现 U17 无后续记录，重新发起升级"},
		{Label: "09:13", Actor: "收款服务", Fact: "U17 首次收差价成功，发送消息 P81"},
		{Label: "09:14", Actor: "授权服务", Fact: "已延长 11 个月，确认投递前退出"},
		{Label: "09:16", Actor: "总线", Fact: "重新投递 P81，授权再次延长 11 个月"},
	}, Items: []model.WrittenItem{
		part("按资料列出各服务应拥有的状态，并区分两次进程退出各自造成的后果。",
			model.RubricPoint{ID: "mock-B5-1", Target: "c5-1", Score: 3, Name: "归属与关联", Reference: "订阅服务负责升级业务号和订单进度，收款服务持有收退款流水，授权服务持有生效区间，三者按升级业务号关联。"},
			model.RubricPoint{ID: "mock-B5-2", Target: "c5-2", Score: 3, Name: "消息丢失窗口", Reference: "U17 本地已提交，外发事件未发出，两个操作没有共同原子边界，可能长期停留在待处理。"},
			model.RubricPoint{ID: "mock-B5-3", Target: "c5-2", Score: 2, Name: "重复执行窗口", Reference: "授权已落库但消费确认未完成，重投使权限累计多加 11 个月，最终误加 22 个月。"},
		),
		part("请在不用全局数据库事务的前提下改造事件发布、收费与授权，使崩溃恢复后能继续执行。",
			model.RubricPoint{ID: "mock-B5-4", Target: "c5-3", Score: 3, Name: "本地待发记录", Reference: "写升级单与待发事件在同一事务中完成，后台按记录发送并维护确认状态，对失败项重试。"},
			model.RubricPoint{ID: "mock-B5-5", Target: "c5-4", Score: 4, Name: "授权幂等", Reference: "以订阅和升级业务号唯一登记生效记录，同事务写入计算好的目标到期日与消费凭据。重复事件返回已生效，不再累加。"},
			model.RubricPoint{ID: "mock-B5-6", Target: "c5-4", Score: 2, Name: "扣费幂等", Reference: "收款按升级业务号唯一受理。请求超时先查询原流水，即使事件编号变化也不得重复收差价。"},
		),
		part("若支付已成功而授权长期失败，设计对账补偿与验收流程。",
			model.RubricPoint{ID: "mock-B5-7", Target: "c5-3", Score: 4, Name: "补偿边界", Reference: "区分可重试错误和最终失败。确认未生效或先回撤授权，按原支付流水发起一次退款，标记终态并阻止迟到事件重新授权。"},
			model.RubricPoint{ID: "mock-B5-8", Target: "c5-4", Score: 4, Name: "重放验收", Reference: "在本地提交和确认之间反复中断，重放相同与不同消息编号。断言成功时扣费一次且仅加 11 个月，失败时净扣款为零且无额外权限。"},
		),
	}}
}
