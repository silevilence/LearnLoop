package model

// MockDraft uses one-based question numbers and zero-based option indices.
type MockDraft struct {
	Phase   string     `json:"phase"`
	Cursor  int        `json:"cursor"`
	Flags   []bool     `json:"flags"`
	Choices []int      `json:"choices,omitempty"`
	Texts   [][]string `json:"texts,omitempty"`
	Picks   []int      `json:"picks,omitempty"`
}

type MockRating struct {
	Point string `json:"point"`
	Score int    `json:"score"`
	Note  string `json:"note,omitempty"`
}

type MockLoss struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Target string `json:"target"`
	Reason string `json:"reason"`
	Lost   int    `json:"lost"`
	Number int    `json:"number"`
	Point  string `json:"point,omitempty"`
	Parent string `json:"parent,omitempty"`
	Day    string `json:"day,omitempty"`
}

type Sitting struct {
	Ratings                                                map[string]MockRating
	Plan                                                   []MockLoss
	Applied                                                bool
	EssayStart, EssayEnd                                   int64
	EssayTimeout                                           bool
	Date                                                   string
	Knowledge, Cases, Essay                                MockDraft
	SavedAt                                                int64
	ID, Mode, Phase                                        string
	Seen                                                   bool
	Sheet                                                  PaperSet
	Rules                                                  ExamRules
	Started, KnowledgeEnd, CaseEnd                         int64
	KnowledgeTimeout, CaseTimeout, CaseEntered, CaseAbsent bool
}

func (d *StudyData) ActiveMock() *Sitting {
	if d.Program == nil {
		return nil
	}
	return d.Program.Run
}

func (s *Sitting) Deadline() int64 {
	switch s.Phase {
	case "knowledge":
		return s.Started + int64(s.Rules.Lock)*60000
	case "essay":
		return s.EssayStart + int64(s.Rules.Essay)*60000
	case "case":
		return s.Started + int64(s.Rules.Joint)*60000
	}
	return 0
}

func (d *StudyData) Timer() (int64, string) {
	if d.Exam != nil {
		return d.Exam.Deadline, ""
	}
	if s := d.ActiveMock(); s != nil {
		return s.Deadline(), ""
	}
	for _, w := range d.Writings {
		if w.Deadline > 0 && w.Submitted == "" {
			return w.Deadline, w.ID
		}
	}
	return 0, ""
}
