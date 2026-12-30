package course

// MaxFlow applies only to two disjoint serial branches sharing one outlet.
func MaxFlow(p []int) int { return min(min(p[0], p[1])+min(p[2], p[3]), p[4]) }

func flowLesson() Lesson {
	return Lesson{ID: "flow", Title: "网络与最大流量", Chapter: "数学与工程基础 · 图论应用", Kind: "flow", Version: 1,
		Goal:   "能算出两路汇合后的最大流量，解释扩宽出口是否有用。",
		Source: "《系统分析师教程》第 2 版 第 2.2.3 节（考点） · LearnLoop 原创图与练习",
		Body:   "两条线路同时送货，货源充足，途中不能凭空增加货物。每条箭头上的数表示每分钟最多通过的箱数。先猜一猜，再试着找到继续扩容也没用的那一刻。",
		Warmup: Question{ID: "warm", Params: []int{5, 3, 2, 4, 8}, Prompt: "出口从 4 箱扩到 8 箱，每分钟最多送几箱？", Options: []string{"4", "5", "7", "8"}, Answer: 1,
			Hint: "先找每条路较窄的那段。", Feedback: []string{"出口已经扩容。", "两路都用上了。", "两条路都要经过较窄的一段。", "出口能过，不代表上游能送来。"}, Focus: []string{"MT", "AM,SB", "AM,SB", "AM,SB"}, Explanation: "上路先过 5 再过 3，最多送 3 箱。下路最多送 2 箱。合计 5 箱，出口再宽也送不出第 6 箱。"},
		Questions: []Question{
			{ID: "A", Params: []int{6, 4, 3, 5, 9}, Prompt: "出口从 6 箱扩到 9 箱，现在每分钟最多能送几箱？", Options: []string{"4", "6", "7", "9"}, Answer: 2, Hint: "先分别算出经 A 和经 B 的上限。", Feedback: []string{"另一条路能同时送货吗？", "出口已经扩过了。", "你同时检查了支路和出口。", "出口能过 9 箱，两路能送来这么多吗？"}, Focus: []string{"SB,BM", "MT", "AM,SB", "AM,SB"}, Explanation: "上路受 A→M 限制，最多 4 箱。下路受 S→B 限制，最多 3 箱。扩容前能送 6 箱，现在可以送 4 加 3 共 7 箱。"},
			{ID: "B", Correction: true, Params: []int{4, 7, 5, 3, 7}, Prompt: "每分钟送出 7 箱时，哪些地方达到上限？", Options: []string{"只有两条支路", "只有出口", "两者同时"}, Answer: 2, Hint: "比较两路合计与共用出口。", Feedback: []string{"出口还有余量吗？", "两路还能增加吗？", "两处上限相等。"}, Focus: []string{"MT", "SA,BM", "SA,BM,MT"}, Explanation: "上路 4 箱，下路 3 箱，合计刚好等于出口容量。只扩一处还不够。"},
			{ID: "C", Params: []int{7, 5, 4, 6, 6}, Prompt: "两条线路同时工作，每分钟最多能送几箱？", Options: []string{"4", "5", "6", "9"}, Answer: 2, Hint: "货物汇合之后还要经过哪一段？", Feedback: []string{"上路也能送货。", "下路也能送货。", "你注意到了共用出口。", "汇合后的出口还有一道限制。"}, Focus: []string{"SA,AM", "SB,BM", "MT", "MT"}, Explanation: "两路最多能送来 5 加 4 共 9 箱，但汇合后只能通过 6 箱。上路 4 箱、下路 2 箱即可达到上限。"},
			{ID: "D", Params: []int{8, 3, 5, 7, 10}, Prompt: "只把出口从 10 箱扩到 12 箱，每分钟最多能多送几箱？", Options: []string{"0", "2", "4", "8"}, Answer: 0, Hint: "比较扩容前后的实际总量。", Feedback: []string{"出口原本就够用。", "扩容幅度等于流量增量吗？", "先看两路现在的总上限。", "题目问的是增加量。"}, Focus: []string{"AM,SB", "MT", "AM,SB", "MT"}, Explanation: "上路最多 3 箱，下路最多 5 箱，扩容前后都能送 8 箱，增量为 0。"},
			{ID: "E", Params: []int{3, 6, 7, 4, 5}, Prompt: "想每分钟送到 7 箱，出口容量至少要增加几箱？", Options: []string{"1", "2", "3", "7"}, Answer: 1, Hint: "目标总量与当前出口容量相差多少？", Feedback: []string{"增加 1 箱后仍不足。", "刚好补齐缺口。", "达到要求后还能少加一点吗？", "区分总量和增量。"}, Focus: []string{"MT", "MT", "MT", "MT"}, Explanation: "两条路最多送 3 箱和 4 箱，出口从 5 扩到 7 即可，需要增加 2 箱。"},
		}}
}
