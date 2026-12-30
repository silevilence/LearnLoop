package analyst

import "learnloop/internal/course"

// Existing courses keep their original IDs, examples, and practice history.
func IntroLab(id string) *course.Lab {
	switch id {
	case "db":
		return &course.Lab{Mode: "evidence", Instruction: "选一条运行记录，辨认出问题的阶段。", Columns: []string{"账户甲", "账户乙", "事务日志"}, Frames: []course.Frame{
			{Label: "扣款后失败", Cells: []string{"扣款撤销", "未入账", "已回滚"}, Focus: 1, Result: "原子性", Note: "两边都没有变动，避免出现只扣不加。"},
			{Label: "总额校验", Cells: []string{"减少 30", "增加 30", "余额总和不变"}, Focus: 2, Result: "一致性", Note: "在正确的事务逻辑下，提交前后满足账户总额约束。"},
			{Label: "报表查询", Cells: []string{"暂扣 30", "尚未入账", "尚未提交"}, Focus: 3, Result: "隔离性", Note: "报表在读已提交级别看不到中间扣款。"},
			{Label: "提交后重启", Cells: []string{"减少 30", "增加 30", "已提交"}, Focus: 3, Result: "持久性", Note: "重启后能从持久化记录恢复已完成的转账。"},
		}}
	case "design":
		return &course.Lab{Mode: "switch", Instruction: "改变运费模块接收的数据，看看依赖会扩展到哪里。", Columns: []string{"订单", "传递内容", "运费模块"}, Frames: []course.Frame{
			{Label: "传必要值", Cells: []string{"提取参数", "重量和距离", "只依赖两个值"}, Focus: 2, Result: "数据耦合", Note: "新增收货电话字段不影响计算接口。"},
			{Label: "传整张订单", Cells: []string{"完整结构", "含收货电话", "了解订单结构"}, Focus: 2, Result: "标记耦合", Note: "只用部分字段，却带入了完整结构。"},
			{Label: "共享全局订单", Cells: []string{"写入全局", "可变共享对象", "随时读取"}, Focus: 3, Result: "公共耦合", Note: "其他模块修改共享状态也会改变计算结果。"},
		}}
	}
	return nil
}
