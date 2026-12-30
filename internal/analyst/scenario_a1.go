package analyst

import "learnloop/internal/model"

func scenarioA1() model.Writing {
	return model.Writing{Title: "社区球场候补转正", Brief: "傍晚场次有一个空位，排队首位的甲收到 90 秒确认链接，乙同时在现场扫码。现行页面把空位数缓存 30 秒，两个入口分别请求不同的 Web 实例，均调用同一数据库。当前确认接口先查名额，再写预约，最后在独立事务中修改剩余数。预约记录以自增主键区分。运营要求候补窗口内只允许指定人确认，过期才回到公开池。", Trace: []model.Observation{
		{Label: "18:00:00", Actor: "候补服务", Fact: "向甲发出链接，有效至 18:01:30，不写占位记录"},
		{Label: "18:00:12", Actor: "现场页面", Fact: "乙看到缓存显示有 1 个空位"},
		{Label: "18:00:15.010", Actor: "实例一", Fact: "读取空位为 1，甲已通过身份确认"},
		{Label: "18:00:15.013", Actor: "实例二", Fact: "读取空位为 1，乙完成扫码"},
		{Label: "18:00:15.040", Actor: "数据库", Fact: "两笔预约均标为有效，剩余数字段两次被置 0"},
	}, Items: []model.WrittenItem{
		part("结合表中时间线，解释为什么名额为零却产生了两个有效预约。若把页面缓存时间缩短为零能否解决？",
			model.RubricPoint{ID: "mock-A1-1", Target: "c1-1", Score: 3, Name: "页面与写入权", Reference: "页面数字只用于展示。是否允许确认必须由服务端根据有效窗口和身份判断，即使每次刷新也存在并发空隙。"},
			model.RubricPoint{ID: "mock-A1-2", Target: "c1-2", Score: 3, Name: "资源冲突", Reference: "两个实例在同一场次首次写回之前都读到 1，独立主键不能限制同一空位被分给两人。"},
			model.RubricPoint{ID: "mock-A1-3", Target: "c1-2", Score: 2, Name: "业务规则缺口", Reference: "发链接时未持久化甲的优先权，因此现场请求无法看到受保护的窗口。"},
		),
		part("给出覆盖发出链接、确认、到期及失败重试的设计，并说明多实例条件下的生效位置。",
			model.RubricPoint{ID: "mock-A1-4", Target: "c1-3", Score: 4, Name: "一致提交", Reference: "为场次空位持久化占用者、截止时间和状态。确认时在数据库事务中条件转为已预约并写有效记录，任一步失败整体回滚。"},
			model.RubricPoint{ID: "mock-A1-5", Target: "c1-4", Score: 3, Name: "互斥转换", Reference: "仅允许甲在有效期内确认，到期释放用带原状态和版本的更新，检查受影响行数。释放与确认至多一方成功。"},
			model.RubricPoint{ID: "mock-A1-6", Target: "c1-4", Score: 2, Name: "重复与失败", Reference: "同一个确认编号重复提交应返回原结果。条件不满足时不能再新增有效预约，应报告已过期或已占用。"},
		),
		part("设计两组可以自动判断的竞争测试，并给出验收条件。",
			model.RubricPoint{ID: "mock-A1-7", Target: "c1-5", Score: 4, Name: "窗口内竞争", Reference: "初始化一个甲的占位，控制两个实例同时处理甲和乙。断言甲成功、乙失败，只有一条有效预约且无负库存。"},
			model.RubricPoint{ID: "mock-A1-8", Target: "c1-5", Score: 4, Name: "临界点与回滚", Reference: "在到期边界同时触发确认与释放，再模拟写预约失败。验证无重复归属，失败事务不留下半成品，名额守恒。"},
		),
	}}
}
