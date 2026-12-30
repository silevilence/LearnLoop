package analyst

import "learnloop/internal/course"

func choicesB08() []course.Question {
	return []course.Question{
		// 71 · k18-1
		mc("Which protocol belongs in blank (1) of the sensor passage?", 3, [4]selection{
			{"TCP", "TCP 需要建立连接并提供可靠字节流。"},
			{"FTP", "FTP 是应用层文件传输协议，题目要求传输层协议。"},
			{"DNS", "DNS 提供域名解析，不能代替传输层协议。"},
			{"UDP", "UDP 提供无连接数据报传输，协议本身不保证数据交付，符合 connectionless 和 does not guarantee delivery。"},
		}),
		// 72 · k18-1
		mc("Which protocol best fits blank (2)?", 2, [4]selection{
			{"UDP", "UDP 本身不提供可靠、有序的字节流。"},
			{"IP", "IP 提供网络层分组传递，不能保证字节流有序到达。"},
			{"TCP", "reliable, ordered byte stream 描述可靠、有序的字节流，这是 TCP 面向应用提供的服务。"},
			{"ARP", "ARP 用于局域网地址解析，与文件传输所需的字节流无关。"},
		}),
		// 73 · k18-2
		mc("Select the database structure for blank (3).", 3, [4]selection{
			{"transaction", "事务控制一组操作的提交或回滚，不是字段检索结构。"},
			{"backup", "备份主要支持恢复，不能直接提供在线检索路径。"},
			{"trigger", "触发器对特定事件作出反应，并非按设备编号加速查找的结构。"},
			{"index", "on the device ID 和 speed up lookups 表示按设备编号建立检索路径，即索引。"},
		}),
		// 74 · k18-3
		mc("Which adjective best describes blank (4)?", 2, [4]selection{
			{"dynamic", "动态测试需要实际执行程序。"},
			{"load", "负载测试需要对运行系统施加请求。"},
			{"static", "without running it 明确说明没有执行程序，代码检查属于静态测试。"},
			{"endurance", "耐久性测试观察持续运行后的表现。"},
		}),
		// 75 · k18-3
		mc("What type of testing completes blank (5)?", 1, [4]selection{
			{"unit", "单元测试聚焦隔离的组件，题干特意接入真实适配器。"},
			{"integration", "检查网关和实际存储适配器之间的交互属于集成测试，关键词是 interaction。"},
			{"static", "团队已经运行网关，超出静态检查范围。"},
			{"usability", "只验证组件之间的交互，没有用户执行任务的易用性实验。"},
		}),
	}
}
