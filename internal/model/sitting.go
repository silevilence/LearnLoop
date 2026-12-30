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

type Sitting struct {
	Knowledge, Cases                                       MockDraft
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
	case "case":
		return s.Started + int64(s.Rules.Joint)*60000
	}
	return 0
}
