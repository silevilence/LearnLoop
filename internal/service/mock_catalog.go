package service

import (
	"slices"
	"strings"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

type PaperOption struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Seen    bool   `json:"seen"`
	Reason  string `json:"reason,omitempty"`
	Ready   bool   `json:"ready"`
}

func paperOptions(d *model.StudyData, r model.ExamRules) []PaperOption {
	var out []PaperOption
	papers := analyst.PaperPlans()
	approved := len(analyst.CheckPlans(papers, r, nil)) == 0
	seen := map[string]bool{}
	for _, s := range d.Library {
		if family := strings.TrimSpace(s.Entry.Family); family != "" {
			seen[strings.ToLower(family)] = true
		}
		seen[s.Key] = true
	}
	for _, p := range papers {
		opt := PaperOption{Code: p.Code, Name: p.Name, Version: p.Version, Ready: approved && len(analyst.CheckChoices(p)) == 0 && len(analyst.CheckWritings(p)) == 0}
		for _, section := range [][]model.ExamItem{p.Choices, p.Cases, p.Essays} {
			for _, it := range section {
				if it.Choice == nil && it.Work == nil {
					opt.Ready = false
				}
				if seen[strings.ToLower(it.Family)] || it.Choice != nil && seen[analyst.QuestionKey(*it.Choice)] || it.Work != nil && seen[analyst.StemKey(it.Work.Kind, it.Work.Brief, it.Work.Title)] {
					opt.Seen = true
					opt.Reason = "接触过同源材料"
				}
			}
		}
		if d.Program.SeenPapers[p.Code] {
			opt.Seen = true
			opt.Reason = "已打开过这套卷"
		}
		out = append(out, opt)
	}
	slices.SortStableFunc(out, func(a, b PaperOption) int {
		if a.Seen == b.Seen {
			return 0
		}
		if a.Seen {
			return 1
		}
		return -1
	})
	return out
}
