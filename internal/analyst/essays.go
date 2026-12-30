package analyst

import (
	"strconv"
	"strings"

	"learnloop/internal/model"
)

type criterion struct {
	name, question, evidence string
}

// Each outline section, exercise and full manuscript shares the same stable point.
func theme(id, area, title, brief string, guided bool, needs []string, criteria ...criterion) Topic {
	w := model.Writing{Kind: Essay, Target: area, MaterialID: id, Title: title, Source: "LearnLoop 原创论文练习 · " + id, Guided: guided, Version: 1,
		Brief: brief + " 请用本人参与的项目，隐去敏感信息。没有核实的结果请写明待补。"}
	target := strings.ToLower(area)
	for i, c := range criteria {
		p := point(target, c.name, c.evidence, 15)
		p.ID = target + "-" + strconv.Itoa(i+1)
		w.Items = append(w.Items, part(c.question, p))
	}
	return Topic{ID: id, Area: area, Kind: Essay, Title: title, Guided: guided, Needs: needs, Work: w}
}

// Manuscript returns a single writing box, retaining the rubric for later review.
func Manuscript(w model.Writing, paragraph bool) model.Writing {
	prompt := "写出标题、摘要与正文，逐项回应题目要求。"
	parts := w.Items
	if paragraph {
		w.Kind = "paragraph"
		prompt = "写一段项目论证，依次回应以下问题。"
		parts = parts[2:]
	}
	item := model.WrittenItem{Prompt: prompt}
	for _, p := range parts {
		if paragraph || w.Guided {
			item.Prompt += " " + p.Prompt
		}
		item.Points = append(item.Points, p.Points...)
	}
	w.Items = []model.WrittenItem{item}
	return w
}
