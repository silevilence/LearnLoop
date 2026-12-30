package analyst

import "learnloop/internal/model"

func scenarioA2() model.Writing {
	return model.Writing{Title: "展柜温度记录终端", Brief: "博物馆的独立记录器每 10 毫秒采集一个 64 字节样本，采集任务最晚须在释放后 6 毫秒内完成。单核控制器有 512 字节可用作样本缓冲，不含控制信息。闪存每次擦除最长忙 45 毫秒，擦除期间无法写入。现有驱动关闭调度并同步等待，采集本身消耗 2 毫秒。允许设置异步完成中断。设备断电重启后不能把残缺记录当作有效数据。", Trace: []model.Observation{
		{Label: "0 ms", Actor: "采集任务", Fact: "完成上一个样本后缓冲为空"},
		{Label: "1 ms", Actor: "存储任务", Fact: "开始擦除并禁止任务切换"},
		{Label: "10 ms", Actor: "定时器", Fact: "释放新一轮采集任务"},
		{Label: "46 ms", Actor: "存储任务", Fact: "擦除结束，允许调度"},
		{Label: "48 ms", Actor: "采集任务", Fact: "本轮样本保存到内存"},
	}, Items: []model.WrittenItem{
		part("定位表中首次超时，计算这次采集的响应时间与超时量，分析单纯提高任务优先级能否解决。",
			model.RubricPoint{ID: "mock-A2-1", Target: "c2-3", Score: 3, Name: "时限计算", Reference: "10 毫秒释放，48 毫秒完成，响应 38 毫秒。截止在 16 毫秒，超过 32 毫秒。"},
			model.RubricPoint{ID: "mock-A2-2", Target: "c2-3", Score: 3, Name: "阻塞来源", Reference: "关调度的等待段不可被高优先级任务抢占。应改异步擦除，限制不可抢占区，给采集留出执行时间。"},
		),
		part("按最坏相位考虑擦除期间到达的样本，给出缓冲容量下界并说明读写协作。假定擦除开始时无积压。",
			model.RubricPoint{ID: "mock-A2-3", Target: "c2-1", Score: 3, Name: "容量推算", Reference: "45 毫秒内最多到达向上取整的 5 个样本，净载荷至少 320 字节。512 字节可存 8 个样本，仍需考虑环形队列空槽约束。"},
			model.RubricPoint{ID: "mock-A2-4", Target: "c2-4", Score: 4, Name: "生产与消费", Reference: "定时任务写完一条再发布写指针。存储任务确认落盘后推进读指针。用原子索引或短临界段，禁止覆盖未消费项。"},
			model.RubricPoint{ID: "mock-A2-5", Target: "c2-4", Score: 2, Name: "持续积压", Reference: "证明擦除后的平均排空速度能赶上输入，或给出高水位告警和可追查的溢出处理。只算一次擦除不足以保证长期运行。"},
		),
		part("说明断电恢复时如何判断记录有效，并给出两种最坏条件下的验收试验。",
			model.RubricPoint{ID: "mock-A2-6", Target: "c2-2", Score: 4, Name: "持久化顺序", Reference: "先写序号、长度和内容，核验完整性后最后写有效标志。启动时只恢复已完成且校验通过的记录，跳过未完成尾部。"},
			model.RubricPoint{ID: "mock-A2-7", Target: "c2-5", Score: 3, Name: "调度试验", Reference: "让擦除与定时释放错开不同相位，记录每次响应时间，断言不超过 6 毫秒且无未报告缺号。"},
			model.RubricPoint{ID: "mock-A2-8", Target: "c2-5", Score: 3, Name: "恢复试验", Reference: "分别在写载荷与写有效标志前后切断测试电源，重启核对完整序列，残缺记录不能进入有效集合。"},
		),
	}}
}
