package analyst

import "learnloop/internal/course"

func choicesA08() []course.Question {
	return []course.Question{
		// 71 · k18-1
		mc("Which term best fills blank (1) in the booking passage?", 2, [4]selection{
			{"HTTP", "HTTP 用于交换应用请求与响应，不能承担域名到地址的解析。"},
			{"DHCP", "DHCP 负责向主机分配网络配置，不负责查询服务域名。"},
			{"DNS", "translate a host name into an IP address 指域名解析，使用 DNS。"},
			{"SMTP", "SMTP 用于邮件传送，与地址解析无关。"},
		}),
		// 72 · k18-2
		mc("Which noun completes blank (2)?", 2, [4]selection{
			{"index", "索引用于提高检索效率，不能保证两次修改原子提交。"},
			{"replica", "副本是数据拷贝，不表示两步操作组成的逻辑单元。"},
			{"transaction", "座位预留和创建订单要求作为一个整体提交，database transaction 表示数据库事务。"},
			{"column", "一列描述某个属性，不能约束跨操作的一致提交。"},
		}),
		// 73 · k18-2
		mc("Choose the verb phrase for blank (3).", 2, [4]selection{
			{"commit", "commit 是提交修改，与失败时撤销的意图相反。"},
			{"replicate", "replicate 指复制，不能恢复两次修改前的状态。"},
			{"roll back", "任一修改失败后应撤销该事务中的变更，roll back 即回滚。"},
			{"archive", "archive 指归档，并不表示撤销未完成的修改。"},
		}),
		// 74 · k18-3
		mc("Which level of testing is described by blank (4)?", 3, [4]selection{
			{"integration", "集成测试关心多个单元之间的合作。"},
			{"system", "系统测试针对完整系统，超出了一个独立函数。"},
			{"acceptance", "验收测试判断业务交付是否达标，不强调隔离函数。"},
			{"unit", "in isolation 指隔离单个价格函数，属于单元测试。"},
		}),
		// 75 · k18-3
		mc("Which word best fits blank (5)?", 2, [4]selection{
			{"requirements", "需求描述应有行为，重新执行既有测试不是收集新需求。"},
			{"schedules", "进度表用来安排工作，不是测试发现的行为退化。"},
			{"regressions", "修改税率后重跑先前用例，目的是发现已有行为退化，即 regressions。"},
			{"permissions", "权限规定允许的操作，题中在检查既有行为是否仍正常。"},
		}),
	}
}
