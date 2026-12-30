package analyst

import (
	"fmt"
	"learnloop/internal/model"
	"strings"
)

type composition struct {
	title, brief, example string
	criteria              [5]criterion
}

func loadEssayPapers(p *model.PaperSet) {
	var rows []composition
	if p.Code == "A" {
		rows = []composition{compositionA1(), compositionA2(), compositionA3(), compositionA4()}
	} else {
		rows = []composition{compositionB1(), compositionB2(), compositionB3(), compositionB4()}
	}
	for i, row := range rows {
		it := &p.Essays[i]
		part := model.WrittenItem{Prompt: "请结合本人参与的项目，按题意撰写标题、摘要和正文。隐去敏感信息，说明证据局限。"}
		for j, pt := range row.criteria {
			part.Prompt += fmt.Sprintf("\n（%d）%s", j+1, pt.question)
			part.Points = append(part.Points, model.RubricPoint{ID: it.Rubrics[j], Target: strings.ToLower(it.Target), Name: pt.name, Reference: pt.evidence, Score: [5]int{10, 10, 15, 20, 20}[j]})
		}
		it.Work = &model.Writing{Kind: Essay, MaterialID: it.Family, Title: row.title, Target: it.Target, Version: 1, Brief: row.brief, Source: "LearnLoop 原创 · " + p.Name + " · 论文 · " + p.Version, Items: []model.WrittenItem{part}}
		it.Example = row.example
	}
}
