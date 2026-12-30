package service

import (
	"cmp"
	"slices"
	"time"

	"learnloop/internal/model"
)

type RecallItem struct {
	Target     string `json:"target"`
	Name       string `json:"name"`
	Due        string `json:"due"`
	Strengthen bool   `json:"strengthen"`
	Blocked    bool   `json:"blocked,omitempty"`
	Parent     string `json:"parent,omitempty"`
	Point      string `json:"point,omitempty"`
	Attempt    string `json:"attempt,omitempty"`
}
type RecallBoard struct {
	Ready    []RecallItem `json:"ready"`
	Week     []RecallItem `json:"week"`
	Next     string       `json:"next,omitempty"`
	Due      int          `json:"due"`
	Overdue  int          `json:"overdue"`
	Deferred int          `json:"deferred"`
	Missing  int          `json:"missing"`
}

func recallQueue(d *model.StudyData, day string) []RecallItem {
	var items []RecallItem
	for id, r := range d.Reviews {
		if r.Due == "" {
			continue
		}
		l := findLesson(d, id)
		if l == nil {
			continue
		}
		it := RecallItem{Target: id, Name: l.Title, Due: r.Due, Strengthen: r.Strengthen, Blocked: r.NeedsVariant}
		if d.Open != nil && d.Open.Mode != "model" && d.Open.Lesson == id {
			it.Attempt = d.Open.ID
		}
		items = append(items, it)
	}
	if len(d.Writings) > 0 {
		for _, p := range pointBoard(d.Writings, day, nil).Items {
			if p.Status != "missed" {
				continue
			}
			items = append(items, RecallItem{Target: "w:" + p.Attempt + ":" + p.Point, Parent: p.Attempt, Point: p.Point, Name: p.Name, Attempt: p.Draft, Due: p.Due, Strengthen: true})
		}
	}
	priority := ""
	if d.Goal != nil {
		priority = d.Goal.Priority
	}
	slices.SortStableFunc(items, func(a, b RecallItem) int {
		if a.Due != b.Due {
			return cmp.Compare(a.Due, b.Due)
		}
		if a.Strengthen != b.Strengthen {
			if a.Strengthen {
				return -1
			}
			return 1
		}
		if (a.Target == priority) != (b.Target == priority) {
			if a.Target == priority {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Target, b.Target)
	})
	return items
}

func recallBoard(d *model.StudyData, now time.Time) *RecallBoard {
	day := now.Format(time.DateOnly)
	end := now.AddDate(0, 0, 7).Format(time.DateOnly)
	b := &RecallBoard{Ready: []RecallItem{}, Week: []RecallItem{}}
	space := budgetRemaining(*d, day)
	for _, n := range recallQueue(d, day) {
		if n.Due > day {
			if b.Next == "" {
				b.Next = n.Due
			}
			if n.Due <= end {
				b.Week = append(b.Week, n)
			}
			continue
		}
		b.Ready = append(b.Ready, n)
		b.Due++
		if n.Due < day {
			b.Overdue++
		}
		if n.Blocked {
			b.Missing++
			b.Deferred++
			continue
		}
		if space < 5 {
			b.Deferred++
		} else {
			space -= 5
		}
	}
	return b
}
func (n RecallItem) step() Step {
	st := Step{Kind: "review", Minutes: 5, Name: n.Name, Lesson: n.Target, Attempt: n.Attempt}
	if n.Parent != "" {
		st.Kind = "rewrite"
		st.Parent = n.Parent
		st.Point = n.Point
	}
	return st
}
func (n RecallItem) drill() rankedItem {
	return rankedItem{rank: 1, date: n.Due, weak: true, DailyItem: model.DailyItem{Key: n.Target, Kind: "rewrite", Reason: "漏点复练 · " + n.Due + " 到期", Title: n.Name, Minutes: 5, Target: n.Target, Parent: n.Parent, Point: n.Point, Attempt: n.Attempt}}
}
func freezePoint(d *model.StudyData, item model.DailyItem) (model.DrillSlot, bool) {
	var tmp model.StudyData
	for _, w := range d.Writings {
		if w.ID == item.Parent && w.Submitted != "" {
			if err := markWriting(&tmp, &w, StudyCommand{Action: "rewrite", Point: item.Point}); err != nil {
				return model.DrillSlot{}, false
			}
			item.Version = tmp.Writings[0].Version
			return model.DrillSlot{Item: item, Subject: &tmp.Writings[0]}, true
		}
	}
	return model.DrillSlot{}, false
}
