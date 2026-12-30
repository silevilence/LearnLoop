package analyst

import (
	"strings"
	"time"
)

// Origin describes the scope of use, not the answer quality. The publishing
// pipeline checks both. A task import cannot write to this registry.
type Origin struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Location   string `json:"location"`
	Edition    string `json:"edition"`
	Release    string `json:"release"`
	Permission string `json:"permission,omitempty"`
	Reviewer   string `json:"reviewer,omitempty"`
	Until      string `json:"until,omitempty"`
	Parent     string `json:"parent,omitempty"`
}

func (s Origin) Publishable(day string) bool {
	if (s.Kind != "original" && s.Kind != "licensed") || s.Release != "learnloop" ||
		s.Edition != Edition || strings.TrimSpace(s.Location) == "" || strings.TrimSpace(s.Reviewer) == "" || strings.TrimSpace(s.Permission) == "" {
		return false
	}
	if s.Until != "" {
		expires, err := time.Parse(time.DateOnly, s.Until)
		if err != nil {
			return false
		}
		date, err := time.Parse(time.DateOnly, day)
		return err == nil && !date.After(expires)
	}
	return true
}

// Only original, version-controlled content is included today. Candidate links
// stay as metadata. No third-party questions, solutions, or images are bundled.
func Sources() map[string]Origin {
	return map[string]Origin{
		"studio":    {Kind: "original", Name: "LearnLoop 原创训练", Edition: Edition, Release: "learnloop", Location: "LearnLoop / " + Edition, Permission: "项目新编题、图和讲解", Reviewer: "项目内容校验与版本审查"},
		"licensed":  {Kind: "licensed", Name: "外部授权题待登记", Edition: Edition, Release: "index"},
		"book":      {Kind: "book", Name: "历年试题分析 · 2017 至 2021", Edition: "历年参考", Location: "ISBN 9787302630340", Release: "index"},
		"recall":    {Kind: "recall", Name: "考生回忆线索 · 2026 年 10 月", Edition: Edition, Location: "https://www.educity.cn/rk/5545944.html", Release: "index"},
		"community": {Kind: "community", Name: "社区模拟卷 1、2 · 2026 年 10 月", Edition: Edition, Location: "https://github.com/wujiaming88/awesome-ruankao/tree/9923d3efdd99729a318ae55a1d2505cf021f3a86", Release: "index"},
		"collector": {Kind: "community", Parent: "community", Name: "练习项目 · 部分上游相同，逐题核对", Edition: Edition, Location: "https://github.com/AndyNull/ruankao-architect-practice/blob/94e40988ceb2f82274071a2d0583bf9fc3ddd089/NOTICE.md", Release: "index"},
		"private":   {Kind: "private", Name: "个人导入", Edition: Edition, Location: "当前任务中登记的题源", Release: "task"},
		"draft":     {Kind: "ai", Name: "AI 待审草稿", Edition: Edition, Release: "draft"},
	}
}
