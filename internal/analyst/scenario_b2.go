package analyst

import "learnloop/internal/model"

func scenarioB2() model.Writing {
	return model.Writing{Title: "在线工作室的限量试听券", Brief: "工作室每天发放 200 张试听券，每个账号限领一张，最后的可用名额与领券记录保存在同一数据库。网站部署三个实例。当前页面按钮点击后禁用，后端在实例内按用户加锁，数据库先插入券记录并提交，再在另一个调用中扣减余量。运营要求不能超发，扣减失败应允许合法重试，用户不能拥有无法兑现的有效券。", Trace: []model.Observation{
		{Label: "16:10:01", Actor: "主库", Fact: "可用 1，已发 199"},
		{Label: "16:10:02", Actor: "实例 X", Fact: "用户甲请求领取，券记录提交"},
		{Label: "16:10:03", Actor: "实例 Y", Fact: "用户乙请求领取，另一条券记录提交"},
		{Label: "16:10:04", Actor: "实例 X", Fact: "余量由 1 更新为 0"},
		{Label: "16:10:05", Actor: "实例 Y", Fact: "更新 0 行，接口返回失败，但乙的券仍显示有效"},
	}, Items: []model.WrittenItem{
		part("指出表中的业务不变量在哪里被破坏，并解释前端禁用与实例内锁各自的局限。",
			model.RubricPoint{ID: "mock-B2-1", Target: "c1-1", Score: 3, Name: "入口约束", Reference: "禁用按钮只能减少当前页面重复操作，多标签、重试或其他账号仍会并发到达服务。"},
			model.RubricPoint{ID: "mock-B2-2", Target: "c1-2", Score: 3, Name: "锁范围", Reference: "实例内用户锁不能覆盖所有实例，更不能保护属于不同用户的共享日配额。"},
			model.RubricPoint{ID: "mock-B2-3", Target: "c1-2", Score: 2, Name: "数量核算", Reference: "199 张加两条有效记录达到 201 张，乙扣减失败后未撤销记录，余量为零仍超发一张。"},
		),
		part("设计一次发券的事务与数据约束。调用方只拿到超时时应如何恢复？",
			model.RubricPoint{ID: "mock-B2-4", Target: "c1-3", Score: 4, Name: "同库事务", Reference: "将有余量时扣减和创建有效券纳入同一个事务，在服务边界统一提交。更新零行或插入失败应整体撤销。"},
			model.RubricPoint{ID: "mock-B2-5", Target: "c1-4", Score: 3, Name: "限领与重试", Reference: "对活动日期和用户设置联合唯一约束，重复请求查询并返回既有券，超时后核对原业务号而非盲目重发。"},
			model.RubricPoint{ID: "mock-B2-6", Target: "c1-4", Score: 2, Name: "异常反馈", Reference: "名额耗尽返回明确状态，不显示券。可恢复冲突在回滚后有限重试，不能把异常吞掉再提交。"},
		),
		part("给出覆盖并发申请及中途失败的验证方案，并说明验收数据取自哪里。",
			model.RubricPoint{ID: "mock-B2-7", Target: "c1-5", Score: 4, Name: "并发测试", Reference: "让两个不同账号分别命中不同实例争抢最后一张，再让同账号跨实例并发。最终只有一个新增有效券且同账号至多一张。"},
			model.RubricPoint{ID: "mock-B2-8", Target: "c1-5", Score: 4, Name: "提交点测试", Reference: "在扣减与插入之间模拟失败，在提交后模拟响应丢失。用主库配额与有效券明细核验总量 200，重试不多扣。"},
		),
	}}
}
