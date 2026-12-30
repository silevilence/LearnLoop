package model

// Sitting is the task-private snapshot. All time fields use Unix milliseconds.
type Sitting struct {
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
