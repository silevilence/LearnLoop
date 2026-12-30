package service

import (
	"fmt"
	"slices"
	"strings"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

type MockScore struct {
	Kind    string `json:"kind"`
	Status  string `json:"status"`
	Score   int    `json:"score"`
	Seconds int    `json:"seconds"`
	Timeout bool   `json:"timeout"`
	Missing int    `json:"missing"`
	Vacant  int    `json:"vacant"`
	Pending int    `json:"pending"`
}

type MockSummary struct {
	ID      string       `json:"id"`
	Code    string       `json:"code"`
	Name    string       `json:"name"`
	Mode    string       `json:"mode"`
	Edition string       `json:"edition"`
	Date    string       `json:"date"`
	Seen    bool         `json:"seen"`
	Applied bool         `json:"applied"`
	Line    int          `json:"line"`
	Scores  [3]MockScore `json:"scores"`
	Outcome string       `json:"outcome"`
	Weak    []string     `json:"weak,omitempty"`
}
type GradedChoice struct {
	Number   int             `json:"number"`
	Target   string          `json:"target"`
	Name     string          `json:"name"`
	Flag     bool            `json:"flag"`
	Choice   int             `json:"choice"`
	Question course.Question `json:"question"`
}
type SubmittedWork struct {
	Number  int           `json:"number"`
	Flag    bool          `json:"flag"`
	Work    model.Writing `json:"work"`
	Example string        `json:"example,omitempty"`
}

type MockReport struct {
	MockSummary
	Rules      model.ExamRules             `json:"rules"`
	Ratings    map[string]model.MockRating `json:"ratings,omitempty"`
	Unselected []int                       `json:"unselected,omitempty"`
	Choices    []GradedChoice              `json:"choices"`
	Works      []SubmittedWork             `json:"works,omitempty"`
	Losses     []model.MockLoss            `json:"losses,omitempty"`
	Previous   *MockSummary                `json:"previous,omitempty"`
}

func scoreSitting(p *model.StudyPlan, s *model.Sitting) *MockReport {
	r := &MockReport{Rules: s.Rules, Ratings: s.Ratings, MockSummary: MockSummary{ID: s.ID, Name: s.Sheet.Name, Code: s.Sheet.Code, Edition: s.Sheet.Version, Date: s.Date, Mode: s.Mode, Seen: s.Seen, Applied: s.Applied, Line: s.Rules.Line}}
	r.Scores = [3]MockScore{
		{Kind: "knowledge", Status: "auto", Seconds: elapsed(s.Started, s.KnowledgeEnd), Timeout: s.KnowledgeTimeout},
		{Kind: "case", Status: "self", Seconds: elapsed(s.KnowledgeEnd, s.CaseEnd), Timeout: s.CaseTimeout, Vacant: s.Rules.Format.Choose + 1 - len(s.Cases.Picks)},
		{Kind: "essay", Status: "self", Seconds: elapsed(s.EssayStart, s.EssayEnd), Timeout: s.EssayTimeout, Vacant: 1 - len(s.Essay.Picks)},
	}
	r.objectives(p, s)
	if s.CaseAbsent {
		r.Scores[1].Status = "absent"
		r.Scores[1].Vacant = 0
	} else {
		r.written(&r.Scores[1], s.Cases, s.Sheet.Cases)
	}
	r.written(&r.Scores[2], s.Essay, s.Sheet.Essays)
	r.Outcome = outcome(r.Scores, s.Rules.Line)
	if s.Applied {
		r.Losses = slices.Clone(s.Plan)
	}
	for _, x := range r.Losses {
		if !slices.Contains(r.Weak, x.Name) {
			r.Weak = append(r.Weak, x.Name)
		}
	}
	return r
}
func elapsed(a, b int64) int { return max(int((b-a)/1000), 0) }
func outcome(scores [3]MockScore, line int) string {
	status := "met"
	for _, m := range scores {
		if m.Status == "absent" {
			return "absent"
		}
		if m.Status == "pending" {
			status = "pending"
		} else if m.Score < line && status == "met" {
			status = "below"
		}
	}
	return status
}
func (r *MockReport) objectives(p *model.StudyPlan, s *model.Sitting) {
	ready := acquired(p.TaskID, p.Data, p.History)
	m := &r.Scores[0]
	for i, it := range s.Sheet.Choices {
		q := it.Choice
		selected := s.Knowledge.Choices[i]
		name := it.Target
		if l := findLesson(&p.Data, it.Target); l != nil {
			name = l.Title
		}
		r.Choices = append(r.Choices, GradedChoice{Number: i + 1, Target: it.Target, Name: name, Question: *q, Choice: selected, Flag: s.Knowledge.Flags[i]})
		if selected == q.Answer {
			m.Score += it.Max
			continue
		}
		kind := "learn"
		if ready[it.Target] {
			kind = "review"
		}
		why := "未答"
		if selected < 0 {
			m.Missing++
		} else {
			why = q.Feedback[selected]
		}
		r.Losses = append(r.Losses, model.MockLoss{Kind: kind, Target: it.Target, Number: i + 1, Name: name, Reason: why, Lost: it.Max})
	}
}
func (r *MockReport) written(m *MockScore, d model.MockDraft, items []model.ExamItem) {
	answered := false
	for i, it := range items {
		if !slices.Contains(d.Picks, i+1) {
			if m.Kind == "case" {
				r.Unselected = append(r.Unselected, i+1)
			}
			continue
		}
		w := *it.Work
		w.Items = slices.Clone(w.Items)
		for j := range w.Items {
			item := &w.Items[j]
			item.Text = d.Texts[i][j]
			blank := strings.TrimSpace(item.Text) == ""
			if blank {
				m.Missing++
			} else {
				answered = true
			}
			for _, pt := range item.Points {
				rating, marked := r.Ratings[pt.ID]
				if !blank && !marked {
					m.Pending++
					continue
				}
				m.Score += rating.Score
				if rating.Score == pt.Score {
					continue
				}
				why := fmt.Sprintf("第 %d 问 · 取得 %d / %d 分", j+1, rating.Score, pt.Score)
				if blank {
					why = fmt.Sprintf("第 %d 问未答", j+1)
				} else if rating.Note != "" {
					why += " · " + rating.Note
				}
				r.Losses = append(r.Losses, model.MockLoss{Kind: m.Kind, Name: pt.Name, Target: pt.Target, Reason: why, Number: i + 1, Point: pt.ID, Lost: pt.Score - rating.Score})
			}
		}
		r.Works = append(r.Works, SubmittedWork{Number: i + 1, Work: w, Flag: d.Flags[i], Example: it.Example})
	}
	if !answered {
		m.Status = "blank"
	} else if m.Pending > 0 {
		m.Status = "pending"
	}
}
