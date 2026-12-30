package analyst

import "learnloop/internal/course"

func group18() []unit {
	return []unit{
		unit{
			ID: "k18-3", Title: "从英文测试记录找出验证对象", Body: "先圈出被测对象，再看哪些依赖是真实的，最后找由谁作出什么决定。isolated 指隔离，interact 表示多个部分交互，as a whole 表示整体。sign off 在验收语境里是正式确认。", Hint: "看替身、接口、整体环境与接收决定四类线索，不要只根据文中出现的某个模块名判断。", Material: "The pricing engine and the invoice service passed separate checks. The team then connected them and discovered that one sent amounts in cents while the other expected dollars. The remaining checks focused on the contract between these two components.",
			Lab: course.Lab{
				Mode: "evidence", Instruction: "切换英文记录，对照被测范围和判断依据。",
				Columns: []string{"Object", "Context", "Purpose"},
				Frames: []course.Frame{
					{Label: "Isolated", Cells: []string{"a single function", "a fake clock", "check its output"}, Focus: 2, Result: "Unit testing", Note: "函数依赖由替身提供，关注一个单元的结果。"},
					{Label: "Interaction", Cells: []string{"two components", "real interface", "check data exchange"}, Focus: 3, Result: "Integration testing", Note: "关注独立部件连接后的协作。"},
					{Label: "As a whole", Cells: []string{"the complete product", "staging environment", "check the specification"}, Focus: 1, Result: "System testing", Note: "依据系统规格验证完整产品。"},
					{Label: "Sign-off", Cells: []string{"a business workflow", "customer representatives", "approve delivery"}, Focus: 3, Result: "Acceptance testing", Note: "判断客户是否接受交付。"},
				},
			},
			Options: []alternative{
				{"Unit testing", "单元测试关注隔离条件下的局部行为。", 1},
				{"Integration testing", "集成测试关注组件之间的交互。", 2},
				{"System testing", "系统测试依据系统要求验证组合完成的产品。", 3},
				{"Acceptance testing", "验收测试依据接收条件作出业务决策。", 4},
			},
			Questions: []probe{
				{"A single tax function is checked with a fake data source. Which activity is described?", 0, "single function 和 fake data source 表明隔离测试局部函数。"},
				{"Which test level best describes the checks that exposed the mismatch in the passage?", 1, "两个部件单独通过，连接后才发现货币单位不一致。contract between these two components 表明关注接口交互。"},
				{"The parser and the storage adapter work alone. A new test connects them and checks whether field names match. Which level is this?", 1, "connects them 和 field names match 指向组件之间的数据契约。"},
				{"An independent team runs the complete application against all system requirements in a production-like environment. Which level applies?", 2, "complete application 和 system requirements 对应整体系统验证。"},
				{"Customer delegates run agreed scenarios to decide whether to sign off on the delivery. What kind of testing is this?", 3, "由客户代表根据事先约定的情景作出是否接收的决定。"},
				{"All external calls are replaced with stubs so that the developer can check one class in isolation. Which level is intended?", 0, "stubs 是测试桩，in isolation 表明只考察一个类。"},
				{"The entire deployed product is evaluated for recovery and response time against its technical specification, before the client review. Which level is this?", 2, "验证的是整套已部署产品的技术规格，客户接收评审尚未进行。"},
				{"Business owners use actual order workflows to determine if the release meets their agreed conditions for handover. Which test level is described?", 3, "business owners、agreed conditions 和 handover 共同指向业务验收。"},
			},
		},
	}
}
