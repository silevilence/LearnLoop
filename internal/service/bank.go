package service

import (
	"learnloop/internal/course"
	"learnloop/internal/model"
)

type BankInput struct {
	Lesson string `json:"lesson"`
	course.DraftQuestion
}

type BankRow struct {
	BankInput
	Title    string `json:"title"`
	Problem  string `json:"problem,omitempty"`
	question course.Question
}

func previewBank(d *model.StudyData, items []BankInput) ([]BankRow, error) {
	if d.Course == "" || len(items) == 0 || len(items) > 100 {
		return nil, course.ContentIssue("一次请导入 1 至 100 道题")
	}
	rows := make([]BankRow, len(items))
	seen := map[string]map[string]bool{}
	for _, l := range d.Lessons {
		seen[l.ID] = map[string]bool{}
		for _, q := range l.Questions {
			seen[l.ID][course.QuestionKey(q.Prompt)] = true
		}
	}
	for i, item := range items {
		row := &rows[i]
		row.BankInput = item
		l := findLesson(d, item.Lesson)
		if l == nil {
			row.Problem = "考点编号无效，请选用当前任务中的课程"
			continue
		}
		row.Title = l.Title
		q, err := item.Build(*l)
		if err != nil {
			row.Problem = err.Error()
			continue
		}
		key := course.QuestionKey(q.Prompt)
		if seen[l.ID][key] {
			row.Problem = "同一考点中已有相同题干"
			continue
		}
		seen[l.ID][key] = true
		row.question = q
	}
	return rows, nil
}

func importBank(d *model.StudyData, items []BankInput) error {
	rows, err := previewBank(d, items)
	if err != nil {
		return err
	}
	changed := map[string]bool{}
	for _, row := range rows {
		if row.Problem != "" {
			continue
		}
		l := findLesson(d, row.Lesson)
		l.Questions = append(l.Questions, row.question)
		if !changed[l.ID] {
			changed[l.ID] = true
			l.Version++
			if r := d.Reviews[l.ID]; r.NeedsVariant {
				r.NeedsVariant = false
				d.Reviews[l.ID] = r
			}
		}
	}
	if len(changed) == 0 {
		return course.ContentIssue("没有可新增的题目，请检查预览")
	}
	return nil
}
