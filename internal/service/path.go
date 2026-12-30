package service

import (
	"cmp"
	"slices"
	"strings"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

// PathItem describes a suggested dependency, never an access restriction.
type PathItem struct {
	ID      string   `json:"id"`
	Area    string   `json:"area"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Phase   string   `json:"phase"`
	Needs   []string `json:"needs,omitempty"`
	Missing []string `json:"missing,omitempty"`
	Done    bool     `json:"done"`
	Attempt string   `json:"attempt,omitempty"`
}
type StudyPath struct {
	Items  []PathItem `json:"items"`
	Next   string     `json:"next,omitempty"`
	Reason string     `json:"reason"`
	Order  []string   `json:"order"`
}

func (p StudyPath) lookup(id string) PathItem {
	for _, n := range p.Items {
		if n.ID == id {
			return n
		}
	}
	return PathItem{}
}

func pathPhase(area string) string {
	switch area {
	case "K1", "K2", "K3":
		return "计算机、网络与数据基础"
	case "K4", "K5", "K6", "K7", "K8":
		return "业务、工程与规划"
	case "K9":
		return "提炼与验证需求"
	case "K10", "K11":
		return "架构与系统设计"
	case "K12", "K13":
		return "交付、测试与运维"
	case "K14", "K15", "K16", "K17", "K18":
		return "开源、规范与综合能力"
	}
	return "项目应用"
}

func pathCandidates(d *model.StudyData, s analyst.Scope, topics []analyst.Topic) []PathItem {
	var list []PathItem
	for _, t := range s.Targets {
		if !strings.HasPrefix(t.Area, "K") {
			continue
		}
		l := findLesson(d, t.ID)
		if l == nil {
			continue
		}
		p := d.Progress[t.ID]
		list = append(list, PathItem{ID: t.ID, Area: t.Area, Phase: pathPhase(t.Area), Name: l.Title, Kind: "learn", Needs: t.Needs, Done: p.Read || p.Skipped})
	}
	for _, t := range topics {
		kind := "case"
		if t.Kind == analyst.Essay {
			kind = "paragraph"
		}
		n := PathItem{ID: t.ID, Area: t.Area, Phase: pathPhase(t.Area), Name: t.Title, Kind: kind, Needs: slices.Clone(t.Needs)}
		for _, target := range s.Targets {
			if target.Area != t.Area {
				continue
			}
			for _, id := range target.Needs {
				if !slices.Contains(n.Needs, id) {
					n.Needs = append(n.Needs, id)
				}
			}
		}
		if !t.Guided {
			n.Needs = append(n.Needs, t.Area+"-a")
		}
		for _, w := range d.Writings {
			if w.MaterialID != n.ID || w.Part != 0 || w.Focus != "" || w.Kind != "essay" && w.Kind != kind {
				continue
			}
			if w.Submitted != "" {
				n.Done = true
				break
			}
			if n.Attempt == "" {
				n.Attempt = w.ID
			}
		}
		list = append(list, n)
	}
	return list
}

// A stable topological order lets a case follow its building blocks as soon as
// they are available. Missing published lessons remain visible to the learner.
func learningPath(d *model.StudyData, s analyst.Scope, topics []analyst.Topic) StudyPath {
	p := StudyPath{Order: []string{"dfd", "k3-4", "db", "C1-a", "E2-a"}}
	nodes := pathCandidates(d, s, topics)
	ranks := map[string]int{}
	done := map[string]bool{}
	pending := map[string]bool{}
	for i, a := range s.Areas {
		ranks[a.ID] = i + 1
	}
	for i := range nodes {
		n := &nodes[i]
		if n.ID == "db" {
			n.Needs = []string{"k3-4"}
		}
		pending[n.ID] = true
		done[n.ID] = n.Done
	}
	slices.SortStableFunc(nodes, func(a, b PathItem) int {
		if (a.Kind == "learn") != (b.Kind == "learn") {
			if b.Kind == "learn" {
				return -1
			}
			return 1
		}
		if a.Area == b.Area && a.Kind == "learn" {
			x, _ := s.Lookup(a.ID)
			y, _ := s.Lookup(b.ID)
			return cmp.Compare(x.Ref, y.Ref)
		}
		return cmp.Compare(ranks[a.Area], ranks[b.Area])
	})
	for len(pending) > 0 {
		before := len(pending)
		for _, n := range nodes {
			if !pending[n.ID] || slices.ContainsFunc(n.Needs, func(id string) bool { return pending[id] }) {
				continue
			}
			delete(pending, n.ID)
			for _, id := range n.Needs {
				if !done[id] {
					n.Missing = append(n.Missing, id)
				}
			}
			if n.Kind != "learn" && len(p.Items) > 0 {
				n.Phase = p.Items[len(p.Items)-1].Phase
			}
			p.Items = append(p.Items, n)
			break
		}
		if before == len(pending) {
			break
		}
	}
	p.choose(d)
	return p
}

func (p *StudyPath) choose(d *model.StudyData) {
	current := p.lookup(d.Current)
	if current.ID != "" && !current.Done {
		p.Next, p.Reason = current.ID, "接着上次保存的位置学习，浏览不会记为掌握。"
		return
	}
	for _, n := range p.Items {
		if n.Attempt != "" && !n.Done {
			p.Next, p.Reason = n.ID, "上次保存了草稿，可以继续作答。"
			return
		}
	}
	if slices.Contains(p.Order, d.Current) || p.lookup("C1-a").Done && !p.lookup("E2-a").Done {
		for _, id := range p.Order {
			n := p.lookup(id)
			if n.ID != "" && !n.Done && len(n.Missing) == 0 {
				p.Next, p.Reason = n.ID, "沿用订单项目，把数据流、关系模型、并发案例和论文论证连起来。"
				return
			}
		}
	}
	for _, n := range p.Items {
		if n.Done || len(n.Missing) > 0 {
			continue
		}
		p.Next = n.ID
		switch {
		case n.Kind == "case":
			p.Reason = "先修内容已就绪，换到案例中排查问题并验证方案。"
		case n.Kind == "paragraph":
			p.Reason = "把刚学的依据写成一段项目论证。"
		case len(n.Needs) > 0:
			p.Reason = "已完成建议的前置内容，可以继续这一课。"
		default:
			p.Reason = "按课程顺序学习，当前阶段为「" + n.Phase + "」。"
		}
		return
	}
	p.Reason = "可按目录选课，或回到错题与复习。"
}

func pathStep(n PathItem) Step {
	st := Step{Kind: "learn", Name: n.Name, Lesson: n.ID, Minutes: 10}
	if n.Kind != "learn" {
		st.Kind = "topic"
		st.Attempt = n.Attempt
		if n.Kind == "case" {
			st.Minutes = 15
		}
	}
	return st
}

func programAgenda(d *model.StudyData, a *Agenda, day string) {
	g := d.Goal
	p := learningPath(d, analyst.PublicScope(), analyst.Topics())
	nodes := slices.Clone(p.Items)
	rank := func(n PathItem) int {
		switch {
		case n.ID == g.Priority || g.Priority == "case" && n.Kind == "case":
			return 0
		case n.ID == p.Next:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(nodes, func(a, b PathItem) int { return cmp.Compare(rank(a), rank(b)) })
	for _, n := range nodes {
		if isDue(d.Reviews[n.ID], day) || len(n.Missing) > 0 && n.ID != p.Next {
			continue
		}
		if !n.Done {
			a.add(pathStep(n), g.Minutes)
		}
		if n.Kind == "learn" && n.Done && !d.Progress[n.ID].Practiced && (d.Open == nil || d.Open.Lesson != n.ID) {
			a.add(Step{Kind: "practice", Name: n.Name, Lesson: n.ID, Minutes: 5}, g.Minutes)
		}
	}
}
