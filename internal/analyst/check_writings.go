package analyst

import (
	"fmt"
	"learnloop/internal/model"
)

func CheckWritings(p model.PaperSet) []string {
	var issues []string
	scope := PublicScope()
	for _, row := range []struct {
		title, kind string
		items       []model.ExamItem
		parts       int
	}{{"案例", Case, p.Cases, 3}, {"论文", Essay, p.Essays, 1}} {
		for i, it := range row.items {
			loc := fmt.Sprintf("%s/%s%d", p.Code, row.title, i+1)
			w := it.Work
			if w == nil || w.Title == "" || w.Brief == "" || w.Target != it.Target || w.MaterialID != it.Family || w.Kind != row.kind || w.Source == "" || len(w.Items) != row.parts {
				issues = append(issues, loc+" 缺题或材料与卷面不一致")
				continue
			}
			if row.kind == Essay && (it.Example == "" || len(w.Items[0].Points) != 5) {
				issues = append(issues, loc+" 缺审题示例或评分点")
			}
			if row.kind == Case && len(w.Trace) < 3 {
				issues = append(issues, loc+" 缺案例线索")
			}
			for _, e := range w.Trace {
				if e.Label == "" || e.Actor == "" || e.Fact == "" {
					issues = append(issues, loc+" 线索不完整")
				}
			}
			sum := 0
			ids, covered := map[string]bool{}, map[string]bool{}
			for _, part := range w.Items {
				if part.Prompt == "" || len(part.Points) == 0 {
					issues = append(issues, loc+" 缺问题或评分表")
				}
				for _, pt := range part.Points {
					t, ok := scope.Lookup(pt.Target)
					if !ok || t.Area != it.Target || pt.ID == "" || ids[pt.ID] || pt.Name == "" || pt.Reference == "" || pt.Score <= 0 {
						issues = append(issues, loc+" 评分点无效 "+pt.ID)
					}
					ids[pt.ID] = true
					covered[pt.Target] = true
					sum += pt.Score
				}
			}
			if row.kind == Essay {
				covered = ids
			}
			for _, rubric := range it.Rubrics {
				if !covered[rubric] {
					issues = append(issues, loc+" 未覆盖 "+rubric)
				}
			}
			if sum != it.Max {
				issues = append(issues, fmt.Sprintf("%s 评分合计%d，应为%d", loc, sum, it.Max))
			}
		}
	}
	return issues
}
