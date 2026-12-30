package service

import (
	"slices"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

// Keep up to two unseen built-in variants for future retrieval. Reordering
// options or importing another copy must not restore freshness.
func practicePool(l course.Lesson, history []model.StudyAnswer) (available, reserved []course.Question) {
	seen := map[string]bool{}
	for _, a := range history {
		if a.Lesson == l.ID {
			seen[analyst.QuestionKey(a.Question)] = true
		}
	}
	unique := map[string]bool{}
	for _, q := range l.Questions {
		k := analyst.QuestionKey(q)
		if q.ID == "A" || correctionOnly(&l, q) {
			unique[k] = true
			continue
		}
		if unique[k] {
			continue
		}
		unique[k] = true
		available = append(available, q)
	}
	for i := len(available) - 1; i >= 0 && len(reserved) < 2; i-- {
		q := available[i]
		if len(q.ID) != 1 || q.ID < "C" || q.ID > "G" || seen[analyst.QuestionKey(q)] {
			continue
		}
		reserved = append(reserved, q)
		available = slices.Delete(available, i, i+1)
	}
	slices.Reverse(reserved)
	return available, reserved
}
