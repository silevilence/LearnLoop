package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

func isDue(r model.Review, day string) bool {
	return !r.NeedsVariant && r.Due != "" && r.Due <= day
}

func correctionOnly(l *course.Lesson, q course.Question) bool {
	// Older enrollments predate the dedicated correction flag.
	return q.Correction || l.ID == "flow" && q.ID == "B"
}

func allowedVariant(r model.Review, q course.Question) bool {
	return q.ID != r.Last && !slices.Contains(r.Excluded, q.ID)
}

// Pick unseen examples first. A reminder never repeats the last tested example.
func nextQuestion(p *model.StudyPlan, l *course.Lesson, mode string) (course.Question, bool, bool) {
	if mode == "review" && inProgram(&p.Data) {
		return reviewQuestion(p, l)
	}
	seen := make(map[string]int)
	for i, a := range p.History {
		if a.Lesson == l.ID && seen[a.Question.ID] == 0 {
			seen[a.Question.ID] = i + 1
		}
	}
	var oldest course.Question
	rank := 0
	for _, q := range l.Questions {
		if correctionOnly(l, q) || mode == "review" && !allowedVariant(p.Data.Reviews[l.ID], q) {
			continue
		}
		if seen[q.ID] == 0 {
			return q, false, true
		}
		if seen[q.ID] > rank {
			rank = seen[q.ID]
			oldest = q
		}
	}
	return oldest, true, rank > 0
}

func updateReview(d *model.StudyData, a model.StudyAnswer, now time.Time) {
	r := d.Reviews[a.Lesson]
	if inProgram(d) && r.Due != "" {
		reset := !a.Hinted && a.Mode != "correction" && (!a.Correct || a.Mode == "review" && isDue(r, a.Date) && allowedVariant(r, a.Question))
		rememberExposure(d, a, reset)
		if !reset {
			if l := findLesson(d, a.Lesson); l != nil {
				refreshReview(d, l)
			}
		}
	} else if !a.Hinted && a.Mode != "correction" && (!a.Correct || independentFirst(a) || a.Diagnostic) {
		rememberExposure(d, a, true)
	}
	switch {
	case a.Hinted || a.Mode == "correction":
		if !isDue(r, a.Date) || !allowedVariant(r, a.Question) {
			return
		}
		r.Excluded = append(r.Excluded, a.Question.ID)
	case !a.Correct:
		r = model.Review{Strengthen: inProgram(d), Due: now.AddDate(0, 0, 1).Format(time.DateOnly), Last: a.Question.ID}
	case inProgram(d) && r.Due == "" && !a.Repeat && (independentFirst(a) || a.Diagnostic):
		r = model.Review{Due: nextRecall(now, 0), Last: a.Question.ID}
	case a.Mode == "review" && isDue(r, a.Date) && allowedVariant(r, a.Question):
		r.Streak++
		if r.Streak >= 2 {
			r.Strengthen = false
		}
		r.Last = a.Question.ID
		r.Excluded = nil
		r.Due = ""
		if inProgram(d) {
			r.Due = nextRecall(now, r.Streak)
		} else if r.Streak < 2 {
			r.Due = now.AddDate(0, 0, 3).Format(time.DateOnly)
		}
	case (a.Mode == "extra" || a.Mode == "first") && isDue(r, a.Date) && allowedVariant(r, a.Question):
		r.Excluded = append(r.Excluded, a.Question.ID)
	default:
		return
	}
	if d.Reviews == nil {
		d.Reviews = map[string]model.Review{}
	}
	d.Reviews[a.Lesson] = r
	if l := findLesson(d, a.Lesson); r.Due != "" && l != nil {
		refreshReview(d, l)
	}
}

type TodayStudy struct {
	Item    string `json:"item,omitempty"`
	Parent  string `json:"parent,omitempty"`
	Point   string `json:"point,omitempty"`
	TaskID  string `json:"taskId"`
	Title   string `json:"title"`
	Lesson  string `json:"lesson"`
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	Attempt string `json:"attempt,omitempty"`
	Count   int    `json:"count"`
	Due     string `json:"due,omitempty"`
}

