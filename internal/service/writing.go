package service

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"learnloop/internal/model"
)

func deliveryCase() model.Writing {
	return model.Writing{
		ID: uuid.NewString(), Kind: "case", Title: "配送网络扩容", Version: 1,
		Brief: "分拣中心 S 向终点 T 运货。上路 S→A→M 每分钟分别能走 6、4 箱，下路 S→B→M 分别为 3、5 箱。两路共用 M→T，出口已经从 6 扩到 9。负责人想只把出口再扩到 12，目标是每分钟送 8 箱。",
		Items: []model.WrittenItem{
			{Prompt: "当前每分钟最多能送几箱？只扩出口能达标吗？写出判断依据。", Points: []model.RubricPoint{
				{ID: "evidence", Name: "给出计算依据", Reference: "上路最多 4 箱，下路最多 3 箱，合计 7 箱。出口已能通过 9 箱。"},
				{ID: "limit", Name: "定位瓶颈", Reference: "限制来自 A→M 和 S→B。出口扩到 12 仍只能送 7 箱。"},
			}},
			{Prompt: "提出两种分别只改一段线路就能达标的方案，并说明代价或需要核实的条件。", Points: []model.RubricPoint{
				{ID: "first", Name: "提出可行方案", Reference: "任选一种。例如把 A→M 从 4 提到 5，上路 5 加下路 3，可达 8。"},
				{ID: "second", Name: "寻找另一种方案", Reference: "另一个独立方案是把 S→B 从 3 提到 4，上路 4 加下路 4。若先写此方案，可改为增加 A→M。"},
				{ID: "tradeoff", Name: "比较代价", Reference: "分别考虑改造费用、停机时间或可行性。没有给出报价时，需要说明取舍所依赖的条件。"},
			}},
		},
	}
}

func publicWritings(all []model.Writing) []model.Writing {
	out := slices.Clone(all)
	for i, w := range out {
		if w.Submitted != "" {
			continue
		}
		out[i].Items = slices.Clone(w.Items)
		for j := range w.Items {
			out[i].Items[j].Points = nil
		}
	}
	return out
}

func addWriting(d *model.StudyData, w model.Writing) {
	d.Writings = append([]model.Writing{w}, d.Writings...)
}

func handleWriting(p *model.StudyPlan, c StudyCommand, now time.Time) error {
	d := &p.Data
	if d.Course != "analyst" {
		return ErrInvalidInput
	}
	if c.Action == "startWriting" {
		return startWriting(d, c, now)
	}
	for i := range d.Writings {
		w := &d.Writings[i]
		if w.ID != c.Attempt {
			continue
		}
		switch c.Action {
		case "newDraft":
			return newDraft(d, *w)
		case "saveWriting", "handIn":
			if w.Submitted != "" || len(w.Items) != len(c.Texts) {
				return ErrInvalidInput
			}
			for j, raw := range c.Texts {
				if len([]rune(raw)) > 16000 || c.Action == "handIn" && strings.TrimSpace(raw) == "" {
					return ErrInvalidInput
				}
				w.Items[j].Text = raw
			}
			if c.Action == "handIn" {
				w.Submitted = now.Format(time.DateOnly)
				if inProgram(d) {
					spend(d, w.Submitted, writingMinutes(*w))
				} else if w.Focus != "" {
					spend(d, w.Submitted, 5)
				} else if w.Part > 0 {
					spend(d, w.Submitted, 5)
				} else if w.Kind == "case" {
					spend(d, w.Submitted, 15)
				}
				p.CheckIn = &model.CheckIn{ID: w.ID, TaskID: p.TaskID, CheckInDate: w.Submitted, Source: model.CheckInSourcePractice}
			}
			return nil
		case "rate", "rewrite", "transfer":
			if err := markWriting(d, w, c); err != nil {
				return err
			}
			if c.Action == "rate" && inProgram(d) {
				schedulePoint(w, c, now)
			}
			return nil
		}
	}
	return ErrInvalidInput
}

func markWriting(d *model.StudyData, w *model.Writing, c StudyCommand) error {
	if w.Submitted == "" {
		return ErrInvalidInput
	}
	for _, item := range w.Items {
		for j := range item.Points {
			point := &item.Points[j]
			if point.ID != c.Point {
				continue
			}
			if c.Action == "rate" {
				if c.Mark != "met" && c.Mark != "missed" && c.Mark != "" {
					return ErrInvalidInput
				}
				point.Mark = c.Mark
				return nil
			}
			if point.Mark != "missed" {
				return ErrInvalidInput
			}
			for _, child := range d.Writings {
				if child.Parent == w.ID && child.Focus == point.ID {
					return ErrInvalidInput
				}
			}
			if c.Action == "transfer" {
				return startTransfer(d, *w, c.Point)
			}
			goal := *point
			goal.Due = ""
			goal.Mark = ""
			next := model.Writing{ID: uuid.NewString(), Kind: w.Kind, Title: goal.Name, Version: w.Version, Brief: w.Brief, Parent: w.ID, Focus: goal.ID,
				Items: []model.WrittenItem{{Prompt: item.Prompt + " 这次只练「" + goal.Name + "」。", Points: []model.RubricPoint{goal}}}}
			next.Part = w.Part
			next.Trace, next.MaterialID, next.Target, next.Source = w.Trace, w.MaterialID, w.Target, w.Source
			if w.Kind != "case" {
				next.Items[0].Text = item.Text
				next.Version = w.Version + 1
			}
			addWriting(d, next)
			return nil
		}
	}
	return ErrInvalidInput
}
