package service

import (
	"slices"
	"strings"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

type PracticeGap struct {
	Target    string `json:"target"`
	Title     string `json:"title"`
	Reserved  int    `json:"reserved"`
	CanRepeat bool   `json:"canRepeat"`
	OldPrompt string `json:"oldPrompt,omitempty"`
}

func sameSource(a, b course.Question) bool {
	if f := strings.TrimSpace(a.Family); f != "" && strings.EqualFold(f, strings.TrimSpace(b.Family)) {
		return true
	}
	if analyst.SharedPassage(a.Material) && analyst.SharedPassage(b.Material) && analyst.StemKey("", a.Material, "") == analyst.StemKey("", b.Material, "") {
		return true
	}
	return analyst.QuestionKey(a) == analyst.QuestionKey(b)
}

// Answers are newest first. Exclude the most recent context and anything already seen today.
func pickPractice(p *model.StudyPlan, l *course.Lesson, mode, day string) (course.Question, bool, bool) {
	pool, _ := practicePool(*l, p.History)
	if mode == "first" {
		for _, q := range l.Questions {
			if q.ID == "A" {
				pool = append([]course.Question{q}, pool...)
				break
			}
		}
	}
	var oldest course.Question
	rank := 0
	for _, q := range pool {
		last, skip, recent := 0, false, true
		for i, a := range p.History {
			// A linked reading exercise deliberately shares its passage across blanks.
			if a.Lesson != l.ID && (a.Date != day || mode == "first" && q.ID == "A" && q.Family == "") {
				continue
			}
			same := sameSource(q, a.Question)
			if same && (recent && a.Lesson == l.ID || day != "" && a.Date == day) {
				skip = true
				break
			}
			if a.Lesson == l.ID {
				recent = false
			}
			if same && last == 0 {
				last = i + 1
			}
		}
		if skip {
			continue
		}
		if last == 0 {
			return q, false, true
		}
		if last > rank {
			oldest, rank = q, last
		}
	}
	return oldest, true, rank > 0
}

func availablePractice(p *model.StudyPlan, n rankedItem, v *DailyView, used []course.Question) (course.Question, bool) {
	l := findLesson(&p.Data, n.Target)
	if l == nil || n.Attempt != "" {
		return course.Question{}, true
	}
	q, repeat, ok := dailyChoice(p, l, n.DailyItem, v.Day)
	if ok && !slices.ContainsFunc(used, func(prev course.Question) bool { return sameSource(prev, q) }) {
		return q, true
	}
	_, reserved := practicePool(*l, p.History)
	gap := PracticeGap{Target: n.Target, Title: n.Title, Reserved: len(reserved)}
	if repeat && n.Kind == "extra" && q.ID != "" {
		gap.CanRepeat = true
		gap.OldPrompt = q.Prompt
	}
	v.Gaps = append(v.Gaps, gap)
	return course.Question{}, false
}

func voluntaryRepeat(p *model.StudyPlan, id string, now time.Time) error {
	d := &p.Data
	if !inProgram(d) || d.Open != nil || plannedChoice(d, id) != nil {
		return ErrInvalidInput
	}
	l := findLesson(d, id)
	day := now.Format(time.DateOnly)
	if l == nil || !acquired(p.TaskID, *d, p.History)[id] || isDue(d.Reviews[id], day) {
		return ErrInvalidInput
	}
	q, repeat, ok := pickPractice(p, l, "extra", day)
	if !ok || !repeat {
		return ErrInvalidInput
	}
	d.Open = openAnswer(p, l, q, "extra")
	d.Open.Repeat = true
	d.Current = id
	return nil
}
