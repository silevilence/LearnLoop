package course

// Concept checks use a common set of distractors but change the underlying situation.
func concept(id, prompt string, answer int, options, meanings []string, hint, why string) Question {
	q := Question{ID: id, Correction: id == "B", Prompt: prompt, Options: options, Answer: answer, Hint: hint, Explanation: why}
	for i, meaning := range meanings {
		prefix := "再比较。"
		if i == answer {
			prefix = "判断正确。"
		}
		q.Feedback = append(q.Feedback, prefix+meaning)
		q.Focus = append(q.Focus, "body")
	}
	return q
}

func databaseQuestion(id, prompt string, answer int, why string) Question {
	return concept(id, prompt+" 这最直接体现事务的哪个性质？", answer, []string{"原子性", "一致性", "隔离性", "持久性"},
		[]string{"原子性要求一组操作要么全做，要么全撤销。", "一致性关注事务前后的业务约束与完整性规则。", "隔离性约束并发事务之间的相互影响。", "持久性保护已经成功提交的修改。"},
		"区分操作中途失败、规则被破坏、并发干扰和提交后的故障。", why)
}

func databaseLesson() Lesson {
	return Lesson{ID: "db", Title: "数据库事务的四个性质", Chapter: "数据库系统 · 事务控制", Kind: "text", Source: "LearnLoop 原创 · 综合知识 3.3 · 事务场景组", Version: 1,
		Goal: "通过故障发生的时机，判断最直接相关的事务性质。", Body: "把一次转账想成从甲扣款、给乙入账两个动作。中途停止、违反余额规则、其他人同时查询、提交后突然断电，各自要靠什么保证？",
		Warmup: databaseQuestion("warm", "转账已扣款但收款账户不存在，系统撤销整笔转账。", 0, "扣款没有孤立地留下，转账整体生效或整体撤销。"),
		Questions: []Question{
			databaseQuestion("A", "扣款已成功提交。服务器突然断电，恢复后扣款记录仍然存在。", 3, "关键时间点是交易已经提交，故障恢复要保留已提交的结果。"),
			databaseQuestion("B", "订单正在更新两个明细。并发报表无法读到尚未提交的中间结果。", 2, "报表和订单更新是两个并发事务。这里限制了读取未提交数据。"),
			databaseQuestion("C", "一次事务登记发货并扣库存。第二步失败时，发货登记也被撤销。", 0, "关注一个事务的两步是否一起生效。"),
			databaseQuestion("D", "规则要求每笔订单都引用有效客户。每次成功交易前后，这条规则都成立。", 1, "题目强调合法状态之间的转换和参照完整性约束。"),
			databaseQuestion("E", "财务核账时，其他事务同时修改账户，系统提供固定的已提交数据快照。", 2, "关注同时运行的其他事务对核账读数的影响。"),
		}}
}
func designQuestion(id, prompt string, answer int, why string) Question {
	return concept(id, prompt+" 按传递方式判断，两模块间属于哪种耦合？", answer, []string{"数据耦合", "标记耦合", "控制耦合", "公共耦合"},
		[]string{"数据耦合只传必要的简单数据。", "标记耦合传递复合记录，接收方只使用其中部分字段。", "控制耦合传递决定对方内部执行分支的控制信息。", "公共耦合通过共用全局数据区联系。"},
		"先看有没有共享全局区，再判断传入的是控制指令、整份记录还是必要的数值。", why)
}

func designLesson() Lesson {
	return Lesson{ID: "design", Title: "模块接口与耦合", Chapter: "系统设计 · 结构化设计", Kind: "text", Source: "LearnLoop 原创 · 综合知识 11.3 · 模块接口场景组", Version: 1,
		Goal: "分辨接口传递方式，找出可以删掉的多余依赖。", Body: "同样是计算运费，可以只传距离和重量，也可以传整张订单，或者让多个模块共享一份全局订单。接口选择会改变关联的强弱。",
		Warmup: designQuestion("warm", "运费模块只接收距离和重量两个数值，返回费用。", 0, "接口只携带计算必需的业务值。"),
		Questions: []Question{
			designQuestion("A", "调用者传入整份客户档案。邮寄模块仅取其中的邮编。", 1, "只传邮编就够了，整份记录让邮寄模块依赖档案结构。"),
			designQuestion("B", "两个模块直接读写同一个全局配置表来互通状态。", 3, "关键是共享的全局可变数据区，任何一方的改动都会影响另一方。"),
			designQuestion("C", "调用端传入执行标志，指定被调模块走打印分支或导出分支。", 2, "该标志直接决定对方的处理流程，可以考虑拆成两个明确接口。"),
			designQuestion("D", "计税接口接收应税金额和税率这两个独立数值，无其他依赖。", 0, "传递的是计算使用的数值，两者都需要。"),
			designQuestion("E", "库存查询接收整个订单结构，实际只读取商品编号。", 1, "传递了未使用的结构字段，仅传商品编号即可减少依赖。"),
		}}
}
