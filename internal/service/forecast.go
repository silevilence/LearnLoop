package service

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

type Allocation struct {
	Name    string `json:"name"`
	Target  string `json:"target,omitempty"`
	Minutes int    `json:"minutes"`
	Day     string `json:"day,omitempty"`
}
type Forecast struct {
	Reason      string       `json:"reason"`
	Dated       bool         `json:"dated"`
	Days        int          `json:"days"`
	Available   int          `json:"available"`
	Required    int          `json:"required"`
	Gap         int          `json:"gap"`
	Blocked     int          `json:"blocked"`
	MockMinutes int          `json:"mockMinutes"`
	Placed      []Allocation `json:"placed,omitempty"`
	Unplaced    []Allocation `json:"unplaced,omitempty"`
}

func goalChange(old, g *model.Goal) string {
	if g.Paused {
		return "计划暂停，保留原进度和到期日"
	}
	if old == nil {
		return "已按每周学习日和时间预算安排"
	}
	var reasons []string
	if old.Paused {
		reasons = append(reasons, "恢复计划")
	}
	if g.ExamDate != old.ExamDate {
		reasons = append(reasons, "考试日调整")
	}
	if !slices.Equal(g.Leave, old.Leave) {
		reasons = append(reasons, "请假日期变更")
	}
	if !slices.Equal(g.Weekdays, old.Weekdays) || g.Minutes != old.Minutes || g.LongMinutes != old.LongMinutes || g.LongDay != nil && old.LongDay != nil && *old.LongDay != *g.LongDay {
		reasons = append(reasons, "可用时段调整")
	}
	if g.Priority != old.Priority {
		reasons = append(reasons, "优先项改变")
	}
	if len(reasons) == 0 {
		return "已按当前学习进度更新"
	}
	return strings.Join(reasons, "、") + "，仅重排余下内容"
}

func mockBlocks(program *model.Program) []Allocation {
	var result []Allocation
	for i, name := range []string{"甲卷", "乙卷"} {
		if program != nil && slices.ContainsFunc(program.Runs, func(r model.Sitting) bool {
			return !r.Seen && r.Sheet.Code == []string{"A", "B"}[i] && !r.CaseAbsent && len(r.Essay.Picks) == 1
		}) {
			continue
		}
		result = append(result, Allocation{Name: name + " · 综合与案例", Minutes: 240}, Allocation{Name: name + " · 论文", Minutes: 120})
	}
	return result
}

func remainingWork(d model.StudyData, v StudyView) []Allocation {
	var work []Allocation
	add := func(id, name string, minutes int) {
		work = append(work, Allocation{Target: id, Name: name, Minutes: minutes})
	}
	for _, n := range recallQueue(&d, v.Today) {
		if d.Goal.ExamDate == "" || n.Due < d.Goal.ExamDate {
			add(n.Target, "复习 · "+n.Name, 5)
			work[len(work)-1].Day = n.Due
		}
	}
	slices.SortStableFunc(work, func(a, b Allocation) int { return cmp.Compare(a.Day, b.Day) })
	nodes := slices.Clone(v.Path.Items)
	focus := mockPriorities(&d, nodes)
	slices.SortStableFunc(nodes, func(a, b PathItem) int {
		if focus[a.ID] == focus[b.ID] {
			return 0
		}
		if focus[a.ID] {
			return -1
		}
		return 1
	})
	for _, n := range nodes {
		if n.Kind != "learn" {
			continue
		}
		if !n.Done {
			add(n.ID, "学习 · "+n.Name, 10)
		}
		if !d.Progress[n.ID].Practiced {
			add(n.ID, "首答 · "+n.Name, 5)
		}
	}
	for _, t := range v.Topics {
		if t.Kind == analyst.Case {
			for i := range t.Work.Items {
				if done, _ := subjectProgress(d.Writings, t.ID, t.Kind, i+1); !done {
					add(t.ID, fmt.Sprintf("案例 · %s第 %d 问", t.Title, i+1), 5)
				}
			}
			continue
		}
		if done, _ := subjectProgress(d.Writings, t.ID, analyst.Essay, 0); done {
			continue
		}
		if done, _ := subjectProgress(d.Writings, t.ID, "paragraph", 0); !done {
			if done, _ := subjectProgress(d.Writings, t.ID, "outline", 0); !done {
				add(t.ID, "提纲 · "+t.Title, 10)
			}
			add(t.ID, "段落 · "+t.Title, 10)
		}
		add(t.ID, "全文 · "+t.Title, 120)
	}
	return work
}

