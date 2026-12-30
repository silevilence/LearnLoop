package course

import (
	"fmt"
	"strings"
)

var paths = []struct {
	name  string
	focus string
	edges []int
}{
	{"S → A → M → T", "SA,AM,MT", []int{0, 1, 4}},
	{"S → B → M → T", "SB,BM,MT", []int{2, 3, 4}},
	{"S → A → B → M → T", "SA,AB,BM,MT", []int{0, 5, 3, 4}},
	{"S → B → A → M → T", "SB,AB,AM,MT", []int{2, 5, 1, 4}},
}

func route(id string, weights ...int) Question {
	q := Question{ID: id, Correction: id == "B", Params: weights, Prompt: "道路双向通行。货车从 S 送货到 T，走哪条路线总路程最短？", Hint: "把沿途的里程相加。经过 A 和 B 之间的联络路也可能更近。"}
	best := 0
	var sums []int
	for i, r := range paths {
		km := 0
		for _, edge := range r.edges {
			km += weights[edge]
		}
		sums = append(sums, km)
		if i == 0 || km < best {
			best, q.Answer = km, i
		}
		q.Options = append(q.Options, r.name)
		q.Focus = append(q.Focus, r.focus)
	}
	for i, distance := range sums {
		if i == q.Answer {
			q.Feedback = append(q.Feedback, "把沿途每段路相加，你选到了总和最小的路线。")
			continue
		}
		q.Feedback = append(q.Feedback, fmt.Sprintf("这条路线共 %d 公里，再比较另一条路线，能省 %d 公里。", distance, distance-best))
	}
	parts := []string{}
	for _, edge := range paths[q.Answer].edges {
		parts = append(parts, fmt.Sprint(weights[edge]))
	}
	q.Explanation = fmt.Sprintf("%s 共 %s = %d 公里。每段都是正数，绕圈只会更远。", q.Options[q.Answer], strings.Join(parts, " + "), best)
	return q
}

func routeLesson() Lesson {
	return Lesson{ID: "route", Kind: "route", Title: "最短路径", Chapter: "数学与工程基础 · 图论应用", Goal: "比较各条路线的总里程，判断路程改变会不会让货车改道。", Body: "货车只跑一趟，需要从 S 到达 T。少经过一站，路程就一定更短吗？留意 A 和 B 之间的联络路。", Source: "LearnLoop 原创 · 配送网络最短路径练习", Version: 1,
		Warmup:    route("warm", 2, 7, 6, 3, 2, 1),
		Questions: []Question{route("A", 3, 4, 6, 5, 2, 3), route("B", 6, 3, 2, 8, 2, 1), route("C", 9, 4, 2, 3, 3, 5), route("D", 2, 8, 7, 3, 4, 1), route("E", 4, 1, 2, 6, 4, 3)}}
}
