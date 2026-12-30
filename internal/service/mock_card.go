package service

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

type MockPrompt struct {
	Title    string              `json:"title,omitempty"`
	Material string              `json:"material,omitempty"`
	Prompt   string              `json:"prompt,omitempty"`
	Options  []string            `json:"options,omitempty"`
	Trace    []model.Observation `json:"trace,omitempty"`
	Parts    []string            `json:"parts,omitempty"`
}

func newCard(phase string, items []model.ExamItem) model.MockDraft {
	d := model.MockDraft{Phase: phase, Cursor: 1, Flags: make([]bool, len(items))}
	for _, it := range items {
		if it.Choice != nil {
			d.Choices = append(d.Choices, -1)
		} else {
			d.Texts = append(d.Texts, make([]string, len(it.Work.Items)))
		}
	}
	return d
}
func prompts(items []model.ExamItem) []MockPrompt {
	var list []MockPrompt
	for _, it := range items {
		if q := it.Choice; q != nil {
			list = append(list, MockPrompt{Prompt: q.Prompt, Material: q.Material, Options: q.Options})
			continue
		}
		w := it.Work
		m := MockPrompt{Title: w.Title, Material: w.Brief, Trace: w.Trace}
		for _, part := range w.Items {
			m.Parts = append(m.Parts, part.Prompt)
		}
		list = append(list, m)
	}
	return list
}
func projectCard(s *model.Sitting, v *SittingView) {
	switch s.Phase {
	case "knowledge":
		v.Items = prompts(s.Sheet.Choices)
		v.Draft = &s.Knowledge
	case "case":
		if s.CaseEntered {
			v.Items = prompts(s.Sheet.Cases)
			v.Draft = &s.Cases
		}
	case "essay":
		v.Items = prompts(s.Sheet.Essays)
		v.Draft = &s.Essay
	case "break":
		if s.CaseAbsent {
			return
		}
		v.Vacant = 1 + s.Rules.Format.Choose - len(s.Cases.Picks)
		for i, row := range s.Cases.Texts {
			if !slices.Contains(s.Cases.Picks, i+1) {
				v.Unselected = append(v.Unselected, i+1)
				continue
			}
			for j, text := range row {
				if strings.TrimSpace(text) == "" {
					v.Missing = append(v.Missing, fmt.Sprintf("%d.%d", i+1, j+1))
				}
			}
		}
	}
	if v.Draft != nil {
		v.SavedAt = s.SavedAt
	}
}
func storeCard(s *model.Sitting, d *model.MockDraft, at int64) error {
	if d == nil || d.Phase != s.Phase || d.Cursor < 1 || d.Cursor > len(d.Flags) {
		return ErrInvalidInput
	}
	switch s.Phase {
	case "knowledge":
		if len(d.Flags) != len(s.Sheet.Choices) || len(d.Choices) != len(d.Flags) || len(d.Texts)+len(d.Picks) > 0 {
			return ErrInvalidInput
		}
		for i, n := range d.Choices {
			if n < -1 || n >= len(s.Sheet.Choices[i].Choice.Options) {
				return ErrInvalidInput
			}
		}
		s.Knowledge = *d
	case "case":
		if !s.CaseEntered || !validTexts(d, s.Sheet.Cases) {
			return ErrInvalidInput
		}
		if err := checkPicks(d.Picks, s.Rules.Format, false); err != nil {
			return err
		}
		s.Cases = *d
	case "essay":
		if !validTexts(d, s.Sheet.Essays) || len(d.Picks) > 1 || len(d.Picks) == 1 && (d.Picks[0] < 1 || d.Picks[0] > len(s.Sheet.Essays)) {
			return ErrInvalidInput
		}
		s.Essay = *d
	default:
		return ErrInvalidInput
	}
	s.SavedAt = at
	return nil
}
func validTexts(d *model.MockDraft, items []model.ExamItem) bool {
	if len(d.Flags) != len(items) || len(d.Texts) != len(items) || len(d.Choices) > 0 {
		return false
	}
	for i, row := range d.Texts {
		if len(row) != len(items[i].Work.Items) {
			return false
		}
		for _, text := range row {
			if utf8.RuneCountInString(text) > 16000 {
				return false
			}
		}
	}
	return true
}
func checkPicks(picks []int, f model.PracticeFormat, final bool) error {
	var optional, others []string
	chosen := map[int]bool{}
	for _, n := range picks {
		if n < 1 || n > f.Cases || chosen[n] {
			return course.ContentIssue(fmt.Sprintf("第 %d 题无效或重复选择", n))
		}
		chosen[n] = true
		if n != f.RequiredCase {
			optional = append(optional, strconv.Itoa(n))
		}
	}
	if final && !chosen[f.RequiredCase] {
		return course.ContentIssue(fmt.Sprintf("请勾选必答的第 %d 题", f.RequiredCase))
	}
	if len(optional) > f.Choose {
		return course.ContentIssue(fmt.Sprintf("第 %s 题中只能选 %d 题", strings.Join(optional, "、"), f.Choose))
	}
	if final && len(optional) < f.Choose {
		for i := 1; i <= f.Cases; i++ {
			if !chosen[i] {
				others = append(others, strconv.Itoa(i))
			}
		}
		return course.ContentIssue(fmt.Sprintf("请从第 %s 题中再选 %d 题", strings.Join(others, "、"), f.Choose-len(optional)))
	}
	return nil
}
