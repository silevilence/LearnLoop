package service

import (
	"slices"
	"time"

	"github.com/google/uuid"
	"learnloop/internal/model"
)

func applyLosses(p *model.StudyPlan, s *model.Sitting, r *MockReport, now time.Time) {
	d := &p.Data
	s.Plan = slices.Clone(r.Losses)
	s.Applied = true
	for _, loss := range s.Plan {
		if loss.Kind != "review" {
			continue
		}
		l := findLesson(d, loss.Target)
		if l == nil {
			continue
		}
		row := r.Choices[loss.Number-1]
		if row.Choice < 0 {
			continue
		}
		a := openAnswer(p, l, row.Question, "exam")
		a.Kind = "text"
		a.Repeat = s.Seen
		a.Date = s.Date
		a.Sequence = p.Revision + 1
		a.Choice = row.Choice
		old := d.Reviews[l.ID]
		updateReview(d, *a, now)
		if n := d.Reviews[l.ID]; old.Due != "" && old.Due < n.Due {
			n.Due = old.Due
			d.Reviews[l.ID] = n
		}
		p.NewAnswers = append(p.NewAnswers, *a)
	}
	for _, it := range r.Works {
		id := ""
		for i := range s.Plan {
			loss := &s.Plan[i]
			if loss.Number != it.Number || loss.Kind != it.Work.Kind {
				continue
			}
			if id == "" {
				id = uuid.NewString()
			}
			loss.Parent = id
		}
		if id == "" {
			continue
		}
		w := missedCopy(it.Work, s.Ratings, nextRecall(now, 0))
		w.Submitted = s.Date
		w.ID = id
		addWriting(d, w)
	}
	d.Program.Change = s.Sheet.Name + "的失分项已并入剩余计划，待学内容先补先修课"
}

// Keep the published order within a priority group, including prerequisites.
func mockPriorities(d *model.StudyData, path []PathItem) map[string]bool {
	focus := map[string]bool{}
	if d.Program == nil {
		return focus
	}
	for _, s := range d.Program.Runs {
		for _, loss := range s.Plan {
			if loss.Kind == "learn" && !d.Progress[loss.Target].Practiced {
				focus[loss.Target] = true
			}
		}
	}
	for i := len(path) - 1; i >= 0; i-- {
		n := path[i]
		if !focus[n.ID] {
			continue
		}
		for _, id := range n.Missing {
			focus[id] = true
		}
	}
	return focus
}
