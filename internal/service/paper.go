package service

import (
	"github.com/google/uuid"

	"learnloop/internal/model"
)

func paperCase() model.Writing {
	return model.Writing{ID: uuid.NewString(), Version: 1, Kind: "case", Title: "模拟卷 · 场馆预约", Brief: "场馆最后一个名额同时被两名会员预约。当前程序先查询名额，再分别扣减名额和登记预约。网络超时还会触发客户端重试。",
		Items: []model.WrittenItem{
			{Prompt: "说明两个可能的数据异常及其发生原因。", Points: []model.RubricPoint{
				{ID: "race", Name: "并发冲突", Reference: "两个请求都先读到可用名额，分别成功登记，造成超订。"},
				{ID: "repeat", Name: "重复请求", Reference: "一次请求已经成功但响应丢失，重试可能产生第二条预约。"},
			}},
			{Prompt: "给出相应的改进方案，并说明如何验证。", Points: []model.RubricPoint{
				{ID: "atomic", Name: "保护名额与预约记录", Reference: "将条件扣减和预约写入放进同一事务，名额不足时不得继续登记。"},
				{ID: "unique", Name: "重复预约处理", Reference: "为同一业务请求保留唯一标识，重复请求返回原结果。"},
				{ID: "test", Name: "并发与重试验证", Reference: "同时抢最后一席，再模拟成功后超时重试，核对库存和唯一预约记录。"},
			}},
		}}
}
func paperEssay() model.Writing {
	return model.Writing{ID: uuid.NewString(), Version: 1, Kind: "essay", Title: "模拟卷 · 需求变更与方案取舍", Brief: "结合一个亲身参与的项目，讨论一次关键需求变更。说明项目背景、个人职责、约束和备选方案，论证取舍与验证结果。",
		Items: []model.WrittenItem{{Prompt: "写出标题、摘要与正文。", Points: essayPoints()}}}
}
