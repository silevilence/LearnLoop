package analyst

import "learnloop/internal/model"

func scenarioB1() model.Writing {
	return model.Writing{Title: "乡镇巡展的离线盘点", Brief: "巡展人员用平板录入展品状态，低代码表单支持字段校验和页面跳转，未承诺后台同步和本地持久化。网络经常短暂中断。每件展品有服务端版本号，用户可能在不同终端同时修改。现行实现把待上传记录放在页面变量中，重试时按当前时间生成请求号，服务端总用后到内容覆盖。每次真实检查只允许生成一条检查记录。", Trace: []model.Observation{
		{Label: "09:00", Actor: "甲平板", Fact: "读到展品 T7 版本 12，离线填写外观完好"},
		{Label: "09:03", Actor: "乙平板", Fact: "提交同件展品的划痕记录，服务端变为版本 13"},
		{Label: "09:05", Actor: "甲平板", Fact: "恢复网络，发送检查记录，服务已写入但确认丢失"},
		{Label: "09:06", Actor: "移动系统", Fact: "后台进程因资源紧张被回收"},
		{Label: "09:09", Actor: "甲平板", Fact: "人员重启后发现页面空白，重新填写并发送"},
	}, Items: []model.WrittenItem{
		part("据时序分析重复记录、内容覆盖与草稿丢失分别可能发生在哪里。",
			model.RubricPoint{ID: "mock-B1-1", Target: "c3-1", Score: 3, Name: "生命周期", Reference: "页面变量不保证跨进程重建。系统回收后，未确认记录、原请求标识和同步状态都可能丢失。"},
			model.RubricPoint{ID: "mock-B1-2", Target: "c3-4", Score: 3, Name: "重复原因", Reference: "09:05 已提交但响应丢失，重填或重试生成新号，后端无法识别同一次真实检查。"},
			model.RubricPoint{ID: "mock-B1-3", Target: "c3-4", Score: 2, Name: "丢失修改", Reference: "甲基于旧版本 12，若直接覆盖会抹去乙在版本 13 写入的划痕信息。"},
		),
		part("给出客户端、服务端和低代码表单的分工，说明发生版本冲突时怎样处理。",
			model.RubricPoint{ID: "mock-B1-4", Target: "c3-3", Score: 3, Name: "端侧职责", Reference: "提交前将业务标识、原版本、文本及待确认状态存入本地持久队列。恢复时先查询结果，按原编号重试。"},
			model.RubricPoint{ID: "mock-B1-5", Target: "c3-3", Score: 3, Name: "云端职责", Reference: "以稳定的检查编号去重并返回已保存结果，对新提交校验基准版本，版本不同则保留双方内容并返回冲突。"},
			model.RubricPoint{ID: "mock-B1-6", Target: "c3-4", Score: 2, Name: "合并策略", Reference: "展示差异由有权限的人员确认合并，基于最新版本提交并保留审计记录，不自动清除划痕。"},
			model.RubricPoint{ID: "mock-B1-7", Target: "c3-5", Score: 2, Name: "平台边界", Reference: "表单承担输入与基础校验。持久化、后台恢复及冲突流程由经验证的平台扩展或原生组件实现。"},
		),
		part("设计两项可重复的弱网测试，说明观测点和通过条件。",
			model.RubricPoint{ID: "mock-B1-8", Target: "c3-2", Score: 4, Name: "响应丢失试验", Reference: "控制服务写入后丢弃响应，回收并重启客户端，恢复网络。以检查编号核对服务端仅一条、本地状态已确认。"},
			model.RubricPoint{ID: "mock-B1-9", Target: "c3-2", Score: 3, Name: "并行离线试验", Reference: "两个终端从同一版本离线修改，交换恢复顺序。第二个提交应出现可见冲突，未确认的现场证据仍可回看。"},
		),
	}}
}
