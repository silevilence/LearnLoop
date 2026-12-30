package service

import (
	"cmp"
	"slices"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

func dayLimit(g *model.Goal, at time.Time) int {
	if g.Paused || slices.Contains(g.Leave, at.Format(time.DateOnly)) || !slices.Contains(g.Weekdays, int(at.Weekday())) {
		return 0
	}
	if g.LongDay != nil && int(at.Weekday()) == *g.LongDay {
		return g.LongMinutes
	}
	return g.Minutes
}

func writingMinutes(w model.Writing) int {
	switch {
	case w.Focus != "" || w.Part > 0:
		return 5
	case w.Kind == analyst.Case:
		return 15
	case w.Kind == analyst.Essay && w.Minutes > 0 && w.Deadline > 0:
		return w.Minutes
	default:
		return 10
	}
}

func availableSubjects(d *model.StudyData, history []model.StudyAnswer, topics []analyst.Topic) []SubjectOption {
	task := ""
	if len(history) > 0 {
		task = history[0].TaskID
	}
	return subjectOptions(*d, history, topics, acquired(task, *d, history))
}

func agendaSubject(p *model.StudyPlan, key string, now time.Time) error {
	d := &p.Data
	if !inProgram(d) || d.Goal == nil {
		return ErrInvalidInput
	}
	if set := d.Program.Drill; set != nil {
		for i := range set.Slots {
			s := &set.Slots[i]
			if s.Item.Key == key && s.Subject != nil && s.Item.Attempt == "" {
				return openSlot(p, s, now)
			}
		}
	}
	for _, opt := range availableSubjects(d, p.History, analyst.Topics()) {
		n := rankSubject(*d, opt)
		if n.Key != key || n.Minutes > budgetRemaining(*d, now.Format(time.DateOnly)) {
			continue
		}
		if s, ok := freezeSlot(p, n.DailyItem, now); ok {
			return openSlot(p, &s, now)
		}
	}
	return ErrInvalidInput
}

func subjectStep(n rankedItem) Step {
	label := map[string]string{"case": "案例", "outline": "提纲", "paragraph": "论证段落", "essay": "限时全文"}
	return Step{Kind: "topic", Item: n.Key, Name: label[n.Kind] + " · " + n.Title, Lesson: n.Target, Minutes: n.Minutes, Attempt: n.Attempt}
}

func programAgenda(d *model.StudyData, a *Agenda, now time.Time, history []model.StudyAnswer) {
	day := now.Format(time.DateOnly)
	g := d.Goal
	topics := analyst.Topics()
	path := learningPath(d, analyst.PublicScope(), topics)
	nodes := slices.Clone(path.Items)
	priority := func(n PathItem) int {
		if n.ID == g.Priority {
			return 0
		}
		if n.ID == path.Next {
			return 1
		}
		if n.Done && !d.Progress[n.ID].Practiced {
			return 2
		}
		return 3
	}
	slices.SortStableFunc(nodes, func(x, y PathItem) int { return cmp.Compare(priority(x), priority(y)) })
	opts := availableSubjects(d, history, topics)
	var queue []rankedItem
	for _, opt := range opts {
		queue = append(queue, rankSubject(*d, opt))
	}
	rank := func(n rankedItem) int {
		switch {
		case n.Attempt != "":
			return 0
		case n.Kind == "essay" && n.Minutes <= a.Limit-a.Spent-a.Planned:
			return 1
		case n.priority || n.Target == path.Next:
			return 2
		case n.Kind == "paragraph" || n.Kind == "outline":
			return 3
		}
		return 4
	}
	slices.SortStableFunc(queue, func(x, y rankedItem) int { return cmp.Compare(rank(x), rank(y)) })
	// Give a ready writing project a slot, then pair each new lesson with its check.
	used := map[string]bool{}
	for _, n := range queue {
		if n.Minutes <= a.Limit-a.Spent-a.Planned && (rank(n) <= 2 || a.Limit-a.Spent-a.Planned >= 20 || a.Limit-a.Spent-a.Planned < 10) {
			a.add(subjectStep(n), a.Limit)
			used[n.Target] = true
			break
		}
	}
	for _, n := range nodes {
		if n.Kind != "learn" || isDue(d.Reviews[n.ID], day) || len(n.Missing) > 0 && n.ID != path.Next {
			continue
		}
		if !n.Done {
			if a.Limit-a.Spent-a.Planned < 10 {
				a.add(pathStep(n), a.Limit)
				continue
			}
			a.add(pathStep(n), a.Limit)
		}
		if !d.Progress[n.ID].Practiced && (d.Open == nil || d.Open.Lesson != n.ID) {
			a.add(Step{Kind: "practice", Name: n.Name, Lesson: n.ID, Minutes: 5}, a.Limit)
		}
	}
	planWritingWeek(d, a, now, queue, used)
}

// Future slots are suggestions only. Reserve at most one project per day; leave
// known retrieval work room, and never split an essay across several short days.
func planWritingWeek(d *model.StudyData, a *Agenda, now time.Time, queue []rankedItem, used map[string]bool) {
	var future []string
	capacity := map[string]int{}
	for i := 1; i <= 7; i++ {
		at := now.AddDate(0, 0, i)
		day := at.Format(time.DateOnly)
		if d.Goal.ExamDate != "" && day >= d.Goal.ExamDate {
			break
		}
		m := dayLimit(d.Goal, at)
		for _, r := range d.Reviews {
			if r.Due == day {
				m -= 5
			}
		}
		if m > 0 {
			future = append(future, day)
			capacity[day] = m
		}
	}
	slices.SortStableFunc(queue, func(x, y rankedItem) int { return cmp.Compare(y.Minutes, x.Minutes) })
	for _, n := range queue {
		if used[n.Target] {
			continue
		}
		st := subjectStep(n)
		if n.Minutes <= a.Limit-a.Planned-a.Spent {
			a.add(st, a.Limit)
		} else {
			for _, day := range future {
				if capacity[day] >= n.Minutes {
					st.Day = day
					capacity[day] = 0
					a.Week = append(a.Week, st)
					break
				}
			}
			if n.Kind == analyst.Essay {
				a.Long = append(a.Long, st)
			}
			a.Deferred++
			a.ExtraMinutes += n.Minutes
		}
		used[n.Target] = true
	}
	slices.SortStableFunc(a.Week, func(x, y Step) int { return cmp.Compare(x.Day, y.Day) })
}
