package course

import (
	"fmt"
	"strings"
)

// MT is mandatory. The other three edges must span S,A,B,M.
var trees = [][]int{{0, 1, 2, 4}, {0, 1, 3, 4}, {0, 2, 3, 4}, {1, 2, 3, 4}, {0, 1, 4, 5}, {0, 3, 4, 5}, {1, 2, 4, 5}, {2, 3, 4, 5}}
var lines = []string{"SA", "AM", "SB", "BM", "MT", "AB"}

func tree(id string, offset int, w ...int) Question {
	q := Question{ID: id, Params: w, Correction: id == "B", Prompt: "建设双向线路，让 S、A、B、M、T 都能互通，哪种方案总造价最低？", Hint: "T 只能通过 M 接入。试着按造价从小到大选边，跳过会形成环的边。"}
	best := 0
	costs := make([]int, len(trees))
	for i, scheme := range trees {
		for _, j := range scheme {
			costs[i] += w[j]
		}
		if costs[i] < costs[best] {
			best = i
		}
	}
	q.Answer = offset
	for i := 0; i < 4; i++ {
		pick := (best - i + offset + len(trees)) % len(trees)
		names := []string{}
		for _, j := range trees[pick] {
			names = append(names, lines[j])
		}
		q.Options = append(q.Options, strings.Join(names, "、"))
		q.Focus = append(q.Focus, strings.Join(names, ","))
		if i == offset {
			q.Feedback = append(q.Feedback, "五站连通，没有多余的环，总造价也最低。")
		} else {
			q.Feedback = append(q.Feedback, fmt.Sprintf("四段合计 %d 万元，还能省 %d 万元。比较两种方案里不同的边。", costs[pick], costs[pick]-costs[best]))
		}
	}
	q.Explanation = fmt.Sprintf("选择 %s 共 %d 万元。每段线路只需修一次，连接五站只需四条边。", q.Options[offset], costs[best])
	return q
}
func treeLesson() Lesson {
	return Lesson{ID: "tree", Kind: "tree", Version: 1, Chapter: "数学与工程基础 · 图论应用", Title: "最小生成树", Source: "LearnLoop 原创 · 五站建网成本比较", Goal: "选出让所有站点互相可达且总造价最低的线路组合。", Body: "每条线路按段付费，修好后双向都能用。先保证各站都连上，再比较不同方案的总造价。", Warmup: tree("warm", 1, 1, 2, 3, 5, 4, 6),
		Questions: []Question{tree("A", 2, 3, 7, 1, 6, 4, 2), tree("B", 0, 8, 2, 3, 5, 6, 1), tree("C", 1, 1, 4, 5, 3, 6, 7), tree("D", 3, 5, 6, 4, 3, 7, 1), tree("E", 2, 1, 2, 7, 5, 4, 8)}}
}

func ModelChoice(lesson string, index int) Question {
	prompts := [][]string{
		{"S 同时向两条支路发货，T 每小时最多能收到多少？", "现有通道能否让每分钟的到货量从 6 箱变成 8 箱？"},
		{"一辆车从 S 单次送货到 T，怎样走总里程最少？", "所有道路已建好。只看一趟 S 到 T 的总耗时，怎样最快到达？"},
		{"一次出资建设道路，要让五站相互可达，怎样最省钱？", "给五站铺设双向光纤，只求全网连通，如何让总铺设长度最短？"},
	}
	answer := map[string]int{"flow": 0, "route": 1, "tree": 2}[lesson]
	explanation := []string{"多条支路可以同时运货，要考虑容量限制和汇合点。", "只求两个端点之间的一条最优路线，累加沿途代价。", "所有站点都要接入，每段建设费用只付一次。"}[answer]
	feedback := []string{"最大流关心单位时间的总通过量。", "最短路径关心一趟行程的总代价。", "最小生成树关心全网一次性建设成本。"}
	return Question{ID: fmt.Sprintf("model-%d", index%2), Prompt: "同一配送网有 S、A、B、M、T 五站。" + prompts[answer][index%2] + " 应选哪个模型？", Options: []string{"最大流", "最短路径", "最小生成树"}, Answer: answer, Hint: "先判断目标是总通过量、单程距离，还是全网造价。", Feedback: feedback, Focus: []string{"goal", "goal", "goal"}, Explanation: explanation}
}
