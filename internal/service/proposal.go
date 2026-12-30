package service

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

const defaultDailyLimit = 5
const maxDailyLimit = 30

type rankedItem struct {
	model.DailyItem
	rank     int
	date     string
	priority bool
	weak     bool
}

type experience struct {
	last        string
	independent bool
	passes      int
}

func experienceByLesson(history []model.StudyAnswer) map[string]experience {
	index := map[string]experience{}
	for _, a := range history {
		if a.Mode == "correction" || a.Choice < 0 {
			continue
		}
		e := index[a.Lesson]
		if e.last == "" {
			e.last = a.Date
		}
		if !a.Hinted {
			e.independent = true
			if a.Correct {
				e.passes++
			}
		}
		index[a.Lesson] = e
	}
	return index
}

func budgetRemaining(d model.StudyData, day string) int {
	if d.Goal == nil {
		return 1440
	}
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return 0
	}
	if d.Budget.Date == day {
		return max(0, dayLimit(d.Goal, at)-d.Budget.Spent)
	}
	return dayLimit(d.Goal, at)
}

func rankObjective(d model.StudyData, id, day string, e experience) (rankedItem, bool) {
	l := findLesson(&d, id)
	if l == nil {
		return rankedItem{}, false
	}
	n := rankedItem{DailyItem: model.DailyItem{Key: "q:" + id, Target: id, Title: l.Title, Minutes: 5, Version: l.Version}, date: e.last}
	n.priority = d.Goal != nil && d.Goal.Priority == id
	r := d.Reviews[id]
	switch {
	case d.Open != nil && d.Open.Lesson == id:
		n.Kind, n.Reason, n.Attempt = "resume", "接着上次未交的题目", d.Open.ID
		n.Repeat = d.Open.Repeat
	case isDue(r, day):
		n.weak = r.Strengthen
		n.Kind, n.Reason, n.date, n.rank = "review", "已到复习日 "+r.Due, r.Due, 1
		if r.Strengthen {
			n.Reason = "错题强化 · " + r.Due + " 到期"
		}
	case r.Due != "" && r.Due <= day || e.last == day:
		return n, false
	case !e.independent:
		n.Kind, n.Reason, n.rank = "first", "学过，尚未独立首答", 3
		if d.Progress[id].ReadOn == day {
			n.Reason, n.rank = "今天新学，及时首答", 2
		}
	case e.passes == 0:
		n.Kind, n.Reason, n.rank = "extra", "还没有独立答对，换题巩固", 4
	case d.Progress[id].ReadOn == day && e.last != "":
		n.Kind, n.Reason, n.rank = "extra", "今天重学，换题检验", 5
	default:
		n.Kind, n.Reason, n.rank = "extra", "上次练习 "+e.last+"，间隔回忆", 7
	}
	return n, true
}

func rankSubject(d model.StudyData, opt SubjectOption) rankedItem {
	n := rankedItem{DailyItem: model.DailyItem{Key: fmt.Sprintf("%s:%s:%d", opt.Kind, opt.Topic, opt.Part), Kind: opt.Kind, Title: opt.Name, Target: opt.Topic, Part: opt.Part, Attempt: opt.Attempt, Minutes: 5, Version: 1}, rank: 6}
	switch opt.Kind {
	case analyst.Case:
		n.Reason = "已学完这个小问需要的知识"
		n.Title += fmt.Sprintf(" · 第 %d 问", opt.Part)
		n.priority = d.Goal != nil && d.Goal.Priority == analyst.Case
	case "outline":
		n.Reason, n.Minutes = "用已有项目素材整理提纲", 10
	case "paragraph":
		n.Reason, n.Minutes = "从已写提纲提取一段论证", 10
	case analyst.Essay:
		n.Reason, n.Minutes = "从段落推进到限时全文", 120
	}
	if n.Attempt != "" {
		n.Reason, n.rank = "接着已保存的草稿", 0
	}
	return n
}

func rankOptions(d model.StudyData, hs []model.StudyAnswer, v *DailyView) []rankedItem {
	progress := experienceByLesson(hs)
	choices := []rankedItem{}
	if d.Open != nil && d.Open.Mode == "model" {
		// Nothing in the resume item or the rest of the queue should identify the model.
		choices = append(choices, rankedItem{DailyItem: model.DailyItem{Key: "mixed", Target: "mixed", Kind: "resume", Title: "图论混合练习", Reason: "接着上次未交的题目", Minutes: 5, Attempt: d.Open.ID, Repeat: d.Open.Repeat}})
		d.Open = nil
	}
	for _, id := range v.Eligible {
		if item, ok := rankObjective(d, id, v.Day, progress[id]); ok {
			choices = append(choices, item)
		}
	}
	if inProgram(&d) {
		for _, it := range recallQueue(&d, v.Day) {
			if it.Parent != "" && it.Due <= v.Day {
				choices = append(choices, it.drill())
			}
		}
	}
	for _, opt := range v.Subjects {
		n := rankSubject(d, opt)
		if opt.Kind == analyst.Essay && n.Attempt == "" && budgetRemaining(d, v.Day) >= n.Minutes {
			n.rank = 2
			n.priority = true
		}
		choices = append(choices, n)
	}
	slices.SortStableFunc(choices, func(a, b rankedItem) int {
		if a.rank != b.rank {
			return cmp.Compare(a.rank, b.rank)
		}
		if a.rank == 0 && (a.Kind == "resume") != (b.Kind == "resume") {
			if a.Kind == "resume" {
				return -1
			}
			return 1
		}
		if a.rank == 1 {
			if a.date != b.date {
				return cmp.Compare(a.date, b.date)
			}
			if a.weak != b.weak {
				if a.weak {
					return -1
				}
				return 1
			}
		}
		if a.priority != b.priority {
			if a.priority {
				return -1
			}
			return 1
		}
		if a.rank == 1 {
			return cmp.Compare(a.Target, b.Target)
		}
		return cmp.Compare(a.date, b.date)
	})
	return choices
}

func propose(d model.StudyData, history []model.StudyAnswer, v *DailyView) {
	v.Proposed = []model.DailyItem{}
	v.Gaps = nil
	p := model.StudyPlan{Data: d, History: history}
	used := []course.Question{}
	v.Minutes = 0
	remaining := budgetRemaining(d, v.Day)
	included := map[string]bool{}
	if v.Session != nil {
		if v.Session.Day != v.Day {
			return
		}
		for _, it := range v.Session.Items {
			if !it.Done {
				remaining -= it.Minutes
			}
			included[it.Target] = true
			if slot := plannedChoice(&d, it.Target); slot != nil {
				used = append(used, slot.Objective.Question)
			}
		}
	}
	for _, n := range rankOptions(d, history, v) {
		if len(included) >= v.Limit {
			break
		}
		if included[n.Target] || n.Minutes+v.Minutes > remaining && n.rank != 0 {
			continue
		}
		q, ok := availablePractice(&p, n, v, used)
		if !ok {
			continue
		}
		if q.ID != "" {
			used = append(used, q)
		}
		included[n.Target] = true
		v.Proposed = append(v.Proposed, n.DailyItem)
		v.Minutes += n.Minutes
	}
}
