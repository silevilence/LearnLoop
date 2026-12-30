package service

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

func pastRun(p *model.StudyPlan, id string) *model.Sitting {
	d := &p.Data
	if !inProgram(d) || d.ActiveMock() != nil || d.Exam != nil || id == "" {
		return nil
	}
	for i := range d.Program.Runs {
		s := &d.Program.Runs[i]
		if s.ID == id {
			return s
		}
	}
	return nil
}
func repeatedPlan(p *model.StudyPlan, c StudyCommand) bool {
	if c.Action != "planMock" || !c.Confirmed {
		return false
	}
	s := pastRun(p, c.Attempt)
	return s != nil && s.Applied
}
func (s *StudyService) viewReport(task model.StudyTask, p model.StudyPlan, id string, now time.Time) (StudyView, error) {
	old := pastRun(&p, id)
	if old == nil {
		return StudyView{}, ErrInvalidInput
	}
	v := s.studyView(task, p, now)
	r := scoreSitting(&p, old)
	// Compare with the most recent earlier sitting of the other paper.
	here := false
	for i := range v.Simulation.Runs {
		row := &v.Simulation.Runs[i]
		if here && row.Code != r.Code {
			r.Previous = row
			break
		}
		if row.ID == id {
			here = true
		}
	}
	if r.Applied && v.Forecast != nil {
		for i := range r.Losses {
			loss := &r.Losses[i]
			key := loss.Target
			if loss.Parent != "" {
				key = "w:" + loss.Parent + ":" + loss.Point
			}
			for _, x := range v.Forecast.Placed {
				if x.Target == key {
					loss.Day = x.Day
					break
				}
			}
		}
	}
	v.Simulation.Report = r
	return v, nil
}

func markSitting(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	s := pastRun(p, c.Attempt)
	if s == nil || s.Applied {
		return ErrInvalidInput
	}
	r := scoreSitting(p, s)
	if c.Action == "planMock" {
		if !c.Confirmed || len(r.Losses) == 0 {
			return ErrInvalidInput
		}
		for _, score := range r.Scores {
			if score.Pending > 0 {
				return course.ContentIssue("请先评完本场案例与论文")
			}
		}
		applyLosses(p, s, r, now)
		return nil
	}
	if len(c.Ratings) == 0 {
		return ErrInvalidInput
	}
	valid := map[string]int{}
	for _, it := range r.Works {
		for _, part := range it.Work.Items {
			if strings.TrimSpace(part.Text) == "" {
				continue
			}
			for _, pt := range part.Points {
				valid[pt.ID] = pt.Score
			}
		}
	}
	if s.Ratings == nil {
		s.Ratings = map[string]model.MockRating{}
	}
	for _, mark := range c.Ratings {
		limit, ok := valid[mark.Point]
		if !ok || mark.Score < -1 || mark.Score > limit || utf8.RuneCountInString(mark.Note) > 500 {
			return ErrInvalidInput
		}
		delete(valid, mark.Point)
		mark.Note = strings.TrimSpace(mark.Note)
		if mark.Score < 0 {
			delete(s.Ratings, mark.Point)
		} else {
			s.Ratings[mark.Point] = mark
		}
	}
	return nil
}

func missedCopy(work model.Writing, grades map[string]model.MockRating, day string) model.Writing {
	for i := range work.Items {
		item := &work.Items[i]
		item.Points = slices.Clone(item.Points)
		for j := range item.Points {
			pt := &item.Points[j]
			if grades[pt.ID].Score == pt.Score {
				pt.Mark = "met"
			} else {
				pt.Mark = "missed"
				pt.Due = day
			}
		}
	}
	return work
}
