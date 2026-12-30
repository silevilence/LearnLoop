package analyst

import "learnloop/internal/model"

func loadCasePapers(p *model.PaperSet) {
	var rows []model.Writing
	if p.Code == "A" {
		rows = []model.Writing{scenarioA1(), scenarioA2(), scenarioA3(), scenarioA4(), scenarioA5()}
	} else {
		rows = []model.Writing{scenarioB1(), scenarioB2(), scenarioB3(), scenarioB4(), scenarioB5()}
	}
	for i, w := range rows {
		it := &p.Cases[i]
		w.MaterialID = it.Family
		w.Target = it.Target
		w.Source = "LearnLoop 原创 · " + p.Name + " · 案例分析 · " + p.Version
		w.Kind = Case
		w.Version = 1
		it.Work = &w
	}
}
