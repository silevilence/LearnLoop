package analyst

import (
	"fmt"
	"slices"
	"strings"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

type Stock struct {
	Lessons     int `json:"lessons"`
	Choices     int `json:"choices"`
	Variants    int `json:"variants"`
	Cases       int `json:"cases"`
	Essays      int `json:"essays"`
	Points      int `json:"points"`
	MockChoices int `json:"mockChoices"`
	MockCases   int `json:"mockCases"`
	MockEssays  int `json:"mockEssays"`
	MockPoints  int `json:"mockPoints"`
}
type Combination struct {
	Paper string `json:"paper"`
	Pick  [3]int `json:"pick"`
	Score int    `json:"score"`
}
type ReleaseAudit struct {
	ContentPlan
	PublicUsable bool              `json:"publicUsable"`
	Stock        Stock             `json:"stock"`
	Checked      int               `json:"checked"`
	ToVerify     []string          `json:"toVerify"`
	Unreviewed   map[string]string `json:"unreviewed"`
	Issues       []string          `json:"issues"`
	Conflicts    []string          `json:"conflicts"`
	Combinations []Combination     `json:"caseCombinations"`
}

func (c Content) Audit(day string) ReleaseAudit {
	r := ReleaseAudit{ContentPlan: Worklist(c.Scope, c.Lessons, c.Topics), Unreviewed: map[string]string{}, Issues: []string{}, Conflicts: []string{}}
	c.verifySources(&r, day)
	c.inspectCurriculum(&r)
	c.isolation(&r)
	c.inspectPapers(&r)
	slices.Sort(r.Conflicts)
	slices.Sort(r.Issues)
	r.PublicUsable = len(r.Unreviewed) == 0 && len(r.Issues) == 0 && len(r.Conflicts) == 0 && len(r.MaterialIssues) == 0 && r.Remaining == 0
	// The public edition cannot certify the printed outline or official question format.
	r.Complete = r.Complete && r.PublicUsable && !strings.Contains(c.Scope.Version, "-public.")
	return r
}
func (c Content) inspectCurriculum(r *ReleaseAudit) {
	baseline := PublicScope()
	for _, want := range baseline.Targets {
		got, ok := c.Scope.Lookup(want.ID)
		if !ok || want.Area != got.Area || want.Ref != got.Ref {
			r.Issues = append(r.Issues, want.ID+" 对照目录缺项或编号变化")
		}
	}
	if len(c.Scope.Areas) != len(baseline.Areas) || c.Scope.Version == "" {
		r.Issues = append(r.Issues, "请复核三科领域与版本")
	}
	for _, row := range r.Rows {
		if !row.Verified {
			r.ToVerify = append(r.ToVerify, row.ID+" / "+row.Target.Area+" / "+row.Target.Ref)
		}
		if !row.Aligned {
			r.Issues = append(r.Issues, row.ID+" 归属、编号或先修不一致")
		}
		if !strings.HasPrefix(row.Target.Area, "K") || r.Unreviewed["课程/"+row.ID] != "" {
			continue
		}
		if row.Learnable {
			r.Stock.Lessons++
		}
		r.Stock.Choices += len(row.Questions)
		r.Stock.Variants += row.Variants
	}
	for _, l := range c.Lessons {
		if _, ok := c.Scope.Lookup(l.ID); !ok {
			r.Issues = append(r.Issues, l.ID+" 多余课程")
		}
		if err := course.Validate(l); err != nil {
			r.Issues = append(r.Issues, l.ID+" "+err.Error())
		}
	}
	for _, t := range c.Topics {
		if r.Unreviewed["训练/"+t.ID] != "" || r.MaterialIssues[t.ID] != "" {
			continue
		}
		if t.Kind == Case {
			r.Stock.Cases++
		} else {
			r.Stock.Essays++
		}
		r.Stock.Points += pointCount(t.Work)
	}
}
func pointCount(w model.Writing) int {
	n := 0
	for _, part := range w.Items {
		n += len(part.Points)
	}
	return n
}
func (c Content) inspectPapers(r *ReleaseAudit) {
	r.Issues = append(r.Issues, CheckPlans(c.Papers, ExamBatches()[0], nil)...)
	covered := map[string]bool{}
	for _, p := range c.Papers {
		r.Issues = append(r.Issues, CheckChoices(p)...)
		r.Issues = append(r.Issues, CheckWritings(p)...)
		points := map[string]bool{}
		for _, it := range p.Choices {
			if it.Choice != nil && r.Unreviewed[fmt.Sprintf("%s/综合%d", p.Code, it.Number)] == "" {
				r.Stock.MockChoices++
				covered[it.Target] = true
			}
		}
		for _, set := range []struct {
			name  string
			items []model.ExamItem
		}{{"案例", p.Cases}, {"论文", p.Essays}} {
			for _, it := range set.items {
				loc := fmt.Sprintf("%s/%s%d", p.Code, set.name, it.Number)
				if it.Work == nil {
					continue
				}
				for _, part := range it.Work.Items {
					for _, pt := range part.Points {
						if points[pt.ID] {
							r.Issues = append(r.Issues, loc+" 同卷评分编号重复 "+pt.ID)
						}
						points[pt.ID] = true
					}
				}
				if r.Unreviewed[loc] != "" {
					continue
				}
				if set.name == "案例" {
					r.Stock.MockCases++
				} else {
					r.Stock.MockEssays++
				}
				r.Stock.MockPoints += pointCount(*it.Work)
			}
		}
		for _, pick := range CaseCombinations() {
			total := 0
			for _, n := range pick {
				if n > len(p.Cases) || p.Cases[n-1].Work == nil {
					continue
				}
				for _, part := range p.Cases[n-1].Work.Items {
					for _, pt := range part.Points {
						total += pt.Score
					}
				}
			}
			r.Combinations = append(r.Combinations, Combination{Paper: p.Code, Pick: pick, Score: total})
			if total != ExamBatches()[0].Max {
				r.Issues = append(r.Issues, fmt.Sprintf("%s/案例%v 实际评分合计%d", p.Code, pick, total))
			}
		}
	}
	for _, t := range c.Scope.Targets {
		if strings.HasPrefix(t.Area, "K") && !covered[t.ID] {
			r.Issues = append(r.Issues, t.ID+" 尚无可用的整卷题")
		}
	}
}
