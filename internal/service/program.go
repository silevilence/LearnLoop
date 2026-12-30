package service

import (
	"fmt"
	"slices"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

func inProgram(d *model.StudyData) bool {
	return d.Program != nil && d.Program.Active && d.Program.Edition == analyst.Edition
}

// Enrollment is additive. IDs, task-local imports, due dates and historical
// snapshots belong to the learner, even after returning to the basic route.
func prepareProgram(p *model.StudyPlan) error {
	d := &p.Data
	if d.Course != "" && d.Course != "analyst" {
		return ErrInvalidInput
	}
	d.Course = "analyst"
	if d.Progress == nil {
		d.Progress = map[string]model.LessonProgress{}
	}
	for _, l := range additions(d) {
		if err := course.Validate(l); err != nil {
			return fmt.Errorf("validate course %s: %w", l.ID, err)
		}
		d.Lessons = append(d.Lessons, l)
	}
	lessons, err := analyst.Lessons()
	if err != nil {
		return fmt.Errorf("load published curriculum: %w", err)
	}
	for _, l := range lessons {
		if findLesson(d, l.ID) == nil {
			d.Lessons = append(d.Lessons, l)
		}
	}
	s := analyst.PublicScope()
	for i := range d.Lessons {
		l := &d.Lessons[i]
		analyst.ExtendIntro(l)
		if r := d.Reviews[l.ID]; r.NeedsVariant {
			refreshReview(d, l)
		}
	}
	program := d.Program
	if program == nil {
		program = &model.Program{}
	}
	program.Active, program.Edition = true, s.Version
	for _, a := range p.History {
		if _, ok := s.Lookup(a.Lesson); !ok && !slices.Contains(program.Unmapped, a.Lesson) {
			program.Unmapped = append(program.Unmapped, a.Lesson)
		}
	}
	d.Program = program
	return restoreRecall(p)
}
