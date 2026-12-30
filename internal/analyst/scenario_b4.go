package analyst

import "learnloop/internal/model"

func scenarioB4() model.Writing {
	return model.Writing{Title: "山地步道的人流计数器", Brief: "低功耗计数器每 20 毫秒产生一帧 40 字节的采样结果，设备连续运行。系统只为离线队列保留 16 KiB 空间，1 KiB 为 1024 字节，不计元数据。链路可能连续失联 12 秒。单核处理器采用固定优先级抢占调度，采样任务最坏执行 3 毫秒，截止时间为释放后 10 毫秒。低优先级批量打包会持有不可抢占的总线锁，其他开销忽略。", Trace: []model.Observation{
		{Label: "100 ms", Actor: "打包任务", Fact: "获得总线锁并持续占用 9 毫秒"},
		{Label: "101 ms", Actor: "采样任务", Fact: "被释放，等待同一把锁"},
		{Label: "109 ms", Actor: "打包任务", Fact: "释放总线"},
		{Label: "112 ms", Actor: "采样任务", Fact: "取得总线后完成一帧"},
		{Label: "恢复后", Actor: "上传线程", Fact: "每秒最多发送 80 帧，仍有新帧产生"},
	}, Items: []model.WrittenItem{
		part("按表格计算该帧是否逾期，给出保证截止时间的最大阻塞上界，并提出可执行的调度改进。",
			model.RubricPoint{ID: "mock-B4-1", Target: "c2-3", Score: 3, Name: "时间证据", Reference: "101 到 112 毫秒为 11 毫秒，超过相对截止时间 1 毫秒，实测等待为 8 毫秒。"},
			model.RubricPoint{ID: "mock-B4-2", Target: "c2-3", Score: 3, Name: "阻塞约束", Reference: "采样本身需 3 毫秒，额外阻塞不能超过 7 毫秒。将批处理拆成短片并及时释放总线，禁止长时间带锁打包。"},
		),
		part("假设断网开始时队列为空，计算 12 秒新增数据、内存缺口及理想情况下上传恢复后消除积压的时间。",
			model.RubricPoint{ID: "mock-B4-3", Target: "c2-1", Score: 3, Name: "内存核算", Reference: "每秒 50 帧，12 秒共 600 帧，占 24000 字节。与 16384 字节相比至少缺 7616 字节，整帧分配还要考虑尾部余量。"},
			model.RubricPoint{ID: "mock-B4-4", Target: "c2-4", Score: 3, Name: "排空速率", Reference: "上传每秒 80 帧同时产生 50 帧，净排空速率为每秒 30 帧，保全 600 帧后理想排空需 20 秒。"},
			model.RubricPoint{ID: "mock-B4-5", Target: "c2-4", Score: 2, Name: "读写边界", Reference: "内存最多容纳 409 个完整帧，应在写满前转入外部存储或启用已验证的压缩，不能覆盖尚未确认的帧。"},
		),
		part("允许加非易失存储。设计支持断电恢复和重传的队列，并给出测试判据。",
			model.RubricPoint{ID: "mock-B4-6", Target: "c2-2", Score: 4, Name: "可靠记录", Reference: "每帧含递增编号、长度、载荷和完整性信息，最后写提交标志。重启扫描有效记录并恢复已确认的读取位置。"},
			model.RubricPoint{ID: "mock-B4-7", Target: "c2-2", Score: 3, Name: "确认语义", Reference: "收到服务端确认后再回收对应帧，按设备和帧编号去重，避免确认丢失后重复计数。"},
			model.RubricPoint{ID: "mock-B4-8", Target: "c2-5", Score: 4, Name: "最坏情况验证", Reference: "在相邻采样前人为制造最大锁占用，模拟断网 12 秒并中途重启。检查各帧截止时间、连续序号、去重结果和恢复排空时间。"},
		),
	}}
}
