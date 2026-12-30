// Package analyst owns the versioned syllabus and original examination materials.
// It does not store user progress or import the persistence layer.
package analyst

import (
	"strconv"
	"strings"
)

const (
	Edition   = "2024-public.1"
	Knowledge = "knowledge"
	Case      = "case"
	Essay     = "essay"
)

type Area struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Name    string `json:"name"`
}

// Ref is the published outline number. Multiple teaching targets can share it.
// A page of zero means that the exact printed page has not been verified.
type Target struct {
	ID       string   `json:"id"`
	Area     string   `json:"area"`
	Ref      string   `json:"ref"`
	Goal     string   `json:"goal"`
	Textbook string   `json:"textbook"`
	Needs    []string `json:"needs,omitempty"`
	Page     int      `json:"page,omitempty"`
}

type Scope struct {
	Version string            `json:"version"`
	Sources map[string]string `json:"sources"`
	Areas   []Area            `json:"areas"`
	Targets []Target          `json:"targets"`
	Pending map[string]string `json:"pending"`
}

func PublicScope() Scope {
	s := Scope{
		Version: Edition,
		Sources: map[string]string{
			"2024 年审定版 · 考试范围从第 17 页起，细目页码待核": "https://www.tup.tsinghua.edu.cn/booksCenter/bookcatalog?id=09190201",
			"教程第 2 版 · 章节定位":                  "https://www.tup.tsinghua.edu.cn/booksCenter/bookcatalog?id=09190501",
			"公开考点编号 · 希赛":                     "https://www.educity.cn/rk/5356440.html",
			"交叉核对 · 中培":                       "https://www.zpedu.com/it/gnrz/28123.html",
		},
		Pending: map[string]string{
			"C1.2":  "公开整理与 1.3 重名，先训练 Web 架构",
			"C1.3":  "暂保留编号，按 Web 设计补充训练，不重复计算同名考点",
			"essay": "九个方向的题面与量表为训练设置，待当批说明核对",
		},
	}
	for _, set := range []struct{ prefix, subject, names string }{
		{"K", Knowledge, "计算机系统 网络与分布式 数据库 企业信息化 软件工程 项目管理 信息安全 规划与分析 需求工程 软件架构 系统设计 实现与测试 运行与维护 开源实践 标准与知识产权 经济与管理 数学与工程 专业英语"},
		{"C", Case, "Web应用 嵌入式系统 移动应用 大数据处理 微服务 信息物理系统"},
		{"E", Essay, "系统开发与应用 数据库建模 网络规划 系统安全 应用集成 企业系统 组织与实施 开源应用 新技术应用"},
	} {
		for i, name := range strings.Fields(set.names) {
			id := set.prefix + strconv.Itoa(i+1)
			s.Areas = append(s.Areas, Area{ID: id, Subject: set.subject, Name: name})
			if set.subject == Knowledge && i >= 13 {
				s.Pending[id] = "公开范围仅列领域，细分为教学目标，待核正式子目"
			}
		}
	}
	s.Targets = []Target{
		{ID: "tree", Area: "K17", Ref: "17", Goal: "求连通所有站点的最低总成本", Textbook: "2.2.1"},
		{ID: "route", Area: "K17", Ref: "17", Goal: "判断最短路径如何受路段成本影响", Textbook: "2.2.2"},
		{ID: "flow", Area: "K17", Ref: "17", Goal: "确定最大流与扩容瓶颈", Textbook: "2.2.3"},
		{ID: "dfd", Area: "K9", Ref: "9.4", Goal: "从业务原文补齐数据流图", Textbook: "11.4.1"},
		{ID: "db", Area: "K3", Ref: "3.3", Goal: "从故障现象识别事务特性", Textbook: "5.3"},
		{ID: "design", Area: "K11", Ref: "11.3", Goal: "通过接口传参辨认模块耦合", Textbook: "13.3"},
	}
	s.Targets = append(s.Targets, publicTargets()...)
	return s
}

func (s Scope) Lookup(id string) (Target, bool) {
	for _, t := range s.Targets {
		if t.ID == id {
			return t, true
		}
	}
	return Target{}, false
}

// Check reports the affected IDs. Editorial uncertainties are kept separately
// in Pending so a provisional curriculum can be used without certifying it.
func (s Scope) Check() map[string]string {
	problems := map[string]string{}
	areas := map[string]bool{}
	for _, g := range s.Areas {
		areas[g.ID] = true
	}
	seen := map[string]Target{}
	goals := map[string]string{}
	for _, t := range s.Targets {
		if _, found := seen[t.ID]; found {
			problems[t.ID] = "重复编号"
		}
		if old, found := goals[t.Goal]; found {
			problems[t.ID] = "名称重复 " + old
		}
		if !areas[t.Area] || t.ID == "" || t.Ref == "" || t.Textbook == "" || t.Goal == "" || len(s.Sources) == 0 {
			problems[t.ID] = "缺少归属、目标或出处"
		}
		seen[t.ID] = t
		goals[t.Goal] = t.ID
	}
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		if done[id] {
			return
		}
		active[id] = true
		for _, n := range seen[id].Needs {
			if _, ok := seen[n]; !ok {
				problems[id] = "缺先修 " + n
				continue
			}
			if active[n] {
				problems[id] = "循环先修 " + n
				problems[n] = "循环先修 " + id
				continue
			}
			visit(n)
		}
		active[id] = false
		done[id] = true
	}
	for id := range seen {
		visit(id)
	}
	return problems
}
