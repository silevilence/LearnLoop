package service

import (
	"slices"
	"strings"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

type ProgressRow struct {
	analyst.Supply
	Studied   bool     `json:"studied"`
	Passed    bool     `json:"passed"`
	Scheduled string   `json:"scheduled,omitempty"`
	Pending   int      `json:"pending,omitempty"`
	Written   []string `json:"written,omitempty"`
}

func progressReport(s analyst.Scope, d model.StudyData, history []model.StudyAnswer, topics []analyst.Topic) []ProgressRow {
	content := analyst.Inventory(s, d.Lessons, topics)
	rows := make([]ProgressRow, len(content))
	index := map[string]*ProgressRow{}
	for i, x := range content {
		rows[i] = ProgressRow{Supply: x, Studied: d.Progress[x.ID].Read, Scheduled: d.Reviews[x.ID].Due}
		index[x.ID] = &rows[i]
	}
	for _, a := range history {
		if r := index[a.Lesson]; r != nil && a.Correct && !a.Hinted && a.Choice >= 0 && a.Mode != "correction" {
			r.Passed = true
		}
	}
	for _, w := range d.Writings {
		if w.Submitted == "" {
			continue
		}
		for _, item := range w.Items {
			for _, pt := range item.Points {
				r := index[pt.Target]
				if r == nil || !slices.ContainsFunc(r.Bindings, func(b analyst.Binding) bool { return b.Topic == w.MaterialID && b.Point == pt.ID }) {
					continue
				}
				if !slices.Contains(r.Written, w.ID) {
					r.Written = append(r.Written, w.ID)
				}
				if pt.Mark == "" {
					r.Pending++
				} else if strings.TrimSpace(item.Text) != "" {
					r.Studied = true
				}
			}
		}
	}
	return rows
}
