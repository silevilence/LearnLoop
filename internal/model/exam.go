package model

// MockPaper stays server-side until the entire paper has been turned in.
type MockPaper struct {
	Rules      *ExamRules
	ID         string
	Deadline   int64
	Objectives []StudyAnswer
	Case       Writing
	Essay      Writing
}

type ExamResult struct {
	Rules      *ExamRules `json:"rules,omitempty"`
	ID         string     `json:"id"`
	Date       string     `json:"date"`
	Timeout    bool       `json:"timeout"`
	Objectives []string   `json:"objectives"`
	Correct    int        `json:"correct"`
	Unanswered int        `json:"unanswered"`
	CaseID     string     `json:"caseId"`
	EssayID    string     `json:"essayId"`
}
