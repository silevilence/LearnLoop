package service

import (
	"slices"
	"strings"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

// References stay inside the task record, separate from the public review date.
// They survive a withdrawal/re-import and never expose a pending item's text.
func exposureKeys(q course.Question) []string {
	keys := []string{analyst.QuestionKey(q)}
	if f := strings.TrimSpace(q.Family); f != "" {
		keys = append(keys, "family:"+strings.ToLower(f))
	}
	if strings.TrimSpace(q.Material) != "" {
		keys = append(keys, analyst.StemKey("material", q.Material, ""))
	}
	return keys
}
func rememberExposure(d *model.StudyData, a model.StudyAnswer, reset bool) {
	if !inProgram(d) {
		return
	}
	if d.Program.Exposures == nil {
		d.Program.Exposures = map[string][]string{}
	}
	keys := d.Program.Exposures[a.Lesson]
	if reset {
		keys = nil
	}
	for _, k := range exposureKeys(a.Question) {
		if !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	d.Program.Exposures[a.Lesson] = keys
}

func reviewAllowed(d *model.StudyData, l *course.Lesson, q course.Question) bool {
	if correctionOnly(l, q) || !allowedVariant(d.Reviews[l.ID], q) {
		return false
	}
	if !inProgram(d) {
		return true
	}
	if q.ID == "A" {
		return false
	}
	for _, k := range exposureKeys(q) {
		if slices.Contains(d.Program.Exposures[l.ID], k) {
			return false
		}
	}
	return true
}
func reviewQuestion(p *model.StudyPlan, l *course.Lesson) (course.Question, bool, bool) {
	var oldest course.Question
	rank := 0
	for _, q := range l.Questions {
		if !reviewAllowed(&p.Data, l, q) {
			continue
		}
		seen := 0
		for i, a := range p.History {
			if a.Lesson == l.ID && sameSource(q, a.Question) {
				seen = i + 1
				break
			}
		}
		if seen == 0 {
			return q, false, true
		}
		if seen > rank {
			oldest, rank = q, seen
		}
	}
	return oldest, rank > 0, rank > 0
}
