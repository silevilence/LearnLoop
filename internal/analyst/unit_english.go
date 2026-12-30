package analyst

import "learnloop/internal/course"

func englishUnit() unit {
	return unit{
		Material: reading, NextBlank: "k18-2",
		ID: "k18-1", Title: "从英文请求日志里找线索", Body: "选词先看空格扮演什么角色，再用同一句里的动作和计量单位判断。地址解析、转发、带宽与延迟分别回答找谁、往哪里送、能送多快、要等多久。", Hint: "先读空格前后的动词和单位。地址、下一跳、每秒比特数、毫秒对应不同概念。",
		Lab: course.Lab{
			Mode: "evidence", Instruction: "点击短语，沿着语境判断术语。",
			Columns: []string{"原句线索", "动作或量纲", "术语"},
			Frames: []course.Frame{
				{Label: "resolve a host", Cells: []string{"resolve a name", "查询地址", "DNS"}, Focus: 3, Result: "name → address", Note: "DNS 可将主机名解析为地址。"},
				{Label: "next hop", Cells: []string{"forward a packet", "选择下一跳", "router"}, Focus: 2, Result: "跨网络转发", Note: "路由器依据路由信息转发分组。"},
				{Label: "bits per second", Cells: []string{"link capacity", "每秒比特数", "bandwidth"}, Focus: 3, Result: "传输容量", Note: "这里用带宽描述链路的理论速率上限。"},
				{Label: "milliseconds", Cells: []string{"waiting time", "等待时长", "latency"}, Focus: 3, Result: "时间延迟", Note: "latency 关注经过的时间。"},
			},
		},
		Options: []alternative{
			{"DNS", "名称服务用于查询主机名对应的地址。", 1},
			{"router", "路由器负责在不同网络之间转发分组。", 2},
			{"bandwidth", "网络带宽通常用每秒比特数表述。", 3},
			{"latency", "延迟表示请求等候或传输所花的时间。", 4},
		},
		Questions: []probe{
			{"The measured ___ was 35 milliseconds. 选择匹配时间单位的词。", 3, "milliseconds 是时间单位。"},
			{"第 1 空应填哪个网络术语？", 0, "第一句的 resolve the host name 指将主机名解析为地址。"},
			{"A ___ record maps a host name to an IP address. 根据映射方向填空。", 0, "host name 与 IP address 的对应关系是名称解析线索。"},
			{"A ___ forwards packets between networks. 根据动作选择设备。", 1, "forwards packets between networks 指路由转发。"},
			{"The maximum link ___ is specified in bits per second. 选择容量指标。", 2, "bits per second 说明这里说的是传输容量。"},
			{"Moving the service closer reduced network ___ from 80 ms to 25 ms. 填入指标。", 3, "距离缩短且单位是毫秒，题目描述延迟下降。"},
			{"The packet reached a ___ that selected its next hop. 哪种设备负责选择下一跳？", 1, "selected its next hop 是路由选择的证据。"},
			{"A wider link offers more ___ for simultaneous streams. 选择描述链路容量的术语。", 2, "wider 与 simultaneous streams 共同指向更大的传输容量。"},
		},
	}
}

const reading = "The client uses (1) to resolve the host name. The server groups two updates in a database (2) so they both succeed or both roll back."

func databaseEnglishUnit() unit {
	return unit{
		Material: reading, ID: "k18-2", Title: "从英文说明识别数据库操作", Body: "先圈出句子的目标。成组提交、加快定位、查询别名和保持引用各有不同的关键词。注意区分把数据放在一起处理与为检索维护路径。", Hint: "找到 all or nothing、look up、stored query 或 references 等决定性短语。",
		Lab: course.Lab{
			Mode: "evidence", Instruction: "根据动词和宾语辨认数据库概念。",
			Columns: []string{"英文短语", "任务", "概念"},
			Frames: []course.Frame{
				{Label: "roll back", Cells: []string{"undo all changes", "整体撤销", "transaction"}, Focus: 3, Result: "事务约束操作边界", Note: "要么都生效，要么都撤销。"},
				{Label: "look up", Cells: []string{"locate rows", "加快定位", "index"}, Focus: 3, Result: "索引提供访问路径", Note: "检索频繁的列可考虑建立索引，维护它也会增加写入开销。"},
				{Label: "stored query", Cells: []string{"virtual table", "定义查询结果", "view"}, Focus: 3, Result: "视图封装查询", Note: "这里描述普通逻辑视图，不涉及物化。"},
				{Label: "references", Cells: []string{"reference another table", "保持引用", "foreign key"}, Focus: 3, Result: "外键约束引用", Note: "订单号可以引用订单表的主键。"},
			},
		},
		Options: []alternative{
			{"transaction", "界定一起提交或一起回滚的操作组。", 1},
			{"index", "用于辅助定位数据行。", 2},
			{"view", "可把查询定义呈现为虚拟表。", 3},
			{"foreign key", "引用另一个关系中合适的键。", 4},
		},
		Questions: []probe{
			{"A ___ refers to a key in the parent table. 选择引用约束。", 3, "parent table 与 refers to 指明外键关系。"},
			{"第 2 空应填哪个数据库术语？", 0, "第二句的 both succeed or both roll back 强调整组提交或撤销。"},
			{"The application starts a ___ and commits both updates together. 选择一组提交操作对应的概念。", 0, "commits both updates together 要求事务边界。"},
			{"An ___ on the search column may speed up lookups. 填入检索结构。", 1, "search column 和 lookups 指索引的典型用途。"},
			{"This virtual table is defined by a query. It is a ___. 填入名称。", 2, "virtual table 正是普通视图的概念。"},
			{"The order ID in each detail row is a ___ referencing the order table. 填入约束。", 3, "明细行引用订单表的键。"},
			{"Maintaining an additional ___ can slow down inserts but speed up key searches. 该结构是？", 1, "新插入的行也要维护索引。"},
			{"A database ___ exposes selected columns as a virtual table without storing a separate copy. 填入合适名词。", 2, "通过逻辑视图呈现特定列。"},
		},
	}
}
