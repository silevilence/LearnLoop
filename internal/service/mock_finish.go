package service

import (
	"slices"
	"strings"
	"time"

	"learnloop/internal/model"
)

// A candidate may experiment with different drafts. Keep only submitted work.
func finishSitting(plan *model.StudyPlan, s *model.Sitting, now time.Time, timeout bool) {
	s.Phase = "finished"
	s.EssayEnd = now.UnixMilli()
	s.EssayTimeout = timeout
	s.Date = now.Format(time.DateOnly)
	attempted := slices.ContainsFunc(s.Knowledge.Choices, func(v int) bool { return v >= 0 })
	for _, d := range []*model.MockDraft{&s.Cases, &s.Essay} {
		if d.Phase == "case" && s.CaseAbsent {
			d.Picks = nil
		}
		for i, row := range d.Texts {
			if !slices.Contains(d.Picks, i+1) {
				clear(row)
				continue
			}
			if slices.ContainsFunc(row, func(v string) bool { return strings.TrimSpace(v) != "" }) {
				attempted = true
			}
		}
	}
	if attempted {
		plan.CheckIn = &model.CheckIn{ID: s.ID, TaskID: plan.TaskID, CheckInDate: s.Date, Source: model.CheckInSourcePractice}
	}
	if time.UnixMilli(s.CaseEnd).In(now.Location()).Format(time.DateOnly) == s.Date {
		spend(&plan.Data, s.Date, (elapsed(s.Started, s.CaseEnd)+59)/60)
	}
	spend(&plan.Data, s.Date, (elapsed(s.EssayStart, s.EssayEnd)+59)/60)
	program := plan.Data.Program
	program.Runs = append([]model.Sitting{*s}, program.Runs...)
	program.Run = nil
}
