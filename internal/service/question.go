package service

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

// OpenQuestion intentionally excludes the solution, feedback and answer key.
type OpenQuestion struct {
	Material   string           `json:"material,omitempty"`
	Diagnostic bool             `json:"diagnostic,omitempty"`
	DFD        *course.DataFlow `json:"dfd,omitempty"`
	Repeat     bool             `json:"repeat"`
	ID         string           `json:"id"`
	Lesson     string           `json:"lesson"`
	Mode       string           `json:"mode"`
	Kind       string           `json:"kind"`
	Prompt     string           `json:"prompt"`
	Params     []int            `json:"params,omitempty"`
	Options    []string         `json:"options"`
	Hint       string           `json:"hint,omitempty"`
}

func publicQuestion(a *model.StudyAnswer) *OpenQuestion {
	if a == nil {
		return nil
	}
	q := a.Question
	v := &OpenQuestion{ID: a.ID, Lesson: a.Lesson, Kind: a.Kind, Mode: a.Mode, Prompt: q.Prompt, Params: q.Params, Options: q.Options}
	v.Repeat = a.Repeat
	v.Material = q.Material
	v.Diagnostic = a.Diagnostic
	v.DFD = q.DFD
	if a.Mode == "model" {
		v.Lesson = ""
	}
	if a.Hinted {
		v.Hint = q.Hint
	}
	return v
}
func repeatedSubmission(history []model.StudyAnswer, c StudyCommand) bool {
	if c.Action != "submit" || c.Choice == nil {
		return false
	}
	for _, a := range history {
		if a.ID == c.Attempt {
			return a.Choice == *c.Choice
		}
	}
	return false
}
func openAnswer(p *model.StudyPlan, l *course.Lesson, q course.Question, mode string) *model.StudyAnswer {
	kind := l.Kind
	if q.Location != "" {
		kind = "text"
	}
	return &model.StudyAnswer{ID: uuid.NewString(), TaskID: p.TaskID, Lesson: l.ID, Kind: kind, Version: l.Version, Question: q, Mode: mode}
}
func independentFirst(a model.StudyAnswer) bool { return a.Mode == "first" && !a.Hinted }

func practiceQuestion(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	d := &p.Data
	a := d.Open
	if c.Action == "open" || c.Action == "review" || c.Action == "diagnose" {
		lesson := findLesson(d, c.Lesson)
		if lesson == nil || a != nil || len(lesson.Questions) == 0 {
			return ErrInvalidInput
		}
		if inProgram(d) {
			if c.Action == "diagnose" && plannedChoice(d, c.Lesson) != nil {
				return ErrInvalidInput
			}
			if slot := plannedChoice(d, c.Lesson); slot != nil && (c.Action == "open" || slot.Item.Kind == "review") {
				return openSlot(p, slot, now)
			}
		}
		mode := "first"
		for _, prev := range p.History {
			if prev.Lesson == lesson.ID && independentFirst(prev) {
				mode = "extra"
				break
			}
		}
		r := d.Reviews[lesson.ID]
		if c.Action == "review" {
			if !isDue(r, now.Format(time.DateOnly)) {
				return ErrInvalidInput
			}
			mode = "review"
		}
		q, repeat, ok := nextQuestion(p, lesson, mode)
		if inProgram(d) && mode != "review" && len(lesson.Questions) > 0 && lesson.Questions[0].ID == "A" {
			q, repeat, ok = pickPractice(p, lesson, mode, now.Format(time.DateOnly))
			if !ok {
				return course.ContentIssue("没有可换的新情境，请继续学习或补充题目")
			}
		}
		if !ok {
			return ErrInvalidInput
		}
		d.Open = openAnswer(p, lesson, q, mode)
		d.Open.Repeat = repeat
		d.Open.Diagnostic = c.Action == "diagnose"
		d.Current = lesson.ID
		return nil
	}
	if a == nil || a.ID != c.Attempt {
		return ErrInvalidInput
	}
	if c.Action == "hint" {
		a.Hinted = true
		return nil
	}
	if c.Choice == nil || *c.Choice < 0 || *c.Choice >= len(a.Question.Options) {
		return ErrInvalidInput
	}
	a.TaskID = p.TaskID
	a.Choice = *c.Choice
	a.Correct = a.Choice == a.Question.Answer
	a.Date = now.Format(time.DateOnly)
	a.Sequence = p.Revision + 1
	updateReview(d, *a, now)
	if independentFirst(*a) {
		progress := d.Progress[a.Lesson]
		progress.Practiced = true
		d.Progress[a.Lesson] = progress
	}
	spend(d, a.Date, 5)
	p.NewAnswers = append(p.NewAnswers, *a)
	p.CheckIn = &model.CheckIn{ID: a.ID, TaskID: p.TaskID, CheckInDate: a.Date, Source: model.CheckInSourcePractice}
	d.Open = nil
	return nil
}

func revisit(p *model.StudyPlan, c StudyCommand) error {
	d := &p.Data
	for _, a := range p.History {
		if a.ID != c.Attempt || a.Correct || a.Choice < 0 || a.Mode == "correction" || a.Hinted {
			continue
		}
		if c.Action == "note" {
			if len([]rune(c.Note)) > 500 {
				return ErrInvalidInput
			}
			if d.Notes == nil {
				d.Notes = map[string]string{}
			}
			d.Notes[a.ID] = strings.TrimSpace(c.Note)
			return nil
		}
		l := findLesson(d, a.Lesson)
		if l == nil || d.Open != nil {
			return ErrInvalidInput
		}
		q := a.Question
		for _, alt := range l.Questions {
			if correctionOnly(l, alt) {
				q = alt
				break
			}
		}
		d.Open = openAnswer(p, l, q, "correction")
		d.Open.OriginalID = a.ID
		return nil
	}
	return ErrInvalidInput
}
