package service

import (
	"slices"
	"strings"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

// SubjectOption is only a reference. It never contains a reference answer.
type SubjectOption struct {
	Kind    string `json:"kind"`
	Topic   string `json:"topic"`
	Part    int    `json:"part,omitempty"`
	Name    string `json:"name"`
	Attempt string `json:"attempt,omitempty"`
}

type DailyView struct {
	Gaps     []PracticeGap     `json:"gaps,omitempty"`
	Session  *SessionView      `json:"session,omitempty"`
	Limit    int               `json:"limit"`
	Proposed []model.DailyItem `json:"proposed"`
	Minutes  int               `json:"minutes"`
	Day      string            `json:"day"`
	Eligible []string          `json:"eligible"`
	Subjects []SubjectOption   `json:"subjects"`
}

func acquired(taskID string, d model.StudyData, history []model.StudyAnswer) map[string]bool {
	ready := map[string]bool{}
	for id, p := range d.Progress {
		if p.Read {
			ready[id] = true
		}
	}
	for _, a := range history {
		if a.TaskID == taskID && a.Diagnostic && a.Correct && !a.Hinted && !a.Repeat && a.Choice >= 0 {
			ready[a.Lesson] = true
		}
	}
	return ready
}

func knowsAll(ready map[string]bool, ids []string) bool {
	for _, id := range ids {
		if !ready[id] {
			return false
		}
	}
	return true
}

func dayEligibility(p model.StudyPlan, history []model.StudyAnswer, v StudyView) *DailyView {
	if v.Scope == nil || v.Path == nil {
		return nil
	}
	d := p.Data
	view := &DailyView{Day: v.Today, Eligible: []string{}, Subjects: []SubjectOption{}}
	known := acquired(p.TaskID, d, history)
	for _, n := range v.Path.Items {
		if n.Kind != "learn" || !known[n.ID] {
			continue
		}
		target, ok := v.Scope.Lookup(n.ID)
		if ok && knowsAll(known, target.Needs) {
			view.Eligible = append(view.Eligible, n.ID)
		}
	}
	view.Subjects = subjectOptions(d, history, v.Topics, known)
	view.Limit = d.Program.DailyLimit
	if view.Limit == 0 {
		view.Limit = defaultDailyLimit
	}
	view.Session = activeSession(d.Program, view.Day)
	propose(d, history, view)
	return view
}

// Prerequisites are set at the smallest assignable case question. The guided
// variant can be started earlier than a transfer exercise.
func partNeeds(t analyst.Topic, i int) []string {
	groups := map[string][][]string{
		"C1-a": {{"dfd"}, {"db", "k3-4"}, {"db", "k3-4", "k12-4"}},
		"C2-a": {{"k1-6"}, {"k1-6", "k3-1"}, {"k1-6", "k12-4"}},
		"C3-a": {{"k2-2"}, {"k2-2", "k5-7"}, {"k2-7", "k5-7"}},
		"C4-a": {{"k3-6"}, {"k3-6", "k3-5"}, {"k3-6", "k8-6"}},
		"C5-a": {{"k2-5", "db"}, {"k2-6", "k5-7"}, {"k2-6", "db"}},
		"C6-a": {{"k1-3"}, {"k1-3", "k2-1"}, {"k1-3", "k12-4"}},
	}
	if a := groups[t.ID]; i >= 0 && i < len(a) {
		return a[i]
	}
	return t.Needs
}

func subjectProgress(ws []model.Writing, id, kind string, part int) (bool, string) {
	var draft string
	for _, w := range ws {
		if w.MaterialID != id || w.Kind != kind || w.Focus != "" || w.Part != 0 && w.Part != part {
			continue
		}
		if w.Submitted == "" {
			draft = w.ID
			continue
		}
		if part > 0 && w.Part == 0 {
			if part <= len(w.Items) && strings.TrimSpace(w.Items[part-1].Text) != "" {
				return true, ""
			}
			continue
		}
		if slices.ContainsFunc(w.Items, func(item model.WrittenItem) bool { return strings.TrimSpace(item.Text) != "" }) {
			return true, ""
		}
	}
	return false, draft
}

// A case can be submitted all at once or as individual daily questions.
func caseProgress(ws []model.Writing, t analyst.Topic) (bool, string) {
	var draft string
	done := len(t.Work.Items) > 0
	for i := range t.Work.Items {
		ok, id := subjectProgress(ws, t.ID, analyst.Case, i+1)
		if !ok {
			done = false
			if draft == "" {
				draft = id
			}
		}
	}
	return done, draft
}

func essayStage(d model.StudyData, history []model.StudyAnswer, t analyst.Topic, known, cases map[string]bool) (SubjectOption, bool) {
	material := false
	for _, id := range t.Needs {
		if strings.HasPrefix(id, "C") {
			if !cases[id] {
				return SubjectOption{}, false
			}
			material = true
		} else if !known[id] {
			return SubjectOption{}, false
		}
	}
	for _, a := range history {
		if slices.Contains(t.Needs, a.Lesson) && strings.TrimSpace(d.Notes[a.ID]) != "" {
			material = true
			break
		}
	}
	outline, _ := subjectProgress(d.Writings, t.ID, "outline", 0)
	paragraph, _ := subjectProgress(d.Writings, t.ID, "paragraph", 0)
	full, _ := subjectProgress(d.Writings, t.ID, "essay", 0)
	if full || !material && !outline && !paragraph {
		return SubjectOption{}, false
	}
	kind := "outline"
	if paragraph {
		kind = "essay"
	} else if outline {
		kind = "paragraph"
	}
	_, draft := subjectProgress(d.Writings, t.ID, kind, 0)
	return SubjectOption{Kind: kind, Topic: t.ID, Name: t.Title, Attempt: draft}, true
}
func subjectOptions(d model.StudyData, history []model.StudyAnswer, topics []analyst.Topic, known map[string]bool) []SubjectOption {
	opts := []SubjectOption{}
	cases := map[string]bool{}
	for _, t := range topics {
		if t.Kind == analyst.Case {
			cases[t.ID], _ = caseProgress(d.Writings, t)
		}
	}
	// Eligibility is confined to this task's submitted work and notes.
	for _, t := range topics {
		if t.Kind == analyst.Case {
			for i := range t.Work.Items {
				part := i + 1
				if !knowsAll(known, partNeeds(t, i)) {
					continue
				}
				done, draft := subjectProgress(d.Writings, t.ID, t.Kind, part)
				if !done {
					opts = append(opts, SubjectOption{Kind: t.Kind, Topic: t.ID, Part: part, Name: t.Title, Attempt: draft})
				}
			}
			continue
		}
		if opt, ok := essayStage(d, history, t, known, cases); ok {
			opts = append(opts, opt)
		}
	}
	return opts
}
