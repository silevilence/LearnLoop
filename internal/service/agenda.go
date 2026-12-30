package service

import (
	"slices"
	"sort"
	"time"

	"learnloop/internal/model"
)

type Step struct {
	Parent  string `json:"parent,omitempty"`
	Point   string `json:"point,omitempty"`
	Item    string `json:"item,omitempty"`
	Day     string `json:"day,omitempty"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Minutes int    `json:"minutes"`
	Lesson  string `json:"lesson,omitempty"`
	Attempt string `json:"attempt,omitempty"`
}
type Agenda struct {
	Limit        int    `json:"limit"`
	Long         []Step `json:"long,omitempty"`
	Week         []Step `json:"week,omitempty"`
	Rest         bool   `json:"rest"`
	Steps        []Step `json:"steps"`
	Planned      int    `json:"planned"`
	Spent        int    `json:"spent"`
	Deferred     int    `json:"deferred"`
	ExtraMinutes int    `json:"extraMinutes"`
}

func setGoal(p *model.StudyPlan, g *model.Goal) error {
	d := &p.Data
	if d.Course == "" {
		return ErrInvalidInput
	}
	if g == nil {
		d.Goal = nil
		return nil
	}
	if g.Minutes < 5 || g.Minutes > 1440 || len(g.Weekdays) == 0 || len(g.Weekdays) > 7 {
		return ErrInvalidInput
	}
	if g.Priority != "" && (g.Priority != "case" || d.Course != "analyst") && findLesson(d, g.Priority) == nil {
		return ErrInvalidInput
	}
	for i, n := range g.Weekdays {
		if n < 0 || n > 6 || slices.Contains(g.Weekdays[:i], n) {
			return ErrInvalidInput
		}
	}
	for i, day := range g.Leave {
		if _, err := time.Parse(time.DateOnly, day); err != nil || slices.Contains(g.Leave[:i], day) {
			return ErrInvalidInput
		}
	}
	if g.LongDay != nil && (!inProgram(d) || !slices.Contains(g.Weekdays, *g.LongDay) || g.LongMinutes < max(120, g.Minutes) || g.LongMinutes > 1440) || g.LongDay == nil && g.LongMinutes != 0 {
		return ErrInvalidInput
	}
	if g.ExamDate != "" {
		if _, err := time.Parse(time.DateOnly, g.ExamDate); err != nil {
			return ErrInvalidInput
		}
	}
	for _, a := range p.History {
		if !independentFirst(a) {
			continue
		}
		l := d.Progress[a.Lesson]
		l.Practiced = true
		d.Progress[a.Lesson] = l
	}
	if inProgram(d) {
		d.Program.Change = goalChange(d.Goal, g)
	}
	d.Goal = g
	return nil
}

func spend(d *model.StudyData, day string, minutes int) {
	if d.Goal == nil {
		return
	}
	if d.Budget.Date != day {
		d.Budget = model.DayBudget{Date: day}
	}
	d.Budget.Spent += minutes
}

func (a *Agenda) add(s Step, limit int) {
	if a.Rest || a.Spent+a.Planned+s.Minutes > limit {
		a.Deferred++
		a.ExtraMinutes += s.Minutes
		return
	}
	a.Steps = append(a.Steps, s)
	a.Planned += s.Minutes
}
func agenda(d *model.StudyData, now time.Time, history []model.StudyAnswer) *Agenda {
	g := d.Goal
	if g == nil {
		return nil
	}
	day := now.Format(time.DateOnly)
	limit := dayLimit(g, now)
	a := &Agenda{Rest: limit == 0, Limit: limit, Steps: []Step{}}
	if d.Budget.Date == day {
		a.Spent = d.Budget.Spent
	}
	if inProgram(d) {
		for _, row := range recallQueue(d, day) {
			if row.Due <= day && !row.Blocked {
				a.add(row.step(), limit)
			}
		}
		programAgenda(d, a, now, history)
		return a
	}
	due := []string{}
	for id, r := range d.Reviews {
		if isDue(r, day) && (d.Open == nil || d.Open.Lesson != id) {
			due = append(due, id)
		}
	}
	sort.Slice(due, func(i, j int) bool {
		x, y := due[i], due[j]
		if x == g.Priority || y == g.Priority {
			return x == g.Priority
		}
		if d.Reviews[x].Due == d.Reviews[y].Due {
			return x < y
		}
		return d.Reviews[x].Due < d.Reviews[y].Due
	})
	for _, id := range due {
		if l := findLesson(d, id); l != nil {
			a.add(Step{Kind: "review", Name: l.Title, Lesson: id, Minutes: 5}, limit)
		}
	}
	hasCase := false
	for _, w := range d.Writings {
		if w.Kind == "case" {
			hasCase = true
		}
		if w.Submitted == "" && w.Focus != "" {
			a.add(Step{Kind: "rewrite", Name: w.Title, Attempt: w.ID, Minutes: 5}, limit)
		}
	}

	addCase := func() {
		if d.Course != "analyst" {
			return
		}
		for _, w := range d.Writings {
			if w.Kind == "case" && w.Submitted == "" && w.Focus == "" {
				a.add(Step{Kind: "case", Name: w.Title, Minutes: 15, Attempt: w.ID}, g.Minutes)
				return
			}
		}
		if !hasCase {
			a.add(Step{Kind: "case", Name: "配送网络扩容", Minutes: 15}, g.Minutes)
		}
	}
	if g.Priority == "case" {
		addCase()
	}
	lessons := slices.Clone(d.Lessons)
	sort.SliceStable(lessons, func(i, j int) bool {
		rank := func(id string) int {
			switch id {
			case g.Priority:
				return 0
			case d.Current:
				return 1
			}
			return 2
		}
		return rank(lessons[i].ID) < rank(lessons[j].ID)
	})
	for _, l := range lessons {
		p := d.Progress[l.ID]
		if isDue(d.Reviews[l.ID], day) {
			continue
		}
		if !p.Read && !p.Skipped {
			if p.Practiced && d.Reviews[l.ID].Due != "" {
				continue
			}
			a.add(Step{Kind: "learn", Name: l.Title, Lesson: l.ID, Minutes: 10}, g.Minutes)
		}
		if !p.Practiced {
			a.add(Step{Kind: "practice", Name: l.Title, Lesson: l.ID, Minutes: 5}, g.Minutes)
		}
	}
	if g.Priority != "case" {
		addCase()
	}
	return a
}

func skipExplanation(p *model.StudyPlan, id string) error {
	for _, a := range p.History {
		if a.Lesson != id || !a.Diagnostic || a.Hinted {
			continue
		}
		progress := p.Data.Progress[id]
		if !a.Correct || progress.Read {
			return ErrInvalidInput
		}
		progress.Skipped = true
		p.Data.Progress[id] = progress
		return nil
	}
	return ErrInvalidInput
}
