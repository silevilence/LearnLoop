package service

import (
	"slices"
	"time"

	"github.com/google/uuid"
	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

type SessionView struct {
	ID       string            `json:"id"`
	Day      string            `json:"day"`
	Items    []model.DailyItem `json:"items"`
	Position int               `json:"position"`
}

func activeSession(program *model.Program, day string) *SessionView {
	if program == nil || program.Drill == nil {
		return nil
	}
	set := program.Drill
	v := &SessionView{ID: set.ID, Day: set.Day, Position: len(set.Slots)}
	for i, s := range set.Slots {
		v.Items = append(v.Items, s.Item)
		if !s.Item.Done && v.Position > i {
			v.Position = i
		}
	}
	if v.Position == len(v.Items) && v.Day != day {
		return nil
	}
	return v
}

func syncSession(p *model.StudyPlan) {
	d := &p.Data
	if d.Program == nil || d.Program.Drill == nil {
		return
	}
	for i := range d.Program.Drill.Slots {
		s := &d.Program.Drill.Slots[i]
		it := &s.Item
		if it.Parent != "" && it.Attempt == "" {
			for _, w := range d.Writings {
				if w.Parent == it.Parent && w.Focus == it.Point {
					it.Attempt = w.ID
					break
				}
			}
		}
		if it.Done || it.Attempt == "" {
			continue
		}
		for _, a := range p.NewAnswers {
			if a.ID == it.Attempt {
				it.Done = true
			}
		}
		for _, w := range d.Writings {
			if w.ID == it.Attempt && w.Submitted != "" {
				it.Done = true
			}
		}
		if it.Done {
			s.Objective = nil
			s.Subject = nil
		}
	}
}

func archiveDrill(program *model.Program) {
	if program == nil || program.Drill == nil {
		return
	}
	d := program.Drill
	log := model.DailyLog{ID: d.ID, Day: d.Day}
	for _, s := range d.Slots {
		log.Items = append(log.Items, s.Item)
	}
	program.Log = append(program.Log, log)
	program.Drill = nil
}

func replayed(p model.StudyPlan, c StudyCommand, now time.Time) bool {
	if repeatedSubmission(p.History, c) {
		return true
	}
	if c.Action == "handIn" {
		for _, w := range p.Data.Writings {
			if w.ID == c.Attempt && w.Submitted != "" && len(w.Items) == len(c.Texts) {
				for i, part := range w.Items {
					if c.Texts[i] != part.Text {
						return false
					}
				}
				return true
			}
		}
	}
	if !inProgram(&p.Data) {
		return false
	}
	v := activeSession(p.Data.Program, now.Format(time.DateOnly))
	if v == nil {
		return false
	}
	if c.Action == "dailyStart" {
		return v.Day == now.Format(time.DateOnly)
	}
	if c.Action != "dailyOpen" || c.Attempt != v.ID {
		return false
	}
	return slices.ContainsFunc(v.Items, func(it model.DailyItem) bool { return it.Key == c.Item && it.Attempt != "" })
}

func manageSession(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	d := &p.Data
	if !inProgram(d) {
		return ErrInvalidInput
	}
	day := now.Format(time.DateOnly)
	v := activeSession(d.Program, day)
	set := d.Program.Drill
	if c.Action != "dailyStart" && (v == nil || v.ID != c.Attempt) {
		return ErrInvalidInput
	}
	switch c.Action {
	case "dailyOpen":
		for i := range set.Slots {
			s := &set.Slots[i]
			if s.Item.Key == c.Item && !s.Item.Done {
				return openSlot(p, s, now)
			}
		}
		return ErrInvalidInput
	case "dailyClose":
		if !c.Confirmed {
			return ErrInvalidInput
		}
		// A learner explicitly ends this list. Keep all graded answers and written drafts.
		for _, s := range set.Slots {
			if d.Open != nil && s.Item.Attempt == d.Open.ID {
				if d.Open.Hinted && d.Reviews[d.Open.Lesson].Due != "" {
					updateReview(d, *d.Open, now)
				}
				d.Open = nil
			}
		}
		archiveDrill(d.Program)
		return nil
	case "dailyStart":
		if v != nil {
			return ErrInvalidInput
		}
		archiveDrill(d.Program)
		set = &model.Drill{ID: uuid.NewString(), Day: day}
		d.Program.Drill = set
	case "dailyAppend", "dailyRefresh":
		if set.Day != day {
			return ErrInvalidInput
		}
		if c.Action == "dailyRefresh" {
			set.Slots = slices.DeleteFunc(set.Slots, func(slot model.DrillSlot) bool { return slot.Item.Attempt == "" })
		}
	default:
		return ErrInvalidInput
	}
	scope, topics := analyst.PublicScope(), analyst.Topics()
	path := learningPath(d, scope, topics)
	preview := dayEligibility(*p, p.History, StudyView{Today: day, Scope: &scope, Topics: topics, Path: &path})
	before := len(set.Slots)
	for _, item := range preview.Proposed {
		slot, ok := freezeSlot(p, item, now)
		if !ok {
			continue
		}
		set.Slots = append(set.Slots, slot)
	}
	if len(set.Slots) == before {
		return course.ContentIssue("没有可追加的练习，请先学习新内容或查看剩余时间")
	}
	return nil
}

func plannedChoice(d *model.StudyData, id string) *model.DrillSlot {
	if d.Program == nil || d.Program.Drill == nil {
		return nil
	}
	for i := range d.Program.Drill.Slots {
		slot := &d.Program.Drill.Slots[i]
		if slot.Item.Target == id && !slot.Item.Done && slot.Objective != nil {
			return slot
		}
	}
	return nil
}

func freezeSlot(p *model.StudyPlan, item model.DailyItem, now time.Time) (model.DrillSlot, bool) {
	s := model.DrillSlot{Item: item}
	if item.Attempt != "" {
		return s, true
	}
	if item.Parent != "" {
		return freezePoint(&p.Data, item)
	}
	if l := findLesson(&p.Data, item.Target); l != nil {
		q, repeat, ok := dailyChoice(p, l, item, now.Format(time.DateOnly))
		if !ok {
			return s, false
		}
		s.Item.Repeat = repeat
		s.Objective = openAnswer(p, l, q, item.Kind)
		s.Objective.Repeat = repeat
		return s, true
	}
	// Isolate construction from the learner's actual work until this slot opens.
	tmp := model.StudyData{Program: p.Data.Program}
	if err := startTopic(&tmp, StudyCommand{Lesson: item.Target, Kind: item.Kind, Minutes: item.Minutes}, now); err != nil {
		return s, false
	}
	w := tmp.Writings[0]
	w.Deadline = 0
	if item.Part > 0 {
		if item.Part > len(w.Items) {
			return s, false
		}
		w.Part = item.Part
		w.Items = []model.WrittenItem{w.Items[item.Part-1]}
		w.Title = item.Title
	}
	s.Subject = &w
	return s, true
}

func dailyChoice(p *model.StudyPlan, l *course.Lesson, item model.DailyItem, day string) (course.Question, bool, bool) {
	if item.Kind == "review" {
		return nextQuestion(p, l, item.Kind)
	}
	q, repeat, ok := pickPractice(p, l, item.Kind, day)
	return q, repeat, ok && !repeat
}

func openSlot(p *model.StudyPlan, s *model.DrillSlot, now time.Time) error {
	d := &p.Data
	if s.Item.Attempt != "" || s.Item.Done {
		return ErrInvalidInput
	}
	if s.Objective != nil {
		if d.Open != nil {
			return course.ContentIssue("请先交卷当前题目")
		}
		a := *s.Objective
		l := findLesson(d, a.Lesson)
		if l == nil || !slices.ContainsFunc(l.Questions, func(q course.Question) bool { return q.ID == a.Question.ID }) {
			return course.ContentIssue("题目已撤回，请更新未开始部分")
		}
		if a.Mode == "review" && (!isDue(d.Reviews[a.Lesson], now.Format(time.DateOnly)) || !reviewAllowed(d, l, a.Question)) {
			return course.ContentIssue("这次复习已变化，请重排未开始部分")
		}
		d.Open = &a
		d.Current = a.Lesson
		s.Item.Attempt = a.ID
		return nil
	}
	if s.Subject == nil {
		return ErrInvalidInput
	}
	w := *s.Subject
	if w.Focus != "" {
		if !slices.ContainsFunc(recallQueue(d, now.Format(time.DateOnly)), func(row RecallItem) bool { return row.Target == s.Item.Target && row.Attempt == "" }) {
			return course.ContentIssue("这一项已更新，请重排未开始部分")
		}
		s.Item.Attempt = w.ID
		addWriting(d, w)
		return nil
	}
	for _, existing := range d.Writings {
		if existing.Submitted != "" || existing.Focus != "" {
			continue
		}
		if existing.MaterialID == w.MaterialID && existing.Kind == w.Kind && (existing.Part == w.Part || existing.Part == 0) {
			s.Item.Attempt = existing.ID
			return nil
		}
		if w.Kind == analyst.Essay && existing.Deadline > 0 {
			return course.ContentIssue("请先完成正在计时的论文")
		}
	}
	if w.Kind == analyst.Essay {
		w.Deadline = now.Add(time.Duration(s.Item.Minutes) * time.Minute).UnixMilli()
	}
	s.Item.Attempt = w.ID
	addWriting(d, w)
	return nil
}
