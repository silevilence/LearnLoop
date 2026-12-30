package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"learnloop/internal/analyst"
	"learnloop/internal/course"
	"learnloop/internal/model"
)

// Do not embed the stored sitting here. Only the current subject is public.
type SittingView struct {
	Items            []MockPrompt     `json:"items,omitempty"`
	Draft            *model.MockDraft `json:"draft,omitempty"`
	SavedAt          int64            `json:"savedAt,omitempty"`
	Missing          []string         `json:"missing,omitempty"`
	Unselected       []int            `json:"unselected,omitempty"`
	Vacant           int              `json:"vacant,omitempty"`
	ID               string           `json:"id"`
	Phase            string           `json:"phase"`
	Name             string           `json:"name"`
	Edition          string           `json:"edition"`
	Seen             bool             `json:"seen"`
	Started          int64            `json:"started"`
	Deadline         int64            `json:"deadline"`
	Earliest         int64            `json:"earliest"`
	KnowledgeTimeout bool             `json:"knowledgeTimeout"`
	CaseEntered      bool             `json:"caseEntered"`
	CaseTimeout      bool             `json:"caseTimeout"`
	CaseAbsent       bool             `json:"caseAbsent"`
}

func currentSitting(s *model.Sitting) *SimulationView {
	v := &SittingView{ID: s.ID, Phase: s.Phase, Name: s.Sheet.Name, Edition: s.Sheet.Version, Seen: s.Seen, Started: s.Started, Deadline: s.Deadline(), KnowledgeTimeout: s.KnowledgeTimeout, CaseEntered: s.CaseEntered, CaseTimeout: s.CaseTimeout, CaseAbsent: s.CaseAbsent}
	v.Earliest = firstSubmission(s)
	projectCard(s, v)
	return &SimulationView{Active: v, Mode: s.Mode, Rules: s.Rules}
}

func firstSubmission(s *model.Sitting) int64 {
	if s.Mode == "practice" {
		return 0
	}
	switch s.Phase {
	case "essay":
		return s.Deadline()
	case "knowledge":
		return s.Started + int64(s.Rules.Earliest)*60000
	case "case":
		return s.Started + int64(s.Rules.CaseSubmit)*60000
	}
	return 0
}

func beginMock(d *model.StudyData, c StudyCommand, now time.Time) error {
	if !inProgram(d) || !c.Confirmed || d.Exam != nil || d.ActiveMock() != nil {
		return ErrInvalidInput
	}
	if d.Open != nil {
		return course.ContentIssue("请先交卷当前题目，再开始模考")
	}
	for _, w := range d.Writings {
		if w.Deadline != 0 && w.Submitted == "" {
			return course.ContentIssue("请先交卷正在计时的论文")
		}
	}
	if ready, err := mockRelease(); err != nil {
		return fmt.Errorf("verify published papers: %w", err)
	} else if !ready {
		return course.ContentIssue("内置试卷尚未通过内容审核，请检查题库清单")
	}
	opts := simulationOptions(d)
	if c.Kind != opts.Mode || c.Version != opts.Rules.Version || c.Kind != "practice" && c.Kind != "strict" {
		return ErrInvalidInput
	}
	for _, opt := range opts.Papers {
		if opt.Code != c.Item || !opt.Ready {
			continue
		}
		for _, p := range analyst.PaperPlans() {
			if p.Code != opt.Code || p.Version != opt.Version {
				continue
			}
			s := &model.Sitting{ID: uuid.NewString(), Mode: opts.Mode, Phase: "knowledge", Seen: opt.Seen, Sheet: p, Rules: opts.Rules, Started: now.UnixMilli()}
			s.Knowledge = newCard("knowledge", p.Choices)
			s.Cases = newCard("case", p.Cases)
			s.Cases.Picks = []int{s.Rules.Format.RequiredCase}
			d.Program.Run = s
			if d.Program.SeenPapers == nil {
				d.Program.SeenPapers = map[string]bool{}
			}
			d.Program.SeenPapers[p.Code] = true
			return nil
		}
	}
	return course.ContentIssue("试卷未就绪，请重新选择")
}

func advanceSitting(p *model.StudyPlan, s *model.Sitting, c StudyCommand, now time.Time) error {
	if s.ID != c.Attempt || c.Action != "saveMock" && !c.Confirmed {
		return ErrInvalidInput
	}
	at := now.UnixMilli()
	if c.Action == "saveMock" || c.Card != nil {
		if c.Action != "saveMock" && c.Action != "handKnowledge" && c.Action != "handCases" && c.Action != "handEssay" {
			return ErrInvalidInput
		}
		if err := storeCard(s, c.Card, at); err != nil {
			return err
		}
		if c.Action == "saveMock" {
			return nil
		}
	}
	switch c.Action {
	case "openEssay":
		if s.Phase != "break" {
			return ErrInvalidInput
		}
		s.Phase = "essay"
		s.EssayStart = at
		s.SavedAt = 0
		s.Essay = newCard("essay", s.Sheet.Essays)
	case "handEssay":
		if s.Phase != "essay" {
			return ErrInvalidInput
		}
		if at < firstSubmission(s) {
			return course.ContentIssue("严格模式论文到时收卷，不能提前结束")
		}
		if len(s.Essay.Picks) != 1 {
			return course.ContentIssue("请先确认一篇论文作为交卷稿")
		}
		finishSitting(p, s, now, false)
	case "handKnowledge":
		if s.Phase != "knowledge" {
			return ErrInvalidInput
		}
		if at < firstSubmission(s) {
			return course.ContentIssue("综合知识尚未到可交卷时间")
		}
		s.KnowledgeEnd, s.Phase = at, "case"
	case "enterCases", "skipCases":
		if s.Phase != "case" || s.CaseEntered {
			return ErrInvalidInput
		}
		if c.Action == "enterCases" {
			s.CaseEntered = true
			s.SavedAt = 0
		} else {
			s.CaseEnd, s.CaseAbsent, s.Phase = at, true, "break"
		}
	case "handCases":
		if s.Phase != "case" || !s.CaseEntered {
			return ErrInvalidInput
		}
		if at < firstSubmission(s) {
			return course.ContentIssue("案例分析尚未到可交卷时间")
		}
		if err := checkPicks(s.Cases.Picks, s.Rules.Format, true); err != nil {
			return err
		}
		s.CaseEnd, s.Phase = at, "break"
	default:
		return ErrInvalidInput
	}
	return nil
}

// A single request may cross both deadlines. Earlier subjects end at their
// original deadline even when the first reconnection comes much later.
func expireSitting(p *model.StudyPlan, s *model.Sitting, now time.Time) bool {
	if s.Phase == "essay" && now.UnixMilli() >= s.Deadline() {
		finishSitting(p, s, time.UnixMilli(s.Deadline()).In(now.Location()), true)
		return true
	}
	changed := false
	if s.Phase == "knowledge" && now.UnixMilli() >= s.Deadline() {
		s.KnowledgeEnd, s.KnowledgeTimeout, s.Phase = s.Deadline(), true, "case"
		changed = true
	}
	if s.Phase == "case" && now.UnixMilli() >= s.Deadline() {
		s.CaseEnd, s.CaseTimeout, s.Phase = s.Deadline(), true, "break"
		changed = true
	}
	return changed
}
