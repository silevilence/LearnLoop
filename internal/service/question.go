package service

import (
	"github.com/google/uuid"
	"learnloop/internal/course"
	"learnloop/internal/model"
	"time"
)

// OpenQuestion intentionally excludes the solution, feedback and answer key.
type OpenQuestion struct {
	ID      string   `json:"id"`
	Lesson  string   `json:"lesson"`
	Mode    string   `json:"mode"`
	Kind    string   `json:"kind"`
	Prompt  string   `json:"prompt"`
	Params  []int    `json:"params,omitempty"`
	Options []string `json:"options"`
	Hint    string   `json:"hint,omitempty"`
}

func publicQuestion(a *model.StudyAnswer) *OpenQuestion {
	if a == nil {
		return nil
	}
	q := a.Question
	v := &OpenQuestion{ID: a.ID, Lesson: a.Lesson, Kind: a.Kind, Mode: a.Mode, Prompt: q.Prompt, Params: q.Params, Options: q.Options}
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
	return &model.StudyAnswer{ID: uuid.NewString(), TaskID: p.TaskID, Lesson: l.ID, Kind: l.Kind, Version: l.Version, Question: q, Mode: mode}
}
func practiceQuestion(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	d := &p.Data
	a := d.Open
	if c.Action == "open" {
		lesson := findLesson(d, c.Lesson)
		if lesson == nil || a != nil || len(lesson.Questions) == 0 {
			return ErrInvalidInput
		}
		mode := "first"
		for _, prev := range p.History {
			if prev.Lesson == lesson.ID {
				mode = "extra"
				break
			}
		}
		d.Open = openAnswer(p, lesson, lesson.Questions[0], mode)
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
	p.NewAnswers = append(p.NewAnswers, *a)
	d.Open = nil
	return nil
}
