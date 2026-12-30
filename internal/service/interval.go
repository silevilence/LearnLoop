package service

import (
	"fmt"
	"time"

	"learnloop/internal/model"
)

func nextRecall(day time.Time, streak int) string {
	steps := [...]int{1, 3, 7, 14, 30}
	return day.AddDate(0, 0, steps[min(max(0, streak), len(steps)-1)]).Format(time.DateOnly)
}

// Lift previously mastered lessons onto the same calendar, without moving
// unresolved mistakes or fabricating a successful attempt on the upgrade date.
func restoreRecall(p *model.StudyPlan) error {
	d := &p.Data
	for _, a := range p.History {
		r := d.Reviews[a.Lesson]
		if r.Due != "" || !a.Correct || a.Hinted || a.Choice < 0 || a.Mode != "first" && a.Mode != "review" && !a.Diagnostic {
			continue
		}
		l := findLesson(d, a.Lesson)
		if l == nil {
			continue
		}
		at, err := time.Parse(time.DateOnly, a.Date)
		if err != nil {
			return fmt.Errorf("read previous recall date: %w", err)
		}
		if d.Reviews == nil {
			d.Reviews = map[string]model.Review{}
		}
		r.Due = nextRecall(at, r.Streak)
		r.Last = a.Question.ID
		d.Reviews[a.Lesson] = r
		refreshReview(d, l)
	}
	return nil
}
