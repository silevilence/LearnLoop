package service

import (
	"strings"

	"github.com/google/uuid"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

type BankInput struct {
	Lesson         string              `json:"lesson"`
	Kind           string              `json:"kind,omitempty"`
	Status         string              `json:"status,omitempty"`
	Material       string              `json:"material,omitempty"`
	Figure         string              `json:"figure,omitempty"`
	RequiresFigure bool                `json:"requiresFigure,omitempty"`
	Items          []model.WrittenItem `json:"items,omitempty"`
	Max            int                 `json:"max,omitempty"`
	Family         string              `json:"family,omitempty"`
	Replaces       string              `json:"replaces,omitempty"`
	Change         string              `json:"change,omitempty"`
	course.DraftQuestion
}

func (item BankInput) context() string { return strings.TrimSpace(item.Material + "\n" + item.Figure) }

type BankRow struct {
	BankInput
	Title    string `json:"title"`
	Problem  string `json:"problem,omitempty"`
	question course.Question
	writing  *model.Writing
	key      string
}

func (row *BankRow) prepare(d *model.StudyData) error {
	l := findLesson(d, row.Lesson)
	if l == nil {
		return course.ContentIssue("考点编号无效，请选用当前任务中的课程")
	}
	row.Title = l.Title
	if row.Status != "" && row.Status != "reviewed" {
		return course.ContentIssue("草稿需先核对题意和答案")
	}
	if row.RequiresFigure && strings.TrimSpace(row.Figure) == "" {
		return course.ContentIssue("缺少题目引用的图表")
	}
	if strings.TrimSpace(row.Source) == "" || strings.TrimSpace(row.Prompt) == "" {
		return course.ContentIssue("缺少题目或来源")
	}
	if row.Kind == "" {
		row.Kind = "choice"
	}
	row.key = analyst.StemKey(row.Kind, row.context(), row.Prompt)
	switch row.Kind {
	case "choice":
		q, err := row.Build(*l)
		if err != nil {
			return err
		}
		q.Material = row.context()
		q.Family = row.Family
		row.question = q
	case analyst.Case, analyst.Essay:
		if d.Course != "analyst" {
			return course.ContentIssue("案例和论文请导入系统分析师任务")
		}
		w, err := row.BankInput.writing()
		if err != nil {
			return err
		}
		row.writing = &w
	default:
		return course.ContentIssue("题型应为 choice、case 或 essay")
	}
	return nil
}

type existingStem struct {
	id, answer string
	batch      int
}

func previewBank(d *model.StudyData, items []BankInput) ([]BankRow, error) {
	if d.Course == "" || len(items) == 0 || len(items) > 100 {
		return nil, course.ContentIssue("一次请导入 1 至 100 道题")
	}
	rows := make([]BankRow, len(items))
	seen := map[string]existingStem{}
	active := map[string]model.LibraryEntry{}
	for _, item := range d.Library {
		if item.Entry.Retired == "" {
			active[item.Entry.ID] = item.Entry
			seen[item.Key] = existingStem{id: item.Entry.ID}
		}
	}
	for _, l := range d.Lessons {
		for _, q := range l.Questions {
			// Parameterized diagrams can share the same wording; private questions
			// must stand alone and never borrow those hidden parameters.
			if len(q.Params) > 0 || q.DFD != nil {
				continue
			}
			seen[analyst.StemKey("choice", q.Material, q.Prompt)] = existingStem{id: q.ID, answer: course.QuestionKey(q.Options[q.Answer])}
		}
	}
	for i, item := range items {
		row := &rows[i]
		row.BankInput = item
		if err := row.prepare(d); err != nil {
			row.Problem = err.Error()
			continue
		}
		if row.Replaces != "" {
			old, ok := active[row.Replaces]
			if !ok || old.Lesson != row.Lesson || old.Kind != row.Kind || strings.TrimSpace(row.Change) == "" || len([]rune(row.Change)) > 400 {
				row.Problem = "修订需指定同考点同题型的在用题及原因"
				continue
			}
			delete(active, row.Replaces)
		}
		answer := ""
		if row.Kind == "choice" {
			answer = course.QuestionKey(row.question.Options[row.question.Answer])
		}
		if old, dup := seen[row.key]; dup && (row.Replaces == "" || row.Replaces != old.id) {
			row.Problem = "已有相同材料和题干"
			if answer != old.answer {
				row.Problem = "相同题干的答案冲突，请核对"
				if old.batch > 0 {
					rows[old.batch-1].Problem = row.Problem
				}
			}
			continue
		}
		seen[row.key] = existingStem{batch: i + 1, answer: answer}
	}
	return rows, nil
}

func importBank(d *model.StudyData, items []BankInput, confirmed bool) error {
	rows, err := previewBank(d, items)
	if err != nil {
		return err
	}
	changed := map[string]bool{}
	count := 0
	for _, row := range rows {
		if row.Problem != "" {
			continue
		}
		if (row.writing != nil || row.Replaces != "") && !confirmed {
			return course.ContentIssue("请先核对题目、答案和评分点")
		}
		if row.Replaces != "" {
			if err := withdrawBank(d, row.Replaces, row.Change); err != nil {
				return err
			}
		}
		e := model.LibraryEntry{ID: row.question.ID, Kind: row.Kind, Lesson: row.Lesson, Title: row.Prompt, Source: row.Source, Family: row.Family, Replaces: row.Replaces}
		if row.writing != nil {
			e.ID = uuid.NewString()
			row.writing.MaterialID = e.ID
		} else {
			l := findLesson(d, row.Lesson)
			l.Questions = append(l.Questions, row.question)
			if !changed[l.ID] {
				changed[l.ID] = true
				l.Version++
			}
			refreshReview(d, l)
		}
		d.Library = append(d.Library, model.LibraryItem{Entry: e, Key: row.key, Text: row.writing})
		count++
	}
	if count == 0 {
		return course.ContentIssue("没有可新增的题目，请检查预览")
	}
	return nil
}