func recommend(p model.StudyPlan, title, day string) TodayStudy {
	d := p.Data
	item := TodayStudy{TaskID: p.TaskID, Title: title}
	if d.Exam != nil || d.ActiveMock() != nil {
		item.Mode, item.Name = "exam", "三科模拟卷"
		return item
	}
	if inProgram(&d) {
		for _, n := range recallQueue(&d, day) {
			if n.Due > day || n.Blocked {
				continue
			}
			item.Count++
			if item.Mode != "" {
				continue
			}
			st := n.step()
			item.Lesson, item.Mode, item.Due, item.Name, item.Attempt = st.Lesson, st.Kind, n.Due, st.Name, st.Attempt
			item.Parent, item.Point = st.Parent, st.Point
		}
	} else {
		for id, r := range d.Reviews {
			if !isDue(r, day) || d.Open != nil && d.Open.Lesson == id {
				continue
			}
			item.Count++
			if item.Due == "" || r.Due < item.Due || r.Due == item.Due && id < item.Lesson {
				item.Lesson, item.Mode, item.Due = id, "review", r.Due
			}
		}
	}
	if d.Open != nil {
		item.Parent, item.Point = "", ""
		item.Mode, item.Attempt, item.Lesson = "resume", d.Open.ID, d.Open.Lesson
		if d.Open.Mode == "model" {
			item.Name, item.Lesson = "图论混合练习", ""
			return item
		}
	} else if item.Mode == "" {
		if inProgram(&d) {
			path := learningPath(&d, analyst.PublicScope(), analyst.Topics())
			if path.Next != "" {
				st := pathStep(path.lookup(path.Next))
				item.Lesson, item.Mode, item.Attempt, item.Name = st.Lesson, st.Kind, st.Attempt, st.Name
			}
			return item
		}
		if d.Current != "" && !d.Progress[d.Current].Read && !d.Progress[d.Current].Skipped {
			item.Mode, item.Lesson = "learn", d.Current
		} else {
			for _, l := range d.Lessons {
				if !d.Progress[l.ID].Read && !d.Progress[l.ID].Skipped {
					item.Mode, item.Lesson = "learn", l.ID
					break
				}
			}
		}
	}
	if l := findLesson(&d, item.Lesson); l != nil {
		item.Name = l.Title
	}
	return item
}
func (s *StudyService) Today(ctx context.Context) ([]TodayStudy, error) {
	plans, err := s.repo.ActiveStudyPlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("study recommendations: %w", err)
	}
	result := []TodayStudy{}
	if len(plans) == 0 {
		return result, nil
	}
	tasks, err := s.repo.ListTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("study titles: %w", err)
	}
	titles := map[string]string{}
	for _, t := range tasks {
		if t.Status == model.TaskStatusInProgress {
			titles[t.ID] = t.Title
		}
	}
	now := s.now()
	day := now.Format(time.DateOnly)
	for _, p := range plans {
		if err := s.settle(ctx, &p, now); err != nil {
			return nil, err
		}
		if p.Data.Goal != nil && p.Data.Goal.Paused && p.Data.Exam == nil && p.Data.ActiveMock() == nil {
			continue
		}
		item := recommend(p, titles[p.TaskID], day)
		if a := agenda(&p.Data, now, p.History); a != nil && item.Mode != "resume" && item.Mode != "exam" {
			if len(a.Steps) == 0 {
				continue
			}
			first := a.Steps[0]
			item.Item, item.Parent, item.Point = first.Item, first.Parent, first.Point
			item.Mode, item.Lesson, item.Name, item.Attempt = first.Kind, first.Lesson, first.Name, first.Attempt
		}
		if item.Mode != "" && item.Title != "" {
			result = append(result, item)
		}
	}
	rank := map[string]int{"resume": 0, "review": 1, "rewrite": 2, "practice": 3, "learn": 4, "case": 5, "topic": 5}
	sort.SliceStable(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Mode != b.Mode {
			return rank[a.Mode] < rank[b.Mode]
		}
		return a.Due < b.Due
	})
	return result, nil
}
