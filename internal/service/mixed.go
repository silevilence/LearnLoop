package service

import (
	"math/rand/v2"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

func openMixed(p *model.StudyPlan) error {
	if p.Data.Open != nil || p.Data.Course != "analyst" {
		return ErrInvalidInput
	}
	counts := map[string]int{}
	for _, a := range p.History {
		if a.Mode == "model" {
			counts[a.Lesson]++
		}
	}
	var choices []*course.Lesson
	fewest := len(p.History) + 1
	for _, id := range []string{"flow", "route", "tree"} {
		l := findLesson(&p.Data, id)
		if l == nil {
			return ErrInvalidInput
		}
		if counts[id] < fewest {
			fewest = counts[id]
			choices = nil
		}
		if counts[id] == fewest {
			choices = append(choices, l)
		}
	}
	l := choices[rand.IntN(len(choices))]
	a := openAnswer(p, l, course.ModelChoice(l.ID, fewest), "model")
	a.Kind = "model"
	a.Repeat = fewest >= 2
	p.Data.Open = a
	return nil
}
