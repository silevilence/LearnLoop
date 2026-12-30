package service

import (
	"slices"

	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

type SimulationView struct {
	Runs      []MockSummary     `json:"runs,omitempty"`
	Report    *MockReport       `json:"report,omitempty"`
	Active    *SittingView      `json:"active,omitempty"`
	Papers    []PaperOption     `json:"papers"`
	Mode      string            `json:"mode"`
	Rules     model.ExamRules   `json:"rules"`
	Batches   []model.ExamRules `json:"batches"`
	ShortSeen bool              `json:"shortSeen"`
}

func simulationOptions(d *model.StudyData) *SimulationView {
	batches := analyst.ExamBatches()
	v := &SimulationView{Mode: "strict", Rules: batches[0], Batches: batches, ShortSeen: len(d.Exams) > 0}
	prefs := d.Program.MockPrefs
	for _, rules := range batches {
		if rules.Version == prefs.Version {
			v.Rules = rules
			v.Mode = prefs.Mode
			break
		}
	}
	v.Papers = paperOptions(d, v.Rules)
	return v
}

func selectRules(d *model.StudyData, c StudyCommand) error {
	if !inProgram(d) || !slices.Contains([]string{"strict", "practice", "short"}, c.Kind) {
		return ErrInvalidInput
	}
	for _, r := range analyst.ExamBatches() {
		if r.Version == c.Version {
			d.Program.MockPrefs = model.MockPreferences{Version: r.Version, Mode: c.Kind}
			return nil
		}
	}
	return ErrInvalidInput
}

func shortRules(d *model.StudyData, minutes int) *model.ExamRules {
	if !inProgram(d) {
		return nil
	}
	r := simulationOptions(d).Rules
	r.Joint = minutes
	r.Earliest, r.Lock, r.CaseSubmit, r.Essay = 0, 0, 0, 0
	r.Max, r.Line = 0, 0
	r.Format = model.PracticeFormat{Order: "三科共用倒计时", Status: "原创短练", Questions: 6, Cases: 1, Essays: 1}
	return &r
}
