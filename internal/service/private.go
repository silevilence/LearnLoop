package service

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

func (item BankInput) writing() (model.Writing, error) {
	w := model.Writing{Kind: item.Kind, Title: item.Prompt, Brief: item.context(), Target: item.Lesson, Source: item.Source, Version: 1}
	if strings.TrimSpace(w.Brief) == "" || len(item.Items) == 0 || item.Max < 1 || item.Max > 75 {
		return w, course.ContentIssue("需要材料、小问和 1 至 75 的总分")
	}
	total := 0
	for _, q := range item.Items {
		if strings.TrimSpace(q.Prompt) == "" || len(q.Points) == 0 {
			return w, course.ContentIssue("每道小问都需要题目与评分点")
		}
		part := model.WrittenItem{Prompt: q.Prompt}
		for _, p := range q.Points {
			if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Reference) == "" || p.Score < 1 || p.Score > item.Max {
				return w, course.ContentIssue("请补齐评分点、参考依据和正分值")
			}
			total += p.Score
			part.Points = append(part.Points, model.RubricPoint{ID: uuid.NewString(), Name: p.Name, Reference: p.Reference, Score: p.Score, Target: w.Target})
		}
		w.Items = append(w.Items, part)
	}
	if total != item.Max {
		return w, course.ContentIssue("评分点之和与总分不一致")
	}
	return w, nil
}

func startPrivate(d *model.StudyData, id string) error {
	for _, item := range d.Library {
		if id == item.Entry.ID && item.Entry.Retired == "" && item.Text != nil {
			w := *item.Text
			w.ID = uuid.NewString()
			w.Items = slices.Clone(w.Items)
			for j := range w.Items {
				w.Items[j].Points = slices.Clone(w.Items[j].Points)
			}
			addWriting(d, w)
			return nil
		}
	}
	return ErrInvalidInput
}

func withdrawBank(d *model.StudyData, id, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 400 {
		return course.ContentIssue("请写明题目调整原因，最多 400 字")
	}
	for i := range d.Library {
		e := &d.Library[i].Entry
		if e.ID != id || e.Retired != "" {
			continue
		}
		e.Retired = reason
		if e.Kind == "choice" {
			l := findLesson(d, e.Lesson)
			if l == nil {
				return ErrInvalidInput
			}
			l.Questions = slices.DeleteFunc(l.Questions, func(q course.Question) bool { return q.ID == id })
			l.Version++
			refreshReview(d, l)
		}
		return nil
	}
	return ErrInvalidInput
}

func refreshReview(d *model.StudyData, l *course.Lesson) {
	r := d.Reviews[l.ID]
	if r.Due == "" {
		return
	}
	r.NeedsVariant = !slices.ContainsFunc(l.Questions, func(q course.Question) bool { return !correctionOnly(l, q) && allowedVariant(r, q) })
	d.Reviews[l.ID] = r
}
