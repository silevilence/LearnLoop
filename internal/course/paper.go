package course

// These six prompts are reserved for the three-part practice exam.
func PaperQuestions() map[string]Question {
	return map[string]Question{
		"flow":   {ID: "mock-flow", Params: []int{7, 4, 5, 8, 10}, Prompt: "两条支路同时工作，出口最多能送出几箱每分钟？", Options: []string{"10", "9", "7", "12"}, Answer: 1, Hint: "先逐路取小，再检查出口。", Feedback: []string{"出口上限未必可达。", "两路合计可以全部送出。", "也要考虑另一条支路。", "上路后段只有 4。"}, Focus: []string{"AM,SB", "AM,SB", "BM", "AM"}, Explanation: "上路最多 4 箱，下路最多 5 箱，合计 9 箱。出口允许 10 箱。"},
		"route":  route("mock-route", 4, 8, 6, 2, 3, 1),
		"tree":   tree("mock-tree", 3, 2, 4, 6, 1, 3, 5),
		"dfd":    dataFlowQuestion("mock-dfd", 2, "out", "投保人", "理赔审核", "结算部", "理赔申请", "赔付清单", "报销记录"),
		"db":     concept("mock-db", "一笔资金划拨在系统崩溃前仅完成了第一步。恢复时整笔撤销。这体现什么性质？", 0, []string{"原子性", "隔离性", "持久性"}, []string{"两步作为一个整体。", "没有涉及并发事务。", "还没有成功提交。"}, "注意事务是否已经提交。", "未提交的划拨需要整体撤销，避免单边变更。"),
		"design": concept("mock-design", "运费模块只用重量和里程。哪个接口可以避免依赖整份订单记录？", 2, []string{"传入整个订单", "同步共享一份全局订单", "只传重量和里程"}, []string{"仍然依赖整份结构。", "共享状态会引入公共耦合。", "两个简单的必要输入即可。"}, "只给计算所需的数据。", "传递必要的简单值能减少模块之间对具体数据结构的依赖。"),
	}
}
