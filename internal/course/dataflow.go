package course

import "fmt"

// DataFlow describes the requirements and the one omitted edge label in the diagram.
type DataFlow struct {
	From    string `json:"from"`
	Process string `json:"process"`
	To      string `json:"to"`
	Input   string `json:"input"`
	Output  string `json:"output"`
	Blank   string `json:"blank"`
}

func dataFlowQuestion(id string, answer int, blank, from, process, to, input, output, other string) Question {
	d := DataFlow{from, process, to, input, output, blank}
	want, opposite, side, sentence := input, output, "输入", from+"向"+process+"提交"+input
	if blank == "out" {
		want, opposite, side, sentence = output, input, "输出", process+"向"+to+"发出"+output
	}
	q := Question{ID: id, DFD: &d, Correction: id == "B", Answer: answer, Prompt: "对照两句需求，图中问号处应该填哪条数据流？", Hint: "找出箭头的起点和终点，区分传递的内容与处理动作。", Explanation: fmt.Sprintf("%s。这条%s数据流的名称是「%s」，箭头应与需求中传递的方向一致。", sentence, side, want)}
	q.Options = []string{opposite, process, other}
	q.Feedback = []string{"它属于另一侧的箭头，再核对发送方。", "这里写的是处理动作，箭头上要标出传递的数据。", "需求没有说明这份数据沿这条线传递。"}
	q.Options = append(q.Options[:answer], append([]string{want}, q.Options[answer:]...)...)
	q.Feedback = append(q.Feedback[:answer], append([]string{"名称和传递方向都与需求一致。"}, q.Feedback[answer:]...)...)
	q.Focus = []string{blank, blank, blank, blank}
	return q
}

func dataFlowLesson() Lesson {
	return Lesson{ID: "dfd", Kind: "dfd", Title: "需求分析与数据流图", Chapter: "需求分析 · 结构化分析", Version: 1, Source: "LearnLoop 原创 · 订单、退货、预约等业务场景", Goal: "沿着需求中的发送方和接收方，补齐处理过程缺失的输入或输出。", Body: "方框是外部参与者，圆角框是处理过程。箭头表示数据流。先看数据从哪来、到哪去，再给它起名。",
		Warmup: dataFlowQuestion("warm", 2, "in", "顾客", "订单审核", "仓库", "订单", "备货单", "结算单"),
		Questions: []Question{
			dataFlowQuestion("A", 1, "out", "会员", "退货审核", "财务部", "退货申请", "退款通知", "退货原因"),
			dataFlowQuestion("B", 3, "in", "读者", "借阅登记", "图书管理员", "借阅请求", "取书清单", "库存统计"),
			dataFlowQuestion("C", 0, "in", "患者", "预约挂号", "诊室", "预约信息", "接诊名单", "收费明细"),
			dataFlowQuestion("D", 2, "out", "员工", "出差审批", "行政部", "出差申请", "订票通知", "会议纪要"),
			dataFlowQuestion("E", 1, "in", "售后专员", "维修派单", "维修员", "报修信息", "工单", "收费标准"),
		}}
}
