package course

// AdditionalVariants extends the six introductory lessons for exam preparation.
// Basic enrollment keeps the original assessment order and historical IDs.
func AdditionalVariants(lesson string) []Question {
	switch lesson {
	case "flow":
		return []Question{
			{ID: "F", Params: []int{3, 7, 5, 8, 11}, Prompt: "上路 S→A 由 3 扩至 6，其他段保持图示容量。每分钟最多能多送几箱？", Options: []string{"0", "2", "3", "6"}, Answer: 2, Hint: "比较改造前后的上路上限，再看出口是否足够。",
				Feedback: []string{"上路有一段限制被解除。", "比较两次上路最小值。", "新增三箱也能通过共用出口。", "问增加量，不是新上限。"}, Focus: []string{"SA", "SA,AM", "SA,MT", "SA"}, Explanation: "改造前 3+5=8。改造后上路最多 6，下路仍为 5，出口可通过 11，增量为 3。"},
			{ID: "G", Params: []int{7, 4, 5, 6, 8}, Prompt: "检修时下路 B→M 的容量减到 2，其余线路不变。检修期间每分钟最多能送几箱？", Options: []string{"2", "4", "6", "8"}, Answer: 2, Hint: "先在下路代入检修后的容量，再取支路和与出口的较小值。",
				Feedback: []string{"上路也能送。", "还可使用下路。", "4 加 2 未超过出口。", "出口足够，注意检修的下路。"}, Focus: []string{"AM", "BM", "AM,BM", "BM"}, Explanation: "上路受 A→M 限制为 4，下路检修后只能送 2，总量 6 小于出口 8。"},
		}
	case "route":
		return []Question{route("F", 4, 10, 7, 2, 4, 1), route("G", 8, 1, 3, 9, 5, 2)}
	case "tree":
		return []Question{tree("F", 0, 8, 1, 9, 3, 6, 4), tree("G", 2, 2, 8, 3, 6, 1, 4)}
	case "dfd":
		return []Question{
			dataFlowQuestion("F", 3, "out", "门店", "补货审批", "仓库", "补货申请", "调拨指令", "门店编码"),
			dataFlowQuestion("G", 0, "in", "供应商", "到货核验", "采购部", "送货明细", "验收结果", "订单状态"),
		}
	case "db":
		return []Question{
			databaseQuestion("F", "规则明确总分配量不得超出合同额度。任意一次成功分配后这一条件仍为真。", 1, "材料关注合法状态和业务不变量是否在交易后继续成立。"),
			databaseQuestion("G", "课程调整要同时释放原时段并占用新时段，第二步失败后第一步也被撤回。", 0, "同一事务的两步要么都完成，要么都不生效。"),
		}
	case "design":
		return []Question{
			designQuestion("F", "打印组件和预览组件都从同一块可修改的全局内存读取当前文档，并各自写回状态。", 3, "共享可变的全局区，使两个组件通过公共状态间接影响对方。"),
			designQuestion("G", "调用方传入一个模式标志，明确要求被调程序执行校验分支或跳过校验。", 2, "传递的标志用于决定对方如何执行，而非普通业务值。"),
		}
	}
	return nil
}