func forecast(d model.StudyData, v StudyView, now time.Time) *Forecast {
	g := d.Goal
	f := &Forecast{Reason: d.Program.Change, Dated: g.ExamDate != ""}
	work := remainingWork(d, v)
	mocks := mockBlocks(d.Program)
	for _, x := range mocks {
		f.MockMinutes += x.Minutes
	}
	f.Required = f.MockMinutes
	for _, x := range work {
		f.Required += x.Minutes
	}
	if !f.Dated {
		return f
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	end, err := time.Parse(time.DateOnly, g.ExamDate)
	if err != nil {
		return f
	}
	if !start.Before(end) {
		f.Reason = "已到或超过考试日，可重新选择日期"
	}
	if slices.Contains(g.Leave, v.Today) && !g.Paused {
		f.Reason = "今日请假，已把未完成的内容顺延"
	}
	if !g.Paused && slices.ContainsFunc(work, func(x Allocation) bool { return x.Day != "" && x.Day < v.Today }) {
		f.Reason += "。有逾期复习，按实际进度重排"
	}
	cal := f.capacity(d, start, end, len(work)+len(mocks))
	f.Gap = max(0, f.Required-f.Available)
	f.reserveMocks(cal, mocks)
	for _, x := range work {
		f.place(cal, x, false)
	}
	slices.SortStableFunc(f.Placed, func(a, b Allocation) int { return cmp.Compare(a.Day, b.Day) })
	// Mocks were reserved backwards. Display their actual order within the same day.
	for i := 0; i < len(f.Placed); {
		j := i
		for j < len(f.Placed) && f.Placed[i].Day == f.Placed[j].Day && f.Placed[j].Target == "" {
			j++
		}
		slices.Reverse(f.Placed[i:j])
		i = max(i+1, j)
	}
	return f
}

type studyDay struct {
	day       string
	remaining int
}

// Count whole weeks arithmetically. Retain only enough individual dates to
// place the work even if a distant year is entered in the date picker.
func (f *Forecast) capacity(d model.StudyData, start, end time.Time, n int) []studyDay {
	g := d.Goal
	if !start.Before(end) || g.Paused {
		return nil
	}
	total := int((end.Unix() - start.Unix()) / 86400)
	base := *g
	base.Leave = nil
	for i := 0; i < 7; i++ {
		if m := dayLimit(&base, start.AddDate(0, 0, i)); m > 0 {
			count := (total + 6 - i) / 7
			f.Days += count
			f.Available += count * m
		}
	}
	for _, s := range g.Leave {
		dt, err := time.Parse(time.DateOnly, s)
		if err != nil || dt.Before(start) || !dt.Before(end) {
			continue
		}
		if m := dayLimit(&base, dt); m > 0 {
			f.Days--
			f.Available -= m
		}
	}
	if d.Budget.Date == start.Format(time.DateOnly) {
		f.Available -= min(d.Budget.Spent, dayLimit(g, start))
	}
	span := (n + len(g.Leave) + 1) * 7
	var days []studyDay
	for i := 0; i < total; i++ {
		if i >= span && i < total-span {
			i = total - span
		}
		at := start.AddDate(0, 0, i)
		day := at.Format(time.DateOnly)
		m := dayLimit(g, at)
		if d.Budget.Date == day {
			m -= d.Budget.Spent
		}
		if m > 0 {
			days = append(days, studyDay{day, m})
		}
	}
	return days
}

// Fit the longest chronological prefix first. Reserve those blocks as late
// as possible, without moving an earlier paper past the next paper's start.
func (f *Forecast) reserveMocks(cal []studyDay, mocks []Allocation) {
	n := 0
	for _, slot := range cal {
		for n < len(mocks) && slot.remaining >= mocks[n].Minutes {
			slot.remaining -= mocks[n].Minutes
			n++
		}
		if n == len(mocks) {
			break
		}
	}
	for _, x := range mocks[n:] {
		f.unplaced(x)
	}
	for i := n - 1; i >= 0; i-- {
		last := f.place(cal, mocks[i], true)
		cal = cal[:last+1]
	}
}

func (f *Forecast) place(cal []studyDay, x Allocation, backwards bool) int {
	for i := range cal {
		j := i
		if backwards {
			j = len(cal) - 1 - i
		}
		slot := &cal[j]
		if slot.remaining < x.Minutes || slot.day < x.Day {
			continue
		}
		x.Day = slot.day
		slot.remaining -= x.Minutes
		f.Placed = append(f.Placed, x)
		return j
	}
	f.unplaced(x)
	return -1
}

func (f *Forecast) unplaced(x Allocation) {
	x.Day = ""
	f.Blocked += x.Minutes
	f.Unplaced = append(f.Unplaced, x)
}
