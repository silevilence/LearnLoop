package service

import (
	"slices"
	"strings"
	"sync"
	"time"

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

// The distribution is embedded in the executable. Check its immutable revision
// once, separately from each task's personal history of exposure.
var mockRelease = sync.OnceValues(func() (bool, error) {
	c, err := analyst.CurrentContent()
	if err != nil {
		return false, err
	}
	return c.Audit(time.Now().Format(time.DateOnly)).PublicUsable, nil
})

func paperOptions(d *model.StudyData, r model.ExamRules) []PaperOption {
	var out []PaperOption
	papers := analyst.PaperPlans()
	approved, err := mockRelease()
	if err != nil {
		approved = false
	}
	approved = approved && len(analyst.CheckPlans(papers, r, nil)) == 0
	seen := map[string]bool{}
	for _, s := range d.Library {
		if family := strings.TrimSpace(s.Entry.Family); family != "" {
			seen[strings.ToLower(family)] = true
		}
		seen[s.Key] = true
		parts := strings.SplitN(s.Key, "\n", 3)
		if len(parts) == 3 && parts[1] != "" {
			seen[analyst.StemKey("shared", parts[1], "")] = true
		}
	}
	for _, p := range papers {
		opt := PaperOption{Code: p.Code, Name: p.Name, Version: p.Version, Ready: approved && len(analyst.CheckChoices(p)) == 0 && len(analyst.CheckWritings(p)) == 0}
		for _, section := range [][]model.ExamItem{p.Choices, p.Cases, p.Essays} {
			for _, it := range section {
				if it.Choice == nil && it.Work == nil {
					opt.Ready = false
				}
				if familiarItem(seen, it) {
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

func familiarItem(seen map[string]bool, it model.ExamItem) bool {
	if seen[strings.ToLower(it.Family)] {
		return true
	}
	if q := it.Choice; q != nil {
		return seen[analyst.QuestionKey(*q)] || seen[analyst.StemKey("shared", q.Material, "")]
	}
	if w := it.Work; w != nil {
		return seen[analyst.StemKey(w.Kind, w.Brief, w.Title)] || seen[analyst.StemKey("shared", w.Brief, "")]
	}
	return false
}
