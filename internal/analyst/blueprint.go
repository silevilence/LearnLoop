package analyst

import (
	"fmt"
	"slices"
	"strings"

	"learnloop/internal/model"
)

const PaperEdition = "LL-SA.1"

const targetsA = `k1-1 k1-2 k1-3 k1-6 k2-1 k2-2 k2-3 k2-5 k2-6 k2-7
k3-1 k3-2 k3-4 db k3-5 k3-6 k3-7 k4-2 k4-4 k4-7
k4-8 k5-1 k5-2 k5-5 k5-7 k5-8 k6-2 k6-3 k6-4 k6-8
k7-2 k7-4 k7-5 k7-7 k7-8 k8-1 k8-3 k8-4 k8-7 k8-9
k9-1 k9-2 k9-3 dfd k9-5 k9-6 k9-8 k10-2 k10-3 k10-5
k10-6 k11-1 design k11-4 k11-5 k12-2 k12-3 k12-4 k12-6 k13-1
k13-3 k13-7 k14-1 k15-1 k16-1 k17-1 k17-3 flow route tree
k18-1 k18-2 k18-2 k18-3 k18-3`
const targetsB = `k1-2 k1-4 k1-5 k1-6 k2-1 k2-3 k2-4 k2-5 k2-7 k2-8
k3-2 k3-4 db k3-6 k3-8 k4-1 k4-3 k4-5 k4-6 k4-8
k5-2 k5-3 k5-4 k5-6 k5-7 k6-1 k6-3 k6-5 k6-6 k6-7
k6-9 k7-1 k7-3 k7-5 k7-6 k7-7 k7-9 k8-2 k8-5 k8-6
k8-8 k9-1 k9-3 dfd k9-6 k9-7 k9-8 k10-1 k10-4 k10-6
k11-2 design k11-5 k11-6 k11-7 k12-1 k12-3 k12-5 k13-2 k13-4
k13-5 k13-6 k13-8 k14-2 k15-2 k16-2 k17-2 k6-3 k6-4 k16-1
k18-1 k18-1 k18-2 k18-3 k18-3`

func PaperPlans() []model.PaperSet {
	return []model.PaperSet{
		makePlan("A", "甲卷", targetsA, []string{"C1", "C2", "C4", "C5", "C6"}, []string{"E1", "E3", "E5", "E8"}),
		makePlan("B", "乙卷", targetsB, []string{"C3", "C1", "C4", "C2", "C5"}, []string{"E2", "E4", "E7", "E9"}),
	}
}

func makePlan(code, name, targets string, cases, essays []string) model.PaperSet {
	sheet := model.PaperSet{Code: code, Name: name, Version: PaperEdition, Materials: map[string]string{}}
	for i, target := range strings.Fields(targets) {
		n := i + 1
		item := model.ExamItem{Number: n, Batch: i/10 + 1, Target: target, Max: 1, Level: "应用", Kind: "单选", Origin: "studio", Family: fmt.Sprintf("SA-%s-K%02d", code, n), Minutes: 2}
		if n%3 == 1 {
			item.Level = "基础"
			item.Minutes = 1
		}
		if slices.Contains([]int{14, 24, 28, 34, 44, 57, 67, 68, 69, 70}, n) {
			item.Level = "分析"
			item.Minutes = 3
		}
		if n >= 68 {
			item.Share = code + "-project"
			item.Kind = "材料单选"
		}
		if n >= 71 {
			item.Share = code + "-reading"
			item.Kind = "英语选词"
		}
		sheet.Choices = append(sheet.Choices, item)
	}
	scope := PublicScope()
	for i, area := range cases {
		it := model.ExamItem{Number: i + 1, Batch: i + 1, Target: area, Max: 25, Level: "分析", Kind: Case, Family: fmt.Sprintf("SA-%s-C%d", code, i+1), Minutes: 30, Origin: "studio"}
		for _, t := range scope.Targets {
			if t.Area == area {
				it.Rubrics = append(it.Rubrics, t.ID)
			}
		}
		sheet.Cases = append(sheet.Cases, it)
	}
	for i, area := range essays {
		it := model.ExamItem{Number: i + 1, Batch: i + 1, Target: area, Max: 75, Kind: Essay, Level: "综合论证", Family: fmt.Sprintf("SA-%s-E%d", code, i+1), Minutes: 120, Origin: "studio"}
		for j := 1; j <= 5; j++ {
			it.Rubrics = append(it.Rubrics, fmt.Sprintf("%s-%d", strings.ToLower(area), j))
		}
		sheet.Essays = append(sheet.Essays, it)
	}
	loadChoices(&sheet)
	loadCasePapers(&sheet)
	loadEssayPapers(&sheet)
	return sheet
}

// CaseCombinations are one-based, just like the candidate's answer sheet.
func CaseCombinations() [][3]int {
	var picks [][3]int
	for a := 2; a <= 4; a++ {
		for b := a + 1; b <= 5; b++ {
			picks = append(picks, [3]int{1, a, b})
		}
	}
	return picks
}

func CheckPlans(sheets []model.PaperSet, r model.ExamRules, daily []string) []string {
	var issues []string
	if len(sheets) != 2 {
		issues = append(issues, "缺少甲乙卷")
	}
	owners := map[string]string{}
	for _, id := range daily {
		owners[id] = "日常练习"
	}
	scope := PublicScope()
	f := r.Format
	for idx, p := range sheets {
		if idx >= 2 || p.Code != []string{"A", "B"}[idx] || p.Version == "" {
			issues = append(issues, p.Code+"/试卷标识或版本错误")
		}
		for _, g := range []struct {
			name         string
			items        []model.ExamItem
			want, points int
		}{
			{"综合", p.Choices, f.Questions, f.PerChoice}, {"案例", p.Cases, f.Cases, f.PerCase}, {"论文", p.Essays, f.Essays, r.Max},
		} {
			if len(g.items) != g.want {
				issues = append(issues, fmt.Sprintf("%s/%s要求%d题，现有%d题", p.Code, g.name, g.want, len(g.items)))
			}
			total := 0
			for i, it := range g.items {
				loc := fmt.Sprintf("%s/%s%d", p.Code, g.name, i+1)
				if it.Number != i+1 || it.Family == "" || it.Level == "" || it.Kind == "" || it.Minutes <= 0 || it.Batch <= 0 || it.Origin == "" {
					issues = append(issues, loc+" 出题信息不完整")
				}
				if it.Max != g.points {
					issues = append(issues, loc+" 配分错误")
				}
				if prior, ok := owners[it.Family]; ok {
					issues = append(issues, loc+" 与 "+prior+" 同源")
				}
				owners[it.Family] = loc
				total += it.Max
				if g.name == "综合" {
					if t, ok := scope.Lookup(it.Target); !ok || !strings.HasPrefix(t.Area, "K") || it.Batch != i/10+1 || i >= 67 && it.Share == "" {
						issues = append(issues, loc+" 考点、材料或批次无效")
					}
				} else if len(it.Rubrics) == 0 || g.name == "论文" && it.Max != r.Max {
					issues = append(issues, loc+" 缺评分依据或满分有误")
				}
			}
			if g.name == "综合" && total != r.Max {
				issues = append(issues, p.Code+"/综合总分错误")
			}
		}
		if len(p.Cases) == 5 {
			for _, pick := range CaseCombinations() {
				sum := 0
				for _, n := range pick {
					sum += p.Cases[n-1].Max
				}
				if sum != r.Max {
					issues = append(issues, fmt.Sprintf("%s/案例组合%v 总分%d", p.Code, pick, sum))
				}
			}
		}
	}
	return issues
}
